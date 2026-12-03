// Package v1 auth handler berfungsi untuk malakukan authentikasi
package v1

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/sony/gobreaker"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/hodeifa/hyperlocal-backend/api-gateway/internal/delivery/http/v1/dto"
	"github.com/hodeifa/hyperlocal-backend/api-gateway/internal/middleware" // <-- TAMBAHKAN BARIS INI
	"github.com/hodeifa/hyperlocal-backend/pkg/grpcclient"
	"github.com/hodeifa/hyperlocal-backend/pkg/response"
	"github.com/hodeifa/hyperlocal-backend/pkg/utils" // <-- Pastikan baris ini ada
	pb "github.com/hodeifa/hyperlocal-backend/proto/customer/v1"
)

// AuthHandler struct berfungsi untuk digunakan saat handling authentikasi
type AuthHandler struct {
	customerClient pb.CustomerServiceClient
	customerCB     *gobreaker.CircuitBreaker
}

// NewAuthHandler berfungsi untuk digunakan saat handling authentikasi
func NewAuthHandler(cc pb.CustomerServiceClient, cb *gobreaker.CircuitBreaker) *AuthHandler {
	return &AuthHandler{customerClient: cc, customerCB: cb}
}

// formatValidationError memetakan error validator Gin ke pesan user-friendly.
// WAJIB: jangan pernah return err.Error() mentah ke client — membocorkan
// nama struct, field, dan tag internal (information leak).
func formatValidationError(err error) string {
	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		for _, fe := range ve {
			switch fe.Tag() {
			case "required":
				return "field wajib diisi"
			case "e164":
				return "nomor HP harus format internasional (contoh: +628123456789)"
			default:
				return "format input tidak valid"
			}
		}
	}
	return "format request tidak valid"
}

// Register berfungsi untuk melakukan registrasi
func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequestDTO
	if err := c.ShouldBindJSON(&req); err != nil {
		// [FIX] Sanitasi error — jangan bocorkan detail internal
		response.Error(c, http.StatusBadRequest, formatValidationError(err), "invalid_input")
		return
	}

	// Validasi business rule: prefix +62 (Product Requirement)
	if !strings.HasPrefix(req.PhoneNumber, "+62") {
		response.Error(c, http.StatusBadRequest, "nomor HP wajib diawali +62", "invalid_prefix")
		return
	}

	// Inject IP ke gRPC metadata
	md := metadata.Pairs("x-client-ip", c.ClientIP())
	ctx := metadata.NewOutgoingContext(c.Request.Context(), md)
	grpcCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var resp *pb.RegisterResponse

	// Bungkus dengan Circuit Breaker
	_, err := h.customerCB.Execute(func() (interface{}, error) {
		var callErr error
		resp, callErr = h.customerClient.Register(grpcCtx, &pb.RegisterRequest{
			PhoneNumber: req.PhoneNumber,
		})
		return nil, callErr
	})

	if err != nil {
		if grpcclient.IsCircuitOpen(err) {
			response.Error(c, http.StatusServiceUnavailable, "layanan auth sedang tidak tersedia", "service_unavailable")
			return
		}

		st, ok := status.FromError(err)
		if ok {
			switch st.Code() {
			case codes.ResourceExhausted:
				response.Error(c, http.StatusTooManyRequests, "terlalu banyak permintaan OTP", "rate_limited")
			case codes.InvalidArgument:
				response.Error(c, http.StatusBadRequest, st.Message(), "invalid_input")
			default:
				// [FIX] Jangan bocorkan st.Message() mentah — bisa berisi stack trace/detail internal
				response.Error(c, http.StatusInternalServerError, "terjadi kesalahan internal", "internal_error")
			}
			return
		}
		response.Error(c, http.StatusInternalServerError, "gagal menghubungi service auth", "internal_error")
		return
	}

	response.Success(c, http.StatusOK, resp.Message, map[string]bool{
		"has_driver_role": resp.HasDriverRole,
	})
}

