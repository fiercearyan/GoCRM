// Package repository implements the Auth service persistence ports against
// PostgreSQL using pgx. All queries are parameterized (no string concatenation,
// no SELECT *), tenant-scoped, and soft-delete aware, per the Constitution.
package repository

import (
	"context"

	"github.com/gocrm/services/auth/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Repo is the Postgres-backed repository. A single Repo satisfies both
// service.UserRepository and service.TokenRepository.
type Repo struct {
	pool *pgxpool.Pool
}

// New constructs a Repo over a pgx pool.
func New(pool *pgxpool.Pool) *Repo { return &Repo{pool: pool} }

// Ping verifies database connectivity for readiness probes.
func (r *Repo) Ping(ctx context.Context) error { return r.pool.Ping(ctx) }

// userColumns is the explicit column list used everywhere a user is read.
const userColumns = `id, organization_id, email, password_hash, first_name, last_name,
	status, last_login_at, created_at, updated_at, created_by, updated_by, deleted_at`

// scanUser scans a row matching userColumns into a domain.User.
func scanUser(row pgx.Row) (*domain.User, error) {
	var u domain.User
	if err := row.Scan(
		&u.ID, &u.OrganizationID, &u.Email, &u.PasswordHash, &u.FirstName, &u.LastName,
		&u.Status, &u.LastLoginAt, &u.CreatedAt, &u.UpdatedAt, &u.CreatedBy, &u.UpdatedBy, &u.DeletedAt,
	); err != nil {
		return nil, err
	}
	return &u, nil
}
