package service_test

import (
	"analytics/internal/entity"
	"analytics/internal/service"
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

type mockAppRepo struct {
	apps      map[uuid.UUID]*entity.Application
	createErr error
	getErr    error
}

func newMockAppRepo() *mockAppRepo {
	return &mockAppRepo{
		apps: make(map[uuid.UUID]*entity.Application),
	}
}

func (m *mockAppRepo) CreateApplication(ctx context.Context, app *entity.Application) error {
	if m.createErr != nil {
		return m.createErr
	}
	m.apps[app.ID] = app
	return nil
}

func (m *mockAppRepo) GetApplicationByID(ctx context.Context, id uuid.UUID) (*entity.Application, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	app, ok := m.apps[id]
	if !ok {
		return nil, errors.New("not found")
	}
	return app, nil
}

func (m *mockAppRepo) ListApplications(ctx context.Context) ([]*entity.Application, error) {
	result := make([]*entity.Application, 0, len(m.apps))
	for _, app := range m.apps {
		result = append(result, app)
	}
	return result, nil
}

func (m *mockAppRepo) UpdateApplication(ctx context.Context, app *entity.Application) error {
	if _, ok := m.apps[app.ID]; !ok {
		return errors.New("not found")
	}
	m.apps[app.ID] = app
	return nil
}

func (m *mockAppRepo) DeleteApplication(ctx context.Context, id uuid.UUID) error {
	if _, ok := m.apps[id]; !ok {
		return errors.New("not found")
	}
	delete(m.apps, id)
	return nil
}

func (m *mockAppRepo) ExistsActive(ctx context.Context, id uuid.UUID) (bool, error) {
	app, ok := m.apps[id]
	if !ok {
		return false, nil
	}
	return app.IsActive, nil
}

func TestApplicationService(t *testing.T) {
	ctx := t.Context()
	repo := newMockAppRepo()
	svc := service.NewApplicationService(repo)

	t.Run("Create Application Success", func(t *testing.T) {
		app, err := svc.CreateApplication(ctx, "Test App", entity.AppTypeWeb, "Test Description")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if app.ID == uuid.Nil {
			t.Fatalf("expected valid app id")
		}
		if app.Name != "Test App" || app.Type != entity.AppTypeWeb {
			t.Fatalf("unexpected app data: %+v", app)
		}
		if !app.IsActive {
			t.Fatalf("expected app to be active")
		}
	})

	t.Run("Create Application Empty Name Error", func(t *testing.T) {
		_, err := svc.CreateApplication(ctx, "   ", entity.AppTypeWeb, "")
		if !errors.Is(err, service.ErrInvalidAppName) {
			t.Fatalf("expected ErrInvalidAppName, got: %v", err)
		}
	})

	t.Run("Create Application Invalid Type Error", func(t *testing.T) {
		_, err := svc.CreateApplication(ctx, "App", entity.ApplicationType("invalid_type"), "")
		if !errors.Is(err, service.ErrInvalidAppType) {
			t.Fatalf("expected ErrInvalidAppType, got: %v", err)
		}
	})

	t.Run("Validate App ID", func(t *testing.T) {
		app, err := svc.CreateApplication(ctx, "Active App", entity.AppTypeIOS, "")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		// Valid active app
		if err := svc.ValidateAppID(ctx, app.ID); err != nil {
			t.Fatalf("expected valid app id, got: %v", err)
		}

		// Nil UUID
		if err := svc.ValidateAppID(ctx, uuid.Nil); err == nil {
			t.Fatalf("expected error for nil uuid")
		}

		// Non-existent App
		if err := svc.ValidateAppID(ctx, uuid.New()); !errors.Is(err, service.ErrAppInactiveOrNotFound) {
			t.Fatalf("expected ErrAppInactiveOrNotFound, got: %v", err)
		}

		// Deactivated app
		_, err = svc.UpdateApplication(ctx, app.ID, app.Name, app.Type, app.Description, false)
		if err != nil {
			t.Fatalf("unexpected update error: %v", err)
		}
		if err := svc.ValidateAppID(ctx, app.ID); !errors.Is(err, service.ErrAppInactiveOrNotFound) {
			t.Fatalf("expected ErrAppInactiveOrNotFound for inactive app, got: %v", err)
		}
	})
}