// VerifyOTP berfungsi untuk melakukan verifikasi otp
func (h *AuthHandler) VerifyOTP(c *gin.Context) {
	var req struct {
		PhoneNumber string `json:"phone_number" binding:"required"`
		OTPCode     string `json:"otp_code" binding:"required,len=6,numeric"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, formatValidationError(err), "invalid_input")
		return
	}

	// Normalisasi phone number
	phone, err := utils.NormalizePhone(req.PhoneNumber)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "nomor HP tidak valid", "invalid_phone")
		return
	}

	// Extract device info
	platform := middleware.GetPlatform(c)
	osVersion := c.GetString(middleware.CtxOSVersion)
	deviceInfo := utils.SanitizeLabel(platform+" · "+osVersion, 255)

	grpcCtx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	var resp *pb.VerifyOTPResponse
	_, err = h.customerCB.Execute(func() (interface{}, error) {
		var callErr error
		resp, callErr = h.customerClient.VerifyOTP(grpcCtx, &pb.VerifyOTPRequest{
			PhoneNumber: phone,
			OtpCode:     req.OTPCode,
			DeviceInfo:  deviceInfo,
		})
		return nil, callErr
	})

	if err != nil {
		handleGRPCError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "OTP verified successfully", map[string]interface{}{
		"access_token":    resp.AccessToken,
		"refresh_token":   resp.RefreshToken,
		"expires_in":      resp.ExpiresIn,
		"is_new_user":     resp.IsNewUser,
		"has_driver_role": resp.HasDriverRole,
	})
}

// RefreshToken berfungsi untuk melakukan refresh token
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, formatValidationError(err), "invalid_input")
		return
	}

	platform := middleware.GetPlatform(c)
	osVersion := c.GetString(middleware.CtxOSVersion)
	deviceInfo := utils.SanitizeLabel(platform+" · "+osVersion, 255)

	grpcCtx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	var resp *pb.RefreshTokenResponse
	_, err := h.customerCB.Execute(func() (interface{}, error) {
		var callErr error
		resp, callErr = h.customerClient.RefreshToken(grpcCtx, &pb.RefreshTokenRequest{
			RefreshToken: req.RefreshToken,
			DeviceInfo:   deviceInfo,
		})
		return nil, callErr
	})

	if err != nil {
		handleGRPCError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "Token refreshed", map[string]interface{}{
		"access_token":  resp.AccessToken,
		"refresh_token": resp.RefreshToken,
		"expires_in":    resp.ExpiresIn,
	})
}

// RevokeAll berfungsi untuk merevoke all
func (h *AuthHandler) RevokeAll(c *gin.Context) {
	userIDVal, exists := c.Get("user_id")
	if !exists {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "missing_user_id")
		return
	}

	// [FIX] Type assertion yang aman — hindari panic jika tipe tidak sesuai
	userID, ok := userIDVal.(string)
	if !ok || userID == "" {
		response.Error(c, http.StatusUnauthorized, "unauthorized", "invalid_user_id_type")
		return
	}

	grpcCtx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	_, err := h.customerCB.Execute(func() (interface{}, error) {
		return h.customerClient.RevokeAllSessions(grpcCtx, &pb.RevokeAllRequest{
			CustomerId: userID,
		})
	})

	if err != nil {
		handleGRPCError(c, err)
		return
	}

	response.Success(c, http.StatusOK, "All sessions revoked", nil)
}

// DebugGetOTP berfungsi untuk mendapatkan otp saat debug
func (h *AuthHandler) DebugGetOTP(c *gin.Context) {
	phone := c.Query("phone")
	if phone == "" {
		response.Error(c, http.StatusBadRequest, "phone parameter required", "missing_phone")
		return
	}

	normalizedPhone, err := utils.NormalizePhone(phone)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid phone", "invalid_phone")
		return
	}

	grpcCtx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	resp, err := h.customerClient.DebugPeekOTP(grpcCtx, &pb.DebugPeekOTPRequest{
		PhoneNumber: normalizedPhone,
	})
	if err != nil {
		handleGRPCError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"otp_code": resp.OtpCode})
}

// handleGRPCError adalah helper untuk handle gRPC errors
func handleGRPCError(c *gin.Context, err error) {
	if grpcclient.IsCircuitOpen(err) {
		response.Error(c, http.StatusServiceUnavailable, "layanan auth sedang tidak tersedia", "service_unavailable")
		return
	}

	st, ok := status.FromError(err)
	if ok {
		switch st.Code() {
		case codes.InvalidArgument:
			response.Error(c, http.StatusBadRequest, st.Message(), "invalid_input")
		case codes.Unauthenticated:
			response.Error(c, http.StatusUnauthorized, st.Message(), "unauthorized")
		case codes.PermissionDenied:
			response.Error(c, http.StatusForbidden, st.Message(), "forbidden")
		case codes.NotFound:
			response.Error(c, http.StatusNotFound, st.Message(), "not_found")
		case codes.ResourceExhausted:
			response.Error(c, http.StatusTooManyRequests, st.Message(), "rate_limited")
		default:
			response.Error(c, http.StatusInternalServerError, "terjadi kesalahan internal", "internal_error")
		}
		return
	}
	response.Error(c, http.StatusInternalServerError, "gagal menghubungi service auth", "internal_error")
}
