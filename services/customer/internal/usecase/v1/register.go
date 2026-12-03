// Package v1 disini adalah untuk register
package v1

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"time"

	"github.com/sony/gobreaker"
	"go.uber.org/zap"

	"strings"

	"github.com/hodeifa/hyperlocal-backend/pkg/cache"
	apperr "github.com/hodeifa/hyperlocal-backend/pkg/errors"
	"github.com/hodeifa/hyperlocal-backend/pkg/grpcclient"
	pbDriver "github.com/hodeifa/hyperlocal-backend/proto/driver/v1"

	"github.com/hodeifa/hyperlocal-backend/pkg/crypto"
	"github.com/hodeifa/hyperlocal-backend/pkg/jwt"
	"github.com/hodeifa/hyperlocal-backend/pkg/utils"
	"github.com/hodeifa/hyperlocal-backend/services/customer/internal/domain"
	"github.com/hodeifa/hyperlocal-backend/services/customer/internal/repository"
)

// RegisterResponse untuk data response register
type RegisterResponse struct {
	Message       string
	HasDriverRole bool
}

// AuthUsecase untuk data Auth use case
type AuthUsecase struct {
	cache          cache.Cache
	driverClient   pbDriver.DriverServiceClient
	driverCB       *gobreaker.CircuitBreaker
	logger         *zap.Logger
	otpRepo        *repository.OTPRepository
	customerRepo   *repository.CustomerRepository
	sessionRepo    *repository.SessionRepository
	jwtSecret      string
	accessExpiryH  int
	refreshExpiryD int
}

// NewAuthUsecase untuk data Auth use case baru
func NewAuthUsecase(
	c cache.Cache,
	drv pbDriver.DriverServiceClient,
	cb *gobreaker.CircuitBreaker,
	log *zap.Logger,
	otpRepo *repository.OTPRepository,
	customerRepo *repository.CustomerRepository,
	sessionRepo *repository.SessionRepository,
	jwtSecret string,
	accessExpiryH int,
	refreshExpiryD int,
) *AuthUsecase {
	return &AuthUsecase{
		cache:          c,
		driverClient:   drv,
		driverCB:       cb,
		logger:         log,
		otpRepo:        otpRepo,
		customerRepo:   customerRepo,
		sessionRepo:    sessionRepo,
		jwtSecret:      jwtSecret,
		accessExpiryH:  accessExpiryH,
		refreshExpiryD: refreshExpiryD,
	}
}

// Register untuk data register customer
func (u *AuthUsecase) Register(ctx context.Context, phone, ip string) (*RegisterResponse, error) {
	// 1. Dual Rate Limiting (via pkg/cache)
	if err := u.enforceRateLimit(ctx, phone, ip); err != nil {
		return nil, err
	}

	// 2. Generate & Store OTP (Stateless: TIDAK insert ke DB customers)
	otp, err := generateSecureOTP()
	if err != nil {
		return nil, apperr.ErrInternal
	}
	otpKey := fmt.Sprintf("otp:code:%s", phone)
	if setErr := u.cache.SetEX(ctx, otpKey, otp, 5*time.Minute); setErr != nil {
		return nil, apperr.ErrInternal
	}

	// 3. Check Dual-Role via gRPC + Circuit Breaker
	hasDriverRole := false
	_, err = u.driverCB.Execute(func() (interface{}, error) {
		grpcCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()

		resp, callErr := u.driverClient.CheckPhoneExists(grpcCtx, &pbDriver.CheckPhoneExistsRequest{
			PhoneNumber: phone,
		})
		if callErr != nil {
			return nil, callErr
		}
		hasDriverRole = resp.Exists
		return nil, nil
	})

	maskedPhone := maskPhone(phone)
	if err != nil {
		if grpcclient.IsCircuitOpen(err) {
			u.logger.Warn("Circuit breaker open for Driver Service", zap.String("phone_masked", maskedPhone))
		} else {
			u.logger.Error("gRPC to Driver Service failed", zap.String("error", err.Error()), zap.String("phone_masked", maskedPhone))
		}
	}

	// 4. Simulate SMS (Sprint 4)
	u.logger.Info("📱 SIMULATED SMS OTP", zap.String("phone", phone), zap.String("otp", otp))

	return &RegisterResponse{
		Message:       "OTP berhasil dikirim",
		HasDriverRole: hasDriverRole,
	}, nil
}

// enforceRateLimit untuk enforce rate limit
func (u *AuthUsecase) enforceRateLimit(ctx context.Context, phone, ip string) error {
	phoneKey := fmt.Sprintf("otp:phone:%s", phone)
	phoneCount, err := u.cache.Incr(ctx, phoneKey)
	if err == nil {
		if phoneCount == 1 {
			_, _ = u.cache.Expire(ctx, phoneKey, 10*time.Minute)
		}
		if phoneCount > 3 {
			return apperr.ErrOTPRateLimitPhone
		}
	}

	ipKey := fmt.Sprintf("otp:ip:%s", ip)
	ipCount, err := u.cache.Incr(ctx, ipKey)
	if err == nil {
		if ipCount == 1 {
			_, _ = u.cache.Expire(ctx, ipKey, time.Hour)
		}
		if ipCount > 10 {
			return apperr.ErrOTPRateLimitIP
		}
	}
	return nil
}

