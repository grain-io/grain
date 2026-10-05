package handler_test

import (
	"analytics/internal/entity"
	"analytics/internal/handler"
	"analytics/internal/service"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

type mockUserRepo struct {
	mu      sync.RWMutex
	users   map[uuid.UUID]*entity.User
	byEmail map[string]uuid.UUID
	roles   map[entity.RoleName]entity.Role
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{
		users:   make(map[uuid.UUID]*entity.User),
		byEmail: make(map[string]uuid.UUID),
		roles:   entity.DefaultRoles(),
	}
}

func (r *mockUserRepo) CreateUser(_ context.Context, user *entity.User) error {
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

func (r *mockUserRepo) GetUserByID(_ context.Context, id uuid.UUID) (*entity.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, exists := r.users[id]
	if !exists {
		return nil, errors.New("user not found")
	}
	uCopy := *user
	return &uCopy, nil
}

func (r *mockUserRepo) GetUserByEmail(_ context.Context, email string) (*entity.User, error) {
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

func (r *mockUserRepo) ListUsers(_ context.Context) ([]*entity.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	list := make([]*entity.User, 0, len(r.users))
	for _, u := range r.users {
		uCopy := *u
		list = append(list, &uCopy)
	}
	return list, nil
}

func (r *mockUserRepo) CountUsers(_ context.Context) (int64, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return int64(len(r.users)), nil
}

func (r *mockUserRepo) UpdateUserRole(_ context.Context, id uuid.UUID, role entity.RoleName) error {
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

func (r *mockUserRepo) UpdateUserStatus(_ context.Context, id uuid.UUID, isActive bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	user, exists := r.users[id]
	if !exists {
		return errors.New("user not found")
	}
	user.IsActive = isActive
	return nil
}

func (r *mockUserRepo) GetRole(_ context.Context, name entity.RoleName) (*entity.Role, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	role, exists := r.roles[name]
	if !exists {
		return nil, errors.New("role not found")
	}
	return &role, nil
}

func (r *mockUserRepo) ListRoles(_ context.Context) ([]entity.Role, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	roles := make([]entity.Role, 0, len(r.roles))
	for _, role := range r.roles {
		roles = append(roles, role)
	}
	return roles, nil
}

func setupTestApp(t *testing.T) (*fiber.App, *service.UserService) {
	t.Helper()
	repo := newMockUserRepo()
	authSvc := service.NewUserService(repo, "test-secret-key-9999", time.Hour)

	// Регистрируем admin и viewer
	_, _ = authSvc.Register(t.Context(), "admin@test.com", "admin123", "Admin User", entity.RoleAdmin)
	_, _ = authSvc.Register(t.Context(), "viewer@test.com", "viewer123", "Viewer User", entity.RoleViewer)

	app := fiber.New()
	mockEventSvc := &mockEventService{}
	h := handler.NewHandler(mockEventSvc, handler.WithUserService(authSvc))
	h.RegisterRoutes(app)

	return app, authSvc
}

func loginHelper(t *testing.T, app *fiber.App, email, password string) string {
	t.Helper()
	payload := map[string]string{
		"email":    email,
		"password": password,
	}
	body, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("login request failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	var authResp handler.AuthResponse
	if err := json.NewDecoder(resp.Body).Decode(&authResp); err != nil {
		t.Fatalf("failed to decode login response: %v", err)
	}
	return authResp.Token
}

func TestAuthEndpoints_RegisterAndLogin(t *testing.T) {
	app, _ := setupTestApp(t)

	t.Run("successful registration", func(t *testing.T) {
		payload := map[string]string{
			"email":     "newuser@test.com",
			"password":  "mypassword",
			"full_name": "New User",
			"role":      "analyst",
		}
		body, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.StatusCode != http.StatusCreated {
			t.Fatalf("expected status %d, got %d", http.StatusCreated, resp.StatusCode)
		}
	})

	t.Run("duplicate registration fails", func(t *testing.T) {
		payload := map[string]string{
			"email":    "admin@test.com",
			"password": "mypassword",
		}
		body, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.StatusCode != http.StatusConflict {
			t.Fatalf("expected status %d, got %d", http.StatusConflict, resp.StatusCode)
		}
	})
}

func TestAuthEndpoints_Me(t *testing.T) {
	app, _ := setupTestApp(t)
	token := loginHelper(t, app, "admin@test.com", "admin123")

	t.Run("authorized", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))

		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
		}

		var user entity.User
		if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
			t.Fatalf("decode user failed: %v", err)
		}
		if user.Email != "admin@test.com" || user.Role != entity.RoleAdmin {
			t.Errorf("unexpected user data: %+v", user)
		}
	})

	t.Run("unauthorized without token", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.StatusCode != http.StatusUnauthorized {
			t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, resp.StatusCode)
		}
	})
}

