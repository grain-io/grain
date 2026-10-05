package repository

import (
	"analytics/internal/entity"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"uuid"

	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrUserNotFound      = errors.New("user not found")
	ErrUserAlreadyExists = errors.New("user already exists")
	ErrRoleNotFound      = errors.New("role not found")
)

// PostgresUserRepository implements UserRepository for PostgreSQL storage.
type PostgresUserRepository struct {
	db *sql.DB
}

// NewPostgresUserRepository creates a new PostgresUserRepository instance.
func NewPostgresUserRepository(db *sql.DB) *PostgresUserRepository {
	return &PostgresUserRepository{db: db}
}

// CreateUser inserts a new user record.
func (r *PostgresUserRepository) CreateUser(ctx context.Context, user *entity.User) error {
	if r.db == nil {
		return errors.New("db connection is nil")
	}

	if user.ID == uuid.Nil() {
		user.ID = uuid.New()
	}
	now := time.Now().UTC()
	if user.CreatedAt.IsZero() {
		user.CreatedAt = now
	}
	if user.UpdatedAt.IsZero() {
		user.UpdatedAt = now
	}

	const query = `
		INSERT INTO users (id, email, password, full_name, role, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.db.ExecContext(
		ctx,
		query,
		user.ID,
		user.Email,
		user.Password,
		user.FullName,
		string(user.Role),
		user.IsActive,
		user.CreatedAt,
		user.UpdatedAt,
	)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			switch pgErr.Code {
			case "23505": // unique_violation
				return ErrUserAlreadyExists
			case "23503": // foreign_key_violation
				return ErrRoleNotFound
			}
		}
		return fmt.Errorf("insert user: %w", err)
	}

	return nil
}

// GetUserByID retrieves a user by ID.
func (r *PostgresUserRepository) GetUserByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	if r.db == nil {
		return nil, errors.New("db connection is nil")
	}

	const query = `
		SELECT id, email, password, full_name, role, is_active, created_at, updated_at
		FROM users
		WHERE id = $1
	`
	var (
		u        entity.User
		roleName string
	)
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&u.ID,
		&u.Email,
		&u.Password,
		&u.FullName,
		&roleName,
		&u.IsActive,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("get user by id: %w", err)
	}

	u.Role = entity.RoleName(roleName)
	return &u, nil
}

// GetUserByEmail retrieves a user by email.
func (r *PostgresUserRepository) GetUserByEmail(ctx context.Context, email string) (*entity.User, error) {
	if r.db == nil {
		return nil, errors.New("db connection is nil")
	}

	const query = `
		SELECT id, email, password, full_name, role, is_active, created_at, updated_at
		FROM users
		WHERE email = $1
	`
	var (
		u        entity.User
		roleName string
	)
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&u.ID,
		&u.Email,
		&u.Password,
		&u.FullName,
		&roleName,
		&u.IsActive,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("get user by email: %w", err)
	}

	u.Role = entity.RoleName(roleName)
	return &u, nil
}

// ListUsers returns all users ordered by creation date.
func (r *PostgresUserRepository) ListUsers(ctx context.Context) ([]*entity.User, error) {
	if r.db == nil {
		return nil, errors.New("db connection is nil")
	}

	const query = `
		SELECT id, email, password, full_name, role, is_active, created_at, updated_at
		FROM users
		ORDER BY created_at ASC
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list users query: %w", err)
	}
	defer rows.Close()

	var users []*entity.User
	for rows.Next() {
		var (
			u        entity.User
			roleName string
		)
		if err := rows.Scan(
			&u.ID,
			&u.Email,
			&u.Password,
			&u.FullName,
			&roleName,
			&u.IsActive,
			&u.CreatedAt,
			&u.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		u.Role = entity.RoleName(roleName)
		users = append(users, &u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}

	return users, nil
}

// CountUsers returns total number of users in the system.
func (r *PostgresUserRepository) CountUsers(ctx context.Context) (int64, error) {
	if r.db == nil {
		return 0, errors.New("db connection is nil")
	}

	const query = `SELECT COUNT(*) FROM users`
	var count int64
	if err := r.db.QueryRowContext(ctx, query).Scan(&count); err != nil {
		return 0, fmt.Errorf("count users: %w", err)
	}

	return count, nil
}

// UpdateUserRole updates the role of a user.
func (r *PostgresUserRepository) UpdateUserRole(ctx context.Context, id uuid.UUID, role entity.RoleName) error {
	if r.db == nil {
		return errors.New("db connection is nil")
	}

	const query = `
		UPDATE users
		SET role = $1, updated_at = NOW()
		WHERE id = $2
	`
	res, err := r.db.ExecContext(ctx, query, string(role), id)
	if err != nil {
		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == "23503" {
			return ErrRoleNotFound
		}
		return fmt.Errorf("update user role: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected: %w", err)
	}
	if rowsAffected == 0 {
		// Verify if role exists to return accurate error
		if _, roleErr := r.GetRole(ctx, role); roleErr != nil {
			return ErrRoleNotFound
		}
		return ErrUserNotFound
	}

	return nil
}

// UpdateUserStatus updates the active status of a user.
func (r *PostgresUserRepository) UpdateUserStatus(ctx context.Context, id uuid.UUID, isActive bool) error {
	if r.db == nil {
		return errors.New("db connection is nil")
	}

	const query = `
		UPDATE users
		SET is_active = $1, updated_at = NOW()
		WHERE id = $2
	`
	res, err := r.db.ExecContext(ctx, query, isActive, id)
	if err != nil {
		return fmt.Errorf("update user status: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return ErrUserNotFound
	}

	return nil
}

// GetRole retrieves a role and its permissions by name.
func (r *PostgresUserRepository) GetRole(ctx context.Context, name entity.RoleName) (*entity.Role, error) {
	if r.db == nil {
		return nil, errors.New("db connection is nil")
	}

	const roleQuery = `
		SELECT name, description
		FROM roles
		WHERE name = $1
	`
	var (
		roleName string
		desc     string
	)
	if err := r.db.QueryRowContext(ctx, roleQuery, string(name)).Scan(&roleName, &desc); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrRoleNotFound
		}
		return nil, fmt.Errorf("get role: %w", err)
	}

	const permQuery = `
		SELECT permission
		FROM role_permissions
		WHERE role_name = $1
		ORDER BY permission ASC
	`
	rows, err := r.db.QueryContext(ctx, permQuery, string(name))
	if err != nil {
		return nil, fmt.Errorf("get role permissions: %w", err)
	}
	defer rows.Close()

	var permissions []entity.Permission
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, fmt.Errorf("scan permission: %w", err)
		}
		permissions = append(permissions, entity.Permission(p))
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate permissions: %w", err)
	}

	return &entity.Role{
		Name:        entity.RoleName(roleName),
		Description: desc,
		Permissions: permissions,
	}, nil
}

