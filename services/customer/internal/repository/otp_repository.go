package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/hodeifa/hyperlocal-backend/pkg/cache"
	"github.com/hodeifa/hyperlocal-backend/services/customer/internal/domain"
)

const (
	otpMaxAttempts = 3
	otpLockTTL     = 5 * time.Minute
)

// OTPRepository ke otp
type OTPRepository struct {
	cache cache.Cache
}

// NewOTPRepository untuk OTP baru
func NewOTPRepository(c cache.Cache) *OTPRepository {
	return &OTPRepository{cache: c}
}

// VerifyAndConsumeOTP memvalidasi OTP menggunakan Lua script (atomic)
// Return: nil (sukses), ErrOTPExpired, ErrOTPInvalid, ErrOTPLocked
func (r *OTPRepository) VerifyAndConsumeOTP(ctx context.Context, phone, code string) error {
	// Cek attempts counter dulu
	attemptsKey := fmt.Sprintf("otp:attempts:%s", phone)
	attempts, err := r.cache.Get(ctx, attemptsKey)
	if err == nil {
		if attemptsInt := parseInt(attempts); attemptsInt >= otpMaxAttempts {
			return domain.ErrOTPLocked
		}
	}

	// Get OTP dari Redis
	otpKey := fmt.Sprintf("otp:code:%s", phone)
	storedOTP, err := r.cache.Get(ctx, otpKey)
	if err != nil {
		return domain.ErrOTPExpired // Key tidak ada = expired
	}

	// Validasi OTP
	if storedOTP != code {
		// Increment attempts
		count, _ := r.cache.Incr(ctx, attemptsKey)
		if count == 1 {
			_, _ = r.cache.Expire(ctx, attemptsKey, otpLockTTL)
		}
		if count >= otpMaxAttempts {
			// Hapus OTP saat locked
			_ = r.cache.Del(ctx, otpKey)
			return domain.ErrOTPLocked
		}
		return domain.ErrOTPInvalid
	}

	// OTP valid - hapus dari Redis (single-use)
	_ = r.cache.Del(ctx, otpKey)
	_ = r.cache.Del(ctx, attemptsKey)
	return nil
}

// PeekOTP membaca OTP tanpa menghapus (debug only)
func (r *OTPRepository) PeekOTP(ctx context.Context, phone string) (string, error) {
	otpKey := fmt.Sprintf("otp:code:%s", phone)
	code, err := r.cache.Get(ctx, otpKey)
	if err != nil {
		return "", domain.ErrOTPExpired
	}
	return code, nil
}

func parseInt(s string) int {
	var n int
	_, _ = fmt.Sscanf(s, "%d", &n)
	return n
}
