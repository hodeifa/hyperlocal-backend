// Package errors adalah package yang menghandle daftar error
package errors

import "errors"

var (
	// ErrInternal adalah General / System Errors
	ErrInternal = errors.New("internal server error")

	// ErrOTPRateLimitPhone Auth & OTP Errors (Issue #46)
	ErrOTPRateLimitPhone = errors.New("too many OTP requests for this phone number")
	// ErrOTPRateLimitIP Auth & OTP Errors (Issue #46)
	ErrOTPRateLimitIP = errors.New("too many OTP requests from this IP address")
	// ErrInvalidPhoneFormat Auth & OTP Errors (Issue #46)
	ErrInvalidPhoneFormat = errors.New("invalid phone number format, must be E.164 with +62 prefix")
	// ErrInvalidOTP Auth & OTP Errors (Issue #46)
	ErrInvalidOTP = errors.New("invalid or expired OTP")

	// ErrCustomerAlreadyExists dll, Customer / User Errors
	ErrCustomerAlreadyExists = errors.New("customer with this phone number already exists")
	// ErrCustomerNotFound Auth & OTP Errors (Issue #46)
	ErrCustomerNotFound = errors.New("customer not found")
)
