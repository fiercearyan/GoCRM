package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/gocrm/pkg/pagination"
	"github.com/gocrm/services/auth/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const uniqueViolation = "23505"

// CreateOrganizationWithOwner creates the org, the owner user, and the owner
// role assignment in a single transaction so a partial tenant can never exist.
func (r *Repo) CreateOrganizationWithOwner(ctx context.Context, org *domain.Organization, owner *domain.User, ownerRoleName string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // rollback is a no-op after commit

	_, err = tx.Exec(ctx, `
		INSERT INTO organizations (id, name, slug, plan, is_active, created_at, updated_at, created_by, updated_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		org.ID, org.Name, org.Slug, org.Plan, org.IsActive, org.CreatedAt, org.UpdatedAt, org.CreatedBy, org.UpdatedBy)
	if err != nil {
		if isUnique(err) {
			return fmt.Errorf("organization slug taken: %w", domain.ErrEmailTaken)
		}
		return err
	}

	if err := insertUser(ctx, tx, owner); err != nil {
		return err
	}

	// Resolve the system owner role and assign it.
	var roleID string
	err = tx.QueryRow(ctx, `
		SELECT id FROM roles
		WHERE name = $1 AND is_system = true AND deleted_at IS NULL
		LIMIT 1`, ownerRoleName).Scan(&roleID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrRoleNotFound
		}
		return err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO user_roles (user_id, role_id, assigned_at, assigned_by)
		VALUES ($1,$2, now(), $3)`, owner.ID, roleID, owner.ID); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func insertUser(ctx context.Context, q pgxExecutor, u *domain.User) error {
	_, err := q.Exec(ctx, `
		INSERT INTO users (id, organization_id, email, password_hash, first_name, last_name,
			status, created_at, updated_at, created_by, updated_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
		u.ID, u.OrganizationID, u.Email, u.PasswordHash, u.FirstName, u.LastName,
		u.Status, u.CreatedAt, u.UpdatedAt, u.CreatedBy, u.UpdatedBy)
	if err != nil && isUnique(err) {
		return domain.ErrEmailTaken
	}
	return err
}

// pgxExecutor is satisfied by both *pgxpool.Pool and pgx.Tx.
type pgxExecutor interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// FindOrganizationBySlug returns a non-deleted organization by slug.
func (r *Repo) FindOrganizationBySlug(ctx context.Context, slug string) (*domain.Organization, error) {
	var o domain.Organization
	err := r.pool.QueryRow(ctx, `
		SELECT id, name, slug, plan, is_active, created_at, updated_at, created_by, updated_by, deleted_at
		FROM organizations
		WHERE slug = $1 AND deleted_at IS NULL`, slug).
		Scan(&o.ID, &o.Name, &o.Slug, &o.Plan, &o.IsActive, &o.CreatedAt, &o.UpdatedAt, &o.CreatedBy, &o.UpdatedBy, &o.DeletedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrOrganizationNotFound
		}
		return nil, err
	}
	return &o, nil
}

// FindUserByEmail returns a non-deleted user by tenant + email.
func (r *Repo) FindUserByEmail(ctx context.Context, orgID, email string) (*domain.User, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT `+userColumns+`
		FROM users
		WHERE organization_id = $1 AND lower(email) = lower($2) AND deleted_at IS NULL`, orgID, email)
	u, err := scanUser(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, err
	}
	return u, nil
}

// FindUserByID returns a non-deleted user by tenant + id.
func (r *Repo) FindUserByID(ctx context.Context, orgID, id string) (*domain.User, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT `+userColumns+`
		FROM users
		WHERE organization_id = $1 AND id = $2 AND deleted_at IS NULL`, orgID, id)
	u, err := scanUser(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, err
	}
	return u, nil
}

// CreateUser inserts a new user.
func (r *Repo) CreateUser(ctx context.Context, u *domain.User) error {
	return insertUser(ctx, r.pool, u)
}

// UpdateUser updates mutable user fields.
func (r *Repo) UpdateUser(ctx context.Context, u *domain.User) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE users
		SET first_name = $1, last_name = $2, status = $3, last_login_at = $4,
			updated_at = $5, updated_by = $6
		WHERE id = $7 AND organization_id = $8 AND deleted_at IS NULL`,
		u.FirstName, u.LastName, u.Status, u.LastLoginAt, u.UpdatedAt, u.UpdatedBy, u.ID, u.OrganizationID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrUserNotFound
	}
	return nil
}

// SetLastLogin records the last successful login time.
func (r *Repo) SetLastLogin(ctx context.Context, userID string, at time.Time) error {
	_, err := r.pool.Exec(ctx, `UPDATE users SET last_login_at = $1, updated_at = now() WHERE id = $2`, at, userID)
	return err
}

// ListUsers returns a tenant-scoped, paginated, optionally filtered list.
func (r *Repo) ListUsers(ctx context.Context, orgID string, p pagination.Params) ([]domain.User, int64, error) {
	args := []any{orgID}
	where := []string{"organization_id = $1", "deleted_at IS NULL"}
	if status, ok := p.Filters["status"]; ok {
		args = append(args, status)
		where = append(where, fmt.Sprintf("status = $%d", len(args)))
	}
	whereClause := strings.Join(where, " AND ")

	var total int64
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM users WHERE `+whereClause, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	orderBy := "created_at DESC"
	if p.SortBy != "" {
		dir := "ASC"
		if p.SortDesc {
			dir = "DESC"
		}
		orderBy = p.SortBy + " " + dir // p.SortBy is allow-listed in the handler
	}
	args = append(args, p.Limit(), p.Offset())
	query := fmt.Sprintf(`SELECT %s FROM users WHERE %s ORDER BY %s LIMIT $%d OFFSET $%d`,
		userColumns, whereClause, orderBy, len(args)-1, len(args))

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var users []domain.User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, 0, err
		}
		users = append(users, *u)
	}
	return users, total, rows.Err()
}

func isUnique(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == uniqueViolation
}
