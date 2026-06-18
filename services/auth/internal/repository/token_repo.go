package repository

import (
	"context"
	"errors"

	"github.com/gocrm/services/auth/internal/domain"
	"github.com/jackc/pgx/v5"
)

// StoreRefreshToken persists a refresh token (hash only).
func (r *Repo) StoreRefreshToken(ctx context.Context, t *domain.RefreshToken) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO refresh_tokens (id, user_id, organization_id, token_hash, user_agent, ip_address, expires_at, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		t.ID, t.UserID, t.OrganizationID, t.TokenHash, t.UserAgent, t.IPAddress, t.ExpiresAt, t.CreatedAt)
	return err
}

// FindRefreshTokenByHash looks up a refresh token by its hash.
func (r *Repo) FindRefreshTokenByHash(ctx context.Context, hash string) (*domain.RefreshToken, error) {
	var t domain.RefreshToken
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_id, organization_id, token_hash, user_agent, ip_address, expires_at, revoked_at, created_at
		FROM refresh_tokens
		WHERE token_hash = $1`, hash).
		Scan(&t.ID, &t.UserID, &t.OrganizationID, &t.TokenHash, &t.UserAgent, &t.IPAddress, &t.ExpiresAt, &t.RevokedAt, &t.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrRefreshNotFound
		}
		return nil, err
	}
	return &t, nil
}

// RevokeRefreshToken marks a single token revoked (idempotent).
func (r *Repo) RevokeRefreshToken(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE refresh_tokens SET revoked_at = now()
		WHERE id = $1 AND revoked_at IS NULL`, id)
	return err
}

// RevokeAllForUser revokes every active token for a user (theft response).
func (r *Repo) RevokeAllForUser(ctx context.Context, userID string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE refresh_tokens SET revoked_at = now()
		WHERE user_id = $1 AND revoked_at IS NULL`, userID)
	return err
}
