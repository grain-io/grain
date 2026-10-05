package repository

import (
	"analytics/internal/entity"
	"testing"

	"github.com/google/uuid"
)

func TestPostgresUserRepository_NilDB(t *testing.T) {
	ctx := t.Context()
	repo := NewPostgresUserRepository(nil)

	if err := repo.CreateUser(ctx, &entity.User{Email: "test@example.com"}); err == nil {
		t.Error("expected error for nil db in CreateUser, got nil")
	}

	if _, err := repo.GetUserByID(ctx, uuid.New()); err == nil {
		t.Error("expected error for nil db in GetUserByID, got nil")
	}

	if _, err := repo.GetUserByEmail(ctx, "test@example.com"); err == nil {
		t.Error("expected error for nil db in GetUserByEmail, got nil")
	}

	if _, err := repo.ListUsers(ctx); err == nil {
		t.Error("expected error for nil db in ListUsers, got nil")
	}

	if err := repo.UpdateUserRole(ctx, uuid.New(), entity.RoleAdmin); err == nil {
		t.Error("expected error for nil db in UpdateUserRole, got nil")
	}

	if err := repo.UpdateUserStatus(ctx, uuid.New(), false); err == nil {
		t.Error("expected error for nil db in UpdateUserStatus, got nil")
	}

	if _, err := repo.GetRole(ctx, entity.RoleAdmin); err == nil {
		t.Error("expected error for nil db in GetRole, got nil")
	}

	if _, err := repo.ListRoles(ctx); err == nil {
		t.Error("expected error for nil db in ListRoles, got nil")
	}
}