// ListRoles returns all roles and their associated permissions.
func (r *PostgresUserRepository) ListRoles(ctx context.Context) ([]entity.Role, error) {
	if r.db == nil {
		return nil, errors.New("db connection is nil")
	}

	const rolesQuery = `
		SELECT name, description
		FROM roles
		ORDER BY name ASC
	`
	rows, err := r.db.QueryContext(ctx, rolesQuery)
	if err != nil {
		return nil, fmt.Errorf("list roles: %w", err)
	}
	defer rows.Close()

	rolesMap := make(map[entity.RoleName]*entity.Role)
	var order []entity.RoleName

	for rows.Next() {
		var (
			name string
			desc string
		)
		if err := rows.Scan(&name, &desc); err != nil {
			return nil, fmt.Errorf("scan role: %w", err)
		}
		rn := entity.RoleName(name)
		order = append(order, rn)
		rolesMap[rn] = &entity.Role{
			Name:        rn,
			Description: desc,
			Permissions: make([]entity.Permission, 0),
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate roles: %w", err)
	}

	const permsQuery = `
		SELECT role_name, permission
		FROM role_permissions
		ORDER BY role_name ASC, permission ASC
	`
	pRows, err := r.db.QueryContext(ctx, permsQuery)
	if err != nil {
		return nil, fmt.Errorf("list role permissions: %w", err)
	}
	defer pRows.Close()

	for pRows.Next() {
		var (
			roleName string
			perm     string
		)
		if err := pRows.Scan(&roleName, &perm); err != nil {
			return nil, fmt.Errorf("scan role permission: %w", err)
		}
		if role, exists := rolesMap[entity.RoleName(roleName)]; exists {
			role.Permissions = append(role.Permissions, entity.Permission(perm))
		}
	}
	if err := pRows.Err(); err != nil {
		return nil, fmt.Errorf("iterate role permissions: %w", err)
	}

	result := make([]entity.Role, 0, len(order))
	for _, rn := range order {
		result = append(result, *rolesMap[rn])
	}
	return result, nil
}
