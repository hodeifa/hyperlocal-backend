package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/hodeifa/hyperlocal-backend/pkg/database"
	"github.com/hodeifa/hyperlocal-backend/services/customer/internal/domain"
)

// SessionRepository untuk ke repository session
type SessionRepository struct {
	db *database.DB
}

// NewSessionRepository untuk ke repository session baru
func NewSessionRepository(db *database.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

// CreateSession membuat sesi baru
func (r *SessionRepository) CreateSession(ctx context.Context, customerID, refreshHash, deviceInfo string, days int) error {
	_, err := r.db.Pool.Exec(ctx, `
		INSERT INTO customer_sessions (customer_id, refresh_token_hash, device_info, expires_at)
		VALUES ($1, $2, NULLIF($3::text, ''), NOW() + make_interval(days => $4::int))`,
		customerID, refreshHash, deviceInfo, days)
	if err != nil {
		return fmt.Errorf("create session: %w", err)
	}
	return nil
}

// RotateSession melakukan CAS (Compare-And-Swap) untuk rotasi token
func (r *SessionRepository) RotateSession(ctx context.Context, oldHash, newHash, deviceInfo string, days int) (*domain.Session, error) {
	var s domain.Session
	err := r.db.Pool.QueryRow(ctx, `
		UPDATE customer_sessions s
		SET refresh_token_hash = $2,
		    expires_at = NOW() + make_interval(days => $3::int),
		    last_used_at = NOW(),
		    device_info = COALESCE(NULLIF($4::text, ''), s.device_info)
		WHERE s.refresh_token_hash = $1
		  AND s.revoked_at IS NULL
		  AND s.expires_at > NOW()
		  AND EXISTS (SELECT 1 FROM customers c WHERE c.id = s.customer_id AND c.is_active = TRUE)
		RETURNING s.id, s.customer_id, s.refresh_token_hash, s.device_info, s.expires_at, s.last_used_at, s.revoked_at, s.created_at`,
		oldHash, newHash, days, deviceInfo,
	).Scan(&s.ID, &s.CustomerID, &s.RefreshTokenHash, &s.DeviceInfo, &s.ExpiresAt, &s.LastUsedAt, &s.RevokedAt, &s.CreatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrSessionInvalid
	}
	if err != nil {
		return nil, fmt.Errorf("rotate session: %w", err)
	}
	return &s, nil
}

// RevokeAllSessions mencabut semua sesi aktif user
func (r *SessionRepository) RevokeAllSessions(ctx context.Context, customerID string) error {
	_, err := r.db.Pool.Exec(ctx,
		`UPDATE customer_sessions SET revoked_at = NOW() WHERE customer_id = $1 AND revoked_at IS NULL`,
		customerID)
	if err != nil {
		return fmt.Errorf("revoke sessions: %w", err)
	}
	return nil
}
