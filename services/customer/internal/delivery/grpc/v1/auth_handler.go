// Package v1 di versi 1 untuk handle auth
package v1

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"os"

	apperr "github.com/hodeifa/hyperlocal-backend/pkg/errors"
	pb "github.com/hodeifa/hyperlocal-backend/proto/customer/v1"
	usecase "github.com/hodeifa/hyperlocal-backend/services/customer/internal/usecase/v1"

	"github.com/hodeifa/hyperlocal-backend/services/customer/internal/domain"
)

// AuthGRPCHandler untuk handle datanya
type AuthGRPCHandler struct {
	pb.UnimplementedCustomerServiceServer
	usecase *usecase.AuthUsecase
}

// NewAuthGRPCHandler untuk handle yang baru
func NewAuthGRPCHandler(uc *usecase.AuthUsecase) *AuthGRPCHandler {
	return &AuthGRPCHandler{usecase: uc}
}

// Register untuk handle register
func (h *AuthGRPCHandler) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.RegisterResponse, error) {
	var ip string
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if ips := md.Get("x-client-ip"); len(ips) > 0 {
			ip = ips[0]
		}
	}

	res, err := h.usecase.Register(ctx, req.PhoneNumber, ip)
	if err != nil {
		switch {
		case errors.Is(err, apperr.ErrOTPRateLimitPhone), errors.Is(err, apperr.ErrOTPRateLimitIP):
			return nil, status.Error(codes.ResourceExhausted, err.Error())
		default:
			return nil, status.Error(codes.Internal, err.Error())
		}
	}

	return &pb.RegisterResponse{
		Message:       res.Message,
		HasDriverRole: res.HasDriverRole,
	}, nil
}

// Tambahkan method baru setelah Register:

// VerifyOTP untuk handle verifikasi otp
func (h *AuthGRPCHandler) VerifyOTP(ctx context.Context, req *pb.VerifyOTPRequest) (*pb.VerifyOTPResponse, error) {
	res, err := h.usecase.VerifyOTP(ctx, req.GetPhoneNumber(), req.GetOtpCode(), req.GetDeviceInfo())
	if err != nil {
		return nil, mapErrorToGRPCStatus(err)
	}
	return &pb.VerifyOTPResponse{
		AccessToken:   res.AccessToken,
		RefreshToken:  res.RefreshToken,
		ExpiresIn:     int32(res.ExpiresIn), //nolint:gosec // safe: max 86400 seconds
		IsNewUser:     res.IsNewUser,
		HasDriverRole: res.HasDriverRole,
	}, nil
}

// RefreshToken untuk handle refresh token
func (h *AuthGRPCHandler) RefreshToken(ctx context.Context, req *pb.RefreshTokenRequest) (*pb.RefreshTokenResponse, error) {
	res, err := h.usecase.RefreshToken(ctx, req.GetRefreshToken(), req.GetDeviceInfo())
	if err != nil {
		return nil, mapErrorToGRPCStatus(err)
	}
	return &pb.RefreshTokenResponse{
		AccessToken:  res.AccessToken,
		RefreshToken: res.RefreshToken,
		ExpiresIn:    int32(res.ExpiresIn), //nolint:gosec // safe: max 86400 seconds
	}, nil
}

// RevokeAllSessions untuk revoke semua sesi
func (h *AuthGRPCHandler) RevokeAllSessions(ctx context.Context, req *pb.RevokeAllRequest) (*pb.RevokeAllResponse, error) {
	if err := h.usecase.RevokeAll(ctx, req.GetCustomerId()); err != nil {
		return nil, mapErrorToGRPCStatus(err)
	}
	return &pb.RevokeAllResponse{}, nil
}

// DebugPeekOTP untuk otp saat debug
func (h *AuthGRPCHandler) DebugPeekOTP(ctx context.Context, req *pb.DebugPeekOTPRequest) (*pb.DebugPeekOTPResponse, error) {
	// Gating environment di transport layer
	if os.Getenv("APP_ENV") != "development" {
		return nil, status.Error(codes.PermissionDenied, "debug endpoint disabled outside development")
	}
	code, err := h.usecase.PeekOTP(ctx, req.GetPhoneNumber())
	if err != nil {
		return nil, mapErrorToGRPCStatus(err)
	}
	return &pb.DebugPeekOTPResponse{OtpCode: code}, nil
}

// mapErrorToGRPCStatus Helper function untuk mapping error domain ke gRPC status
func mapErrorToGRPCStatus(err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidPhone):
		return status.Error(codes.InvalidArgument, "invalid phone number")
	case errors.Is(err, domain.ErrOTPInvalid):
		return status.Error(codes.InvalidArgument, "otp invalid")
	case errors.Is(err, domain.ErrOTPExpired):
		return status.Error(codes.InvalidArgument, "otp expired")
	case errors.Is(err, domain.ErrOTPLocked):
		return status.Error(codes.ResourceExhausted, "otp locked")
	case errors.Is(err, domain.ErrOTPRateLimitPhone), errors.Is(err, domain.ErrOTPRateLimitIP):
		return status.Error(codes.ResourceExhausted, "rate limited")
	case errors.Is(err, domain.ErrCustomerNotFound):
		return status.Error(codes.NotFound, "customer not found")
	case errors.Is(err, domain.ErrCustomerInactive):
		return status.Error(codes.PermissionDenied, "customer inactive")
	case errors.Is(err, domain.ErrSessionInvalid):
		return status.Error(codes.Unauthenticated, "session invalid")
	default:
		return status.Error(codes.Internal, err.Error())
	}
}
