package handler_test

import (
	"analytics/internal/entity"
	"analytics/internal/handler"
	"analytics/internal/service"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

type mockAppService struct {
	apps        map[uuid.UUID]*entity.Application
	validateErr error
}

func newMockAppService() *mockAppService {
	return &mockAppService{
		apps: make(map[uuid.UUID]*entity.Application),
	}
}

func (m *mockAppService) CreateApplication(ctx context.Context, name string, appType entity.ApplicationType, description string) (*entity.Application, error) {
	app := &entity.Application{
		ID:          uuid.New(),
		Name:        name,
		Type:        appType,
		Description: description,
		IsActive:    true,
	}
	m.apps[app.ID] = app
	return app, nil
}

func (m *mockAppService) GetApplication(ctx context.Context, id uuid.UUID) (*entity.Application, error) {
	app, ok := m.apps[id]
	if !ok {
		return nil, service.ErrAppInactiveOrNotFound
	}
	return app, nil
}

func (m *mockAppService) ListApplications(ctx context.Context) ([]*entity.Application, error) {
	res := make([]*entity.Application, 0, len(m.apps))
	for _, app := range m.apps {
		res = append(res, app)
	}
	return res, nil
}

func (m *mockAppService) UpdateApplication(ctx context.Context, id uuid.UUID, name string, appType entity.ApplicationType, description string, isActive bool) (*entity.Application, error) {
	app, ok := m.apps[id]
	if !ok {
		return nil, service.ErrAppInactiveOrNotFound
	}
	app.Name = name
	app.Type = appType
	app.Description = description
	app.IsActive = isActive
	return app, nil
}

func (m *mockAppService) DeleteApplication(ctx context.Context, id uuid.UUID) error {
	if _, ok := m.apps[id]; !ok {
		return service.ErrAppInactiveOrNotFound
	}
	delete(m.apps, id)
	return nil
}

func (m *mockAppService) ValidateAppID(ctx context.Context, id uuid.UUID) error {
	if m.validateErr != nil {
		return m.validateErr
	}
	app, ok := m.apps[id]
	if !ok || !app.IsActive {
		return service.ErrAppInactiveOrNotFound
	}
	return nil
}

func TestApplicationHandlerAndValidation(t *testing.T) {
	appSvc := newMockAppService()
	createdApp, _ := appSvc.CreateApplication(t.Context(), "Web Portal", entity.AppTypeWeb, "Main portal")

	eventSvc := &mockEventService{}

	app := fiber.New()
	h := handler.NewHandler(eventSvc, handler.WithApplicationService(appSvc))
	h.RegisterRoutes(app)

	t.Run("Ingest event with valid AppID", func(t *testing.T) {
		payload := map[string]any{
			"app_id": createdApp.ID.String(),
			"action": "page_view",
		}
		body, _ := json.Marshal(payload)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/event", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.StatusCode != http.StatusAccepted {
			t.Fatalf("expected 202 Accepted, got %d", resp.StatusCode)
		}
	})

	t.Run("Ingest event with non-existent AppID returns 400", func(t *testing.T) {
		payload := map[string]any{
			"app_id": uuid.New().String(),
			"action": "page_view",
		}
		body, _ := json.Marshal(payload)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/event", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400 Bad Request, got %d", resp.StatusCode)
		}
	})

	t.Run("Ingest batch events with invalid AppID returns 400", func(t *testing.T) {
		payload := []map[string]any{
			{"app_id": createdApp.ID.String(), "action": "click"},
			{"app_id": uuid.New().String(), "action": "click"},
		}
		body, _ := json.Marshal(payload)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/events", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected 400 Bad Request, got %d", resp.StatusCode)
		}
	})

	t.Run("Application CRUD with User Auth", func(t *testing.T) {
		userRepo := newMockUserRepo()
		authSvc := service.NewUserService(userRepo, "test-secret", time.Hour)
		adminUser, err := authSvc.Register(t.Context(), "admin@test.com", "admin-pass", "Admin", entity.RoleAdmin)
		if err != nil {
			t.Fatalf("failed to create admin: %v", err)
		}
		token, _, err := authSvc.Login(t.Context(), "admin@test.com", "admin-pass")
		if err != nil {
			t.Fatalf("failed to login: %v", err)
		}

		appWithAuth := fiber.New()
		hWithAuth := handler.NewHandler(eventSvc, handler.WithApplicationService(appSvc), handler.WithUserService(authSvc))
		hWithAuth.RegisterRoutes(appWithAuth)

		// Create App via API
		createReqBody, _ := json.Marshal(map[string]any{
			"name":        "Mobile Android App",
			"type":        "android",
			"description": "Native app",
		})
		createReq := httptest.NewRequest(http.MethodPost, "/api/v1/apps", bytes.NewReader(createReqBody))
		createReq.Header.Set("Content-Type", "application/json")
		createReq.Header.Set("Authorization", "Bearer "+token)

		createResp, err := appWithAuth.Test(createReq)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if createResp.StatusCode != http.StatusCreated {
			t.Fatalf("expected 201 Created, got %d", createResp.StatusCode)
		}

		var newApp entity.Application
		if err := json.NewDecoder(createResp.Body).Decode(&newApp); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}
		if newApp.Name != "Mobile Android App" {
			t.Errorf("expected Mobile Android App, got %s", newApp.Name)
		}

		// List Apps
		listReq := httptest.NewRequest(http.MethodGet, "/api/v1/apps", nil)
		listReq.Header.Set("Authorization", "Bearer "+token)
		listResp, err := appWithAuth.Test(listReq)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if listResp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", listResp.StatusCode)
		}

		// Get App
		getReq := httptest.NewRequest(http.MethodGet, "/api/v1/apps/"+newApp.ID.String(), nil)
		getReq.Header.Set("Authorization", "Bearer "+token)
		getResp, err := appWithAuth.Test(getReq)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if getResp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", getResp.StatusCode)
		}

		// Delete App
		delReq := httptest.NewRequest(http.MethodDelete, "/api/v1/apps/"+newApp.ID.String(), nil)
		delReq.Header.Set("Authorization", "Bearer "+token)
		delResp, err := appWithAuth.Test(delReq)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if delResp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", delResp.StatusCode)
		}
		_ = adminUser
	})
}