func TestRBAC_AccessControl(t *testing.T) {
	app, _ := setupTestApp(t)
	adminToken := loginHelper(t, app, "admin@test.com", "admin123")
	viewerToken := loginHelper(t, app, "viewer@test.com", "viewer123")

	t.Run("admin can list users", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", adminToken))

		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
		}
	})

	t.Run("viewer cannot list users (forbidden)", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", viewerToken))

		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.StatusCode != http.StatusForbidden {
			t.Fatalf("expected status %d, got %d", http.StatusForbidden, resp.StatusCode)
		}
	})

	t.Run("admin can update user role", func(t *testing.T) {
		// Получаем viewer пользователя
		listReq := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
		listReq.Header.Set("Authorization", fmt.Sprintf("Bearer %s", adminToken))
		listResp, _ := app.Test(listReq)
		var users []entity.User
		_ = json.NewDecoder(listResp.Body).Decode(&users)

		var viewerUser entity.User
		for _, u := range users {
			if u.Email == "viewer@test.com" {
				viewerUser = u
				break
			}
		}

		updatePayload := map[string]string{"role": "manager"}
		body, _ := json.Marshal(updatePayload)
		req := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/v1/users/%s/role", viewerUser.ID), bytes.NewReader(body))
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", adminToken))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
		}
	})
}

func TestAuthEndpoints_Setup(t *testing.T) {
	repo := newMockUserRepo()
	authSvc := service.NewUserService(repo, "test-secret-key-9999", time.Hour)
	app := fiber.New()
	mockEventSvc := &mockEventService{}
	h := handler.NewHandler(mockEventSvc, handler.WithUserService(authSvc))
	h.RegisterRoutes(app)

	// 1. Проверяем статус setup: needs_setup = true
	reqStatus := httptest.NewRequest(http.MethodGet, "/api/v1/auth/setup-status", nil)
	respStatus, err := app.Test(reqStatus)
	if err != nil {
		t.Fatalf("setup status failed: %v", err)
	}
	if respStatus.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", respStatus.StatusCode)
	}
	var status handler.SetupStatusResponse
	_ = json.NewDecoder(respStatus.Body).Decode(&status)
	if !status.NeedsSetup || status.UserCount != 0 {
		t.Errorf("expected needs_setup=true and user_count=0, got %+v", status)
	}

	// 2. Создаем первого администратора через /api/v1/auth/setup
	setupPayload := map[string]string{
		"email":     "firstadmin@test.com",
		"password":  "adminpass123",
		"full_name": "First Admin",
	}
	body, _ := json.Marshal(setupPayload)
	reqSetup := httptest.NewRequest(http.MethodPost, "/api/v1/auth/setup", bytes.NewReader(body))
	reqSetup.Header.Set("Content-Type", "application/json")
	respSetup, err := app.Test(reqSetup)
	if err != nil {
		t.Fatalf("setup request failed: %v", err)
	}
	if respSetup.StatusCode != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", respSetup.StatusCode)
	}
	var authResp handler.AuthResponse
	_ = json.NewDecoder(respSetup.Body).Decode(&authResp)
	if authResp.Token == "" || authResp.User.Role != entity.RoleAdmin {
		t.Errorf("invalid setup auth resp: %+v", authResp)
	}

	// 3. Повторный setup-status должен вернуть needs_setup = false
	reqStatus2 := httptest.NewRequest(http.MethodGet, "/api/v1/auth/setup-status", nil)
	respStatus2, _ := app.Test(reqStatus2)
	var status2 handler.SetupStatusResponse
	_ = json.NewDecoder(respStatus2.Body).Decode(&status2)
	if status2.NeedsSetup || status2.UserCount != 1 {
		t.Errorf("expected needs_setup=false, got %+v", status2)
	}
}
