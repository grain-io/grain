package service_test

import (
	"analytics/internal/entity"
	"analytics/internal/service"
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

type mockUserRepository struct {
	mu      sync.RWMutex
	users   map[uuid.UUID]*entity.User
	byEmail map[string]uuid.UUID
	roles   map[entity.RoleName]entity.Role
}

func newMockUserRepository() *mockUserRepository {
	return &mockUserRepository{
		users:   make(map[uuid.UUID]*entity.User),
		byEmail: make(map[string]uuid.UUID),
		roles:   entity.DefaultRoles(),
	}
}

func (r *mockUserRepository) CreateUser(_ context.Context, user *entity.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.byEmail[user.Email]; exists {
		return errors.New("user already exists")
	}
	if _, exists := r.roles[user.Role]; !exists {
		return errors.New("role not found")
	}

	uCopy := *user
	r.users[user.ID] = &uCopy
	r.byEmail[user.Email] = user.ID
	return nil
}

func (r *mockUserRepository) GetUserByID(_ context.Context, id uuid.UUID) (*entity.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, exists := r.users[id]
	if !exists {
		return nil, errors.New("user not found")
	}
	uCopy := *user
	return &uCopy, nil
}

func (r *mockUserRepository) GetUserByEmail(_ context.Context, email string) (*entity.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	id, exists := r.byEmail[email]
	if !exists {
		return nil, errors.New("user not found")
	}
	user := r.users[id]
	uCopy := *user
	return &uCopy, nil
}

func (r *mockUserRepository) ListUsers(_ context.Context) ([]*entity.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]*entity.User, 0, len(r.users))
	for _, u := range r.users {
		uCopy := *u
		list = append(list, &uCopy)
	}
	return list, nil
}

func (r *mockUserRepository) CountUsers(_ context.Context) (int64, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return int64(len(r.users)), nil
}

func (r *mockUserRepository) UpdateUserRole(_ context.Context, id uuid.UUID, role entity.RoleName) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	user, exists := r.users[id]
	if !exists {
		return errors.New("user not found")
	}
	if _, roleExists := r.roles[role]; !roleExists {
		return errors.New("role not found")
	}
	user.Role = role
	return nil
}

func (r *mockUserRepository) UpdateUserStatus(_ context.Context, id uuid.UUID, isActive bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	user, exists := r.users[id]
	if !exists {
		return errors.New("user not found")
	}
	user.IsActive = isActive
	return nil
}

func (r *mockUserRepository) GetRole(_ context.Context, name entity.RoleName) (*entity.Role, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	role, exists := r.roles[name]
	if !exists {
		return nil, errors.New("role not found")
	}
	return &role, nil
}

func (r *mockUserRepository) ListRoles(_ context.Context) ([]entity.Role, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	roles := make([]entity.Role, 0, len(r.roles))
	for _, role := range r.roles {
		roles = append(roles, role)
	}
	return roles, nil
}

func setupAuthService() (*service.UserService, *mockUserRepository) {
	repo := newMockUserRepository()
	authSvc := service.NewUserService(repo, "test-secret-key-12345", 1*time.Hour)
	return authSvc, repo
}

func TestAuthService_RegisterAndLogin(t *testing.T) {
	ctx := t.Context()
	authSvc, _ := setupAuthService()

	// 1. Успешная регистрация
	user, err := authSvc.Register(ctx, "user@example.com", "securepassword", "John Doe", entity.RoleManager)
	if err != nil {
		t.Fatalf("unexpected register error: %v", err)
	}
	if user.Email != "user@example.com" || user.Role != entity.RoleManager {
		t.Errorf("unexpected user: %+v", user)
	}

	// 2. Повторная регистрация с тем же email
	_, err = authSvc.Register(ctx, "user@example.com", "otherpassword", "Jane Doe", entity.RoleViewer)
	if err == nil {
		t.Fatalf("expected error on duplicate email registration")
	}

	// 3. Успешный логин
	token, loggedUser, err := authSvc.Login(ctx, "user@example.com", "securepassword")
	if err != nil {
		t.Fatalf("unexpected login error: %v", err)
	}
	if token == "" || loggedUser.ID != user.ID {
		t.Errorf("invalid login response: token=%s, user=%+v", token, loggedUser)
	}

	// 4. Неверный пароль
	_, _, err = authSvc.Login(ctx, "user@example.com", "wrongpassword")
	if err == nil {
		t.Fatalf("expected error on wrong password")
	}

	// 5. Верификация токена
	verifiedUser, err := authSvc.VerifyToken(ctx, token)
	if err != nil {
		t.Fatalf("unexpected token verify error: %v", err)
	}
	if verifiedUser.ID != user.ID {
		t.Errorf("verified user ID mismatch: got %v, want %v", verifiedUser.ID, user.ID)
	}
}

