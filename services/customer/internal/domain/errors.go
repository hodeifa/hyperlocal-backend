// Package domain untuk simpan data error
package domain

import "errors"

var (
	// ErrInvalidPhone error data
	ErrInvalidPhone = errors.New("invalid phone number")
	// ErrOTPInvalid error data
	ErrOTPInvalid = errors.New("otp invalid")
	// ErrOTPExpired error data
	ErrOTPExpired = errors.New("otp expired or not found")
	// ErrOTPLocked error data
	ErrOTPLocked = errors.New("otp verification locked")
	// ErrOTPRateLimitPhone error data
	ErrOTPRateLimitPhone = errors.New("otp request rate limit exceeded for phone")
	// ErrOTPRateLimitIP error data
	ErrOTPRateLimitIP = errors.New("otp request rate limit exceeded for ip")
	// ErrCustomerNotFound error data
	ErrCustomerNotFound = errors.New("customer not found")
	// ErrCustomerInactive error data
	ErrCustomerInactive = errors.New("customer inactive")
	// ErrSessionInvalid error data
	ErrSessionInvalid = errors.New("refresh token invalid, expired, or revoked")
	// ErrNameEmpty error data
	ErrNameEmpty = errors.New("name cannot be empty")
	// ErrNameTooLong error data
	ErrNameTooLong = errors.New("name exceeds maximum length")
)
