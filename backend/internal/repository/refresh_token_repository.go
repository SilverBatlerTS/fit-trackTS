package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// refreshTokenRepository implements service.RefreshTokenRepository
type refreshTokenRepository struct {
	pool *pgxpool.Pool
}

// NewRefreshTokenRepository creates a new refresh token repository
func NewRefreshTokenRepository(pool *pgxpool.Pool) *refreshTokenRepository {
	return &refreshTokenRepository{pool: pool}
}

// Store stores a refresh token
func (r *refreshTokenRepository) Store(userID uuid.UUID, tokenHash string, expiresAt time.Time) error {
	query := `
		INSERT INTO refresh_tokens (id, user_id, token_hash, expires_at, created_at)
		VALUES (uuid_generate_v4(), $1, $2, $3, CURRENT_TIMESTAMP)
	`

	ctx := context.Background()
	_, err := r.pool.Exec(ctx, query, userID, tokenHash, expiresAt)
	if err != nil {
		return fmt.Errorf("failed to store refresh token: %w", err)
	}

	return nil
}

// Get checks if a refresh token exists
func (r *refreshTokenRepository) Get(userID uuid.UUID, tokenHash string) (bool, error) {
	query := `
		SELECT COUNT(*) > 0
		FROM refresh_tokens
		WHERE user_id = $1 AND token_hash = $2 AND expires_at > CURRENT_TIMESTAMP
	`

	ctx := context.Background()
	var exists bool
	err := r.pool.QueryRow(ctx, query, userID, tokenHash).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to get refresh token: %w", err)
	}

	return exists, nil
}

// Delete deletes a refresh token
func (r *refreshTokenRepository) Delete(userID uuid.UUID, tokenHash string) error {
	query := `DELETE FROM refresh_tokens WHERE user_id = $1 AND token_hash = $2`

	ctx := context.Background()
	_, err := r.pool.Exec(ctx, query, userID, tokenHash)
	if err != nil {
		return fmt.Errorf("failed to delete refresh token: %w", err)
	}

	return nil
}

// DeleteAllForUser deletes all refresh tokens for a user
func (r *refreshTokenRepository) DeleteAllForUser(userID uuid.UUID) error {
	query := `DELETE FROM refresh_tokens WHERE user_id = $1`

	ctx := context.Background()
	_, err := r.pool.Exec(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("failed to delete all refresh tokens: %w", err)
	}

	return nil
}

// CleanupExpiredTokens removes expired tokens (can be called periodically)
func (r *refreshTokenRepository) CleanupExpiredTokens() error {
	query := `DELETE FROM refresh_tokens WHERE expires_at < CURRENT_TIMESTAMP`

	ctx := context.Background()
	_, err := r.pool.Exec(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to cleanup expired tokens: %w", err)
	}

	return nil
}