func TestAuthService_SetupInitialAdmin(t *testing.T) {
	ctx := t.Context()
	authSvc, _ := setupAuthService()

	// Initial setup
	adminUser, token, err := authSvc.SetupInitialAdmin(ctx, "root@example.com", "rootpass123", "Root Admin")
	if err != nil {
		t.Fatalf("setup initial admin failed: %v", err)
	}
	if adminUser.Role != entity.RoleAdmin || token == "" {
		t.Errorf("invalid setup result: user=%+v, token=%s", adminUser, token)
	}

	// Repeated setup must fail
	_, _, err = authSvc.SetupInitialAdmin(ctx, "second@example.com", "pass123", "Second Admin")
	if err == nil {
		t.Fatalf("expected error on second setup initial admin")
	}
}

func TestAuthService_RBAC_Permissions(t *testing.T) {
	ctx := t.Context()
	authSvc, _ := setupAuthService()

	// Admin имеет доступ ко всему
	allowed, err := authSvc.HasPermission(ctx, entity.RoleAdmin, entity.PermUsersDelete)
	if err != nil || !allowed {
		t.Errorf("admin should have wildcard permissions, got allowed=%v, err=%v", allowed, err)
	}

	// Manager может читать события и управлять приложениями
	allowed, err = authSvc.HasPermission(ctx, entity.RoleManager, entity.PermEventsRead)
	if err != nil || !allowed {
		t.Errorf("manager should have PermEventsRead")
	}
	allowed, err = authSvc.HasPermission(ctx, entity.RoleManager, entity.PermUsersDelete)
	if err != nil || allowed {
		t.Errorf("manager should NOT have PermUsersDelete")
	}

	// Viewer может только просматривать отчеты
	allowed, err = authSvc.HasPermission(ctx, entity.RoleViewer, entity.PermReportsRead)
	if err != nil || !allowed {
		t.Errorf("viewer should have PermReportsRead")
	}
	allowed, err = authSvc.HasPermission(ctx, entity.RoleViewer, entity.PermEventsWrite)
	if err != nil || allowed {
		t.Errorf("viewer should NOT have PermEventsWrite")
	}
}

func TestAuthService_UserManagement(t *testing.T) {
	ctx := t.Context()
	authSvc, _ := setupAuthService()

	user, err := authSvc.Register(ctx, "test@example.com", "pass123", "Test User", entity.RoleViewer)
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}

	// Изменение роли
	if err := authSvc.UpdateUserRole(ctx, user.ID, entity.RoleAnalyst); err != nil {
		t.Fatalf("update role failed: %v", err)
	}

	updated, err := authSvc.GetUser(ctx, user.ID)
	if err != nil {
		t.Fatalf("get user failed: %v", err)
	}
	if updated.Role != entity.RoleAnalyst {
		t.Errorf("expected role %s, got %s", entity.RoleAnalyst, updated.Role)
	}

	// Деактивация пользователя
	if err := authSvc.UpdateUserStatus(ctx, user.ID, false); err != nil {
		t.Fatalf("update status failed: %v", err)
	}

	// Логин деактивированного пользователя должен завершаться ошибкой
	_, _, err = authSvc.Login(ctx, "test@example.com", "pass123")
	if err == nil {
		t.Fatalf("expected login error for deactivated user")
	}
}
