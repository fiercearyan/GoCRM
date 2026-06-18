package repository

import (
	"context"
	"errors"

	"github.com/gocrm/services/auth/internal/domain"
	"github.com/jackc/pgx/v5"
)

// ResolvePermissions returns the distinct permission codes granted to a user
// via their roles. This is the hot path for RBAC and is cached upstream.
func (r *Repo) ResolvePermissions(ctx context.Context, userID string) ([]string, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT DISTINCT p.code
		FROM user_roles ur
		JOIN role_permissions rp ON rp.role_id = ur.role_id
		JOIN permissions p ON p.id = rp.permission_id
		WHERE ur.user_id = $1
		ORDER BY p.code`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var perms []string
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, err
		}
		perms = append(perms, code)
	}
	return perms, rows.Err()
}

// ResolveRoleNames returns the names of the roles assigned to a user.
func (r *Repo) ResolveRoleNames(ctx context.Context, userID string) ([]string, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT ro.name
		FROM user_roles ur
		JOIN roles ro ON ro.id = ur.role_id
		WHERE ur.user_id = $1 AND ro.deleted_at IS NULL
		ORDER BY ro.name`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, rows.Err()
}

const roleColumns = `id, organization_id, name, description, is_system, created_at, updated_at, created_by, updated_by, deleted_at`

func scanRole(row pgx.Row) (*domain.Role, error) {
	var ro domain.Role
	if err := row.Scan(&ro.ID, &ro.OrganizationID, &ro.Name, &ro.Description, &ro.IsSystem,
		&ro.CreatedAt, &ro.UpdatedAt, &ro.CreatedBy, &ro.UpdatedBy, &ro.DeletedAt); err != nil {
		return nil, err
	}
	return &ro, nil
}

// FindRoleByName resolves a role visible to the tenant (its own or a system role).
func (r *Repo) FindRoleByName(ctx context.Context, orgID, name string) (*domain.Role, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT `+roleColumns+`
		FROM roles
		WHERE name = $2 AND deleted_at IS NULL
		  AND (organization_id = $1 OR organization_id IS NULL)
		ORDER BY organization_id NULLS LAST
		LIMIT 1`, orgID, name)
	ro, err := scanRole(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrRoleNotFound
		}
		return nil, err
	}
	return ro, nil
}

// FindRoleByID resolves a role by id visible to the tenant.
func (r *Repo) FindRoleByID(ctx context.Context, orgID, id string) (*domain.Role, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT `+roleColumns+`
		FROM roles
		WHERE id = $2 AND deleted_at IS NULL
		  AND (organization_id = $1 OR organization_id IS NULL)`, orgID, id)
	ro, err := scanRole(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrRoleNotFound
		}
		return nil, err
	}
	return ro, nil
}

// ListRoles returns system roles plus the tenant's own roles.
func (r *Repo) ListRoles(ctx context.Context, orgID string) ([]domain.Role, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT `+roleColumns+`
		FROM roles
		WHERE deleted_at IS NULL AND (organization_id = $1 OR organization_id IS NULL)
		ORDER BY is_system DESC, name`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []domain.Role
	for rows.Next() {
		ro, err := scanRole(rows)
		if err != nil {
			return nil, err
		}
		roles = append(roles, *ro)
	}
	return roles, rows.Err()
}

// AssignRole grants a role to a user (idempotent).
func (r *Repo) AssignRole(ctx context.Context, userID, roleID, assignedBy string) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO user_roles (user_id, role_id, assigned_at, assigned_by)
		VALUES ($1,$2, now(), $3)
		ON CONFLICT (user_id, role_id) DO NOTHING`, userID, roleID, assignedBy)
	return err
}

// RemoveRole revokes a role from a user.
func (r *Repo) RemoveRole(ctx context.Context, userID, roleID string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM user_roles WHERE user_id = $1 AND role_id = $2`, userID, roleID)
	return err
}
