package repository

import (
	"analytics/internal/entity"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
	"uuid"
)

var (
	ErrApplicationNotFound = errors.New("application not found")
)

// PostgresApplicationRepository implements ApplicationRepository for PostgreSQL storage.
type PostgresApplicationRepository struct {
	db *sql.DB
}

// NewPostgresApplicationRepository creates a new PostgresApplicationRepository instance.
func NewPostgresApplicationRepository(db *sql.DB) *PostgresApplicationRepository {
	return &PostgresApplicationRepository{db: db}
}

// CreateApplication inserts a new application record.
func (r *PostgresApplicationRepository) CreateApplication(ctx context.Context, app *entity.Application) error {
	if r.db == nil {
		return errors.New("db connection is nil")
	}

	if app.ID == uuid.Nil() {
		app.ID = uuid.New()
	}
	if app.Type == "" {
		app.Type = entity.AppTypeWeb
	}
	now := time.Now().UTC()
	if app.CreatedAt.IsZero() {
		app.CreatedAt = now
	}
	if app.UpdatedAt.IsZero() {
		app.UpdatedAt = now
	}

	const query = `
		INSERT INTO applications (id, name, type, description, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`
	_, err := r.db.ExecContext(
		ctx,
		query,
		app.ID,
		app.Name,
		string(app.Type),
		app.Description,
		app.IsActive,
		app.CreatedAt,
		app.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert application: %w", err)
	}

	return nil
}

// GetApplicationByID retrieves an application by ID.
func (r *PostgresApplicationRepository) GetApplicationByID(ctx context.Context, id uuid.UUID) (*entity.Application, error) {
	if r.db == nil {
		return nil, errors.New("db connection is nil")
	}

	const query = `
		SELECT id, name, type, description, is_active, created_at, updated_at
		FROM applications
		WHERE id = $1
	`
	var (
		app     entity.Application
		appType string
	)
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&app.ID,
		&app.Name,
		&appType,
		&app.Description,
		&app.IsActive,
		&app.CreatedAt,
		&app.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrApplicationNotFound
		}
		return nil, fmt.Errorf("get application by id: %w", err)
	}

	app.Type = entity.ApplicationType(appType)
	return &app, nil
}

// ListApplications retrieves all applications.
func (r *PostgresApplicationRepository) ListApplications(ctx context.Context) ([]*entity.Application, error) {
	if r.db == nil {
		return nil, errors.New("db connection is nil")
	}

	const query = `
			SELECT id, name, type, description, is_active, created_at, updated_at
			FROM applications
			ORDER BY created_at
		`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list applications query: %w", err)
	}
	defer rows.Close()

	var apps []*entity.Application
	for rows.Next() {
		var (
			app     entity.Application
			appType string
		)
		if err := rows.Scan(
			&app.ID,
			&app.Name,
			&appType,
			&app.Description,
			&app.IsActive,
			&app.CreatedAt,
			&app.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan application: %w", err)
		}
		app.Type = entity.ApplicationType(appType)
		apps = append(apps, &app)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate applications: %w", err)
	}

	return apps, nil
}

// UpdateApplication updates application details.
func (r *PostgresApplicationRepository) UpdateApplication(ctx context.Context, app *entity.Application) error {
	if r.db == nil {
		return errors.New("db connection is nil")
	}

	const query = `
		UPDATE applications
		SET name = $1, type = $2, description = $3, is_active = $4, updated_at = NOW()
		WHERE id = $5
	`
	res, err := r.db.ExecContext(ctx, query, app.Name, string(app.Type), app.Description, app.IsActive, app.ID)
	if err != nil {
		return fmt.Errorf("update application: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return ErrApplicationNotFound
	}

	return nil
}

// DeleteApplication deletes an application by ID.
func (r *PostgresApplicationRepository) DeleteApplication(ctx context.Context, id uuid.UUID) error {
	if r.db == nil {
		return errors.New("db connection is nil")
	}

	const query = `DELETE FROM applications WHERE id = $1`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete application: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return ErrApplicationNotFound
	}

	return nil
}

// ExistsActive checks if an active application with the given ID exists.
func (r *PostgresApplicationRepository) ExistsActive(ctx context.Context, id uuid.UUID) (bool, error) {
	if r.db == nil {
		return false, errors.New("db connection is nil")
	}

	const query = `SELECT EXISTS(SELECT 1 FROM applications WHERE id = $1 AND is_active = true)`
	var exists bool
	err := r.db.QueryRowContext(ctx, query, id).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check application exists: %w", err)
	}
	return exists, nil
}
