// Package domain untuk handle data customer
package domain

import (
	"time"

	"github.com/google/uuid"
)

// Customer untuk simpan data customer
//
//nolint:govet // fieldalignment: mengorbankan sedikit byte demi keterbacaan struct domain
type Customer struct {
	ID        uuid.UUID
	Phone     string
	Name      string
	IsActive  bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Session untuk simpan data session
//
//nolint:govet // fieldalignment: mengorbankan sedikit byte demi keterbacaan struct domain
type Session struct {
	ID               uuid.UUID
	CustomerID       string
	RefreshTokenHash string
	DeviceInfo       string
	ExpiresAt        time.Time
	LastUsedAt       time.Time
	RevokedAt        *time.Time
	CreatedAt        time.Time
}
