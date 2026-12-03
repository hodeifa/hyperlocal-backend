package utils

import (
	"strings"
	"unicode"
)

// SanitizeLabel membersihkan string dari control characters dan membatasi panjang
func SanitizeLabel(s string, limit int) string {
	s = strings.ToValidUTF8(s, "")
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
	if rs := []rune(s); len(rs) > limit {
		s = string(rs[:limit])
	}
	return strings.TrimSpace(s)
}