// generateSecureOTP untuk generate secure otp
func generateSecureOTP() (string, error) {
	const digits = "0123456789"
	ret := make([]byte, 6)
	for i := 0; i < 6; i++ {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(digits))))
		if err != nil {
			return "", err
		}
		ret[i] = digits[num.Int64()]
	}
	return string(ret), nil
}

// maskPhone untuk masking phone
func maskPhone(phone string) string {
	if len(phone) < 7 {
		return phone
	}
	return phone[:4] + "****" + phone[len(phone)-3:]
}

// VerifyOTPResponse untuk verify otp response
type VerifyOTPResponse struct {
	AccessToken   string
	RefreshToken  string
	ExpiresIn     int
	IsNewUser     bool
	HasDriverRole bool
}

// VerifyOTP untuk verify otp
func (u *AuthUsecase) VerifyOTP(ctx context.Context, rawPhone, code, deviceInfo string) (*VerifyOTPResponse, error) {
	phone, err := utils.NormalizePhone(rawPhone)
	if err != nil {
		return nil, domain.ErrInvalidPhone
	}

	// 1. Validasi OTP (atomic dengan Lua script)
	if verifyErr := u.otpRepo.VerifyAndConsumeOTP(ctx, phone, code); verifyErr != nil {
		return nil, verifyErr
	}

	// 2. Upsert customer (INSERT jika belum ada)
	customer, err := u.customerRepo.UpsertCustomer(ctx, phone)
	if err != nil {
		return nil, err
	}
	if !customer.IsActive {
		return nil, domain.ErrCustomerInactive
	}

	// 3. Generate tokens
	refreshToken, err := crypto.GenerateSecureRandom()
	if err != nil {
		return nil, apperr.ErrInternal
	}

	// [FIXED] Syntax error diperbaiki
	accessToken, err := jwt.GenerateAccessToken(
		customer.ID.String(),
		"customer",
		u.jwtSecret,
		u.accessExpiryH,
	)
	if err != nil {
		return nil, apperr.ErrInternal
	}

	// 4. Simpan session
	if createErr := u.sessionRepo.CreateSession(ctx, customer.ID.String(),
		crypto.HashSHA256(refreshToken),
		utils.SanitizeLabel(deviceInfo, 255),
		u.refreshExpiryD,
	); createErr != nil {
		return nil, apperr.ErrInternal
	}

	// 5. Check dual-role
	hasDriverRole := false
	_, err = u.driverCB.Execute(func() (interface{}, error) {
		grpcCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		resp, callErr := u.driverClient.CheckPhoneExists(grpcCtx, &pbDriver.CheckPhoneExistsRequest{
			PhoneNumber: phone,
		})
		if callErr != nil {
			return nil, callErr
		}
		hasDriverRole = resp.Exists
		return nil, nil
	})
	if err != nil {
		u.logger.Warn("Failed to check driver role", zap.Error(err))
		hasDriverRole = false
	}

	return &VerifyOTPResponse{
		AccessToken:   accessToken,
		RefreshToken:  refreshToken,
		ExpiresIn:     u.accessExpiryH * 3600,
		IsNewUser:     strings.TrimSpace(customer.Name) == "",
		HasDriverRole: hasDriverRole,
	}, nil
}

// RefreshTokenResponse untuk refresh token respon
type RefreshTokenResponse struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int
}

// RefreshToken untuk refresh token
func (u *AuthUsecase) RefreshToken(ctx context.Context, refreshToken, deviceInfo string) (*RefreshTokenResponse, error) {
	newRefresh, err := crypto.GenerateSecureRandom()
	if err != nil {
		return nil, apperr.ErrInternal
	}

	// CAS: validasi + rotasi dalam satu statement
	session, err := u.sessionRepo.RotateSession(ctx,
		crypto.HashSHA256(refreshToken),
		crypto.HashSHA256(newRefresh),
		utils.SanitizeLabel(deviceInfo, 255),
		u.refreshExpiryD,
	)
	if err != nil {
		return nil, err
	}

	// [FIXED] Konversi ke time.Duration agar konsisten dengan signature GenerateAccessToken
	access, err := jwt.GenerateAccessToken(
		session.CustomerID,
		"customer",
		u.jwtSecret,
		u.accessExpiryH,
	)
	if err != nil {
		return nil, apperr.ErrInternal
	}

	return &RefreshTokenResponse{
		AccessToken:  access,
		RefreshToken: newRefresh,
		ExpiresIn:    u.accessExpiryH * 3600,
	}, nil
}

// RevokeAll untuk revoke all
func (u *AuthUsecase) RevokeAll(ctx context.Context, customerID string) error {
	return u.sessionRepo.RevokeAllSessions(ctx, customerID)
}

// PeekOTP untuk peek otp
func (u *AuthUsecase) PeekOTP(ctx context.Context, rawPhone string) (string, error) {
	phone, err := utils.NormalizePhone(rawPhone)
	if err != nil {
		return "", domain.ErrInvalidPhone
	}
	return u.otpRepo.PeekOTP(ctx, phone)
}
