// Package utils adalah package yang digunakan untuk bantuan
package utils

import (
	"errors"
	"regexp"
	"strings"
)

var (
	// ErrInvalidPhone digunakan untuk invalid phone number
	ErrInvalidPhone = errors.New("invalid phone number")
	rawPhoneChars   = regexp.MustCompile(`^\+?[0-9\s().-]+$`)
	nonDigit        = regexp.MustCompile(`\D+`)
	idMobile        = regexp.MustCompile(`^628[1-9]\d{7,10}$`)
)

// NormalizePhone mengkonversi berbagai format nomor HP ke format kanonik 628xxxxxxxxx
func NormalizePhone(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", ErrInvalidPhone
	}
	if !rawPhoneChars.MatchString(raw) {
		return "", ErrInvalidPhone
	}
	d := nonDigit.ReplaceAllString(raw, "")
	switch {
	case strings.HasPrefix(d, "62"):
		// sudah berkode negara
	case strings.HasPrefix(d, "0"):
		d = "62" + d[1:]
	case strings.HasPrefix(d, "8"):
		d = "62" + d
	default:
		return "", ErrInvalidPhone
	}
	if !idMobile.MatchString(d) {
		return "", ErrInvalidPhone
	}
	return d, nil
}
