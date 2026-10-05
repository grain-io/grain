package service

import (
	"analytics/internal/entity"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"uuid"
)

var (
	ErrInvalidAppName        = errors.New("application name cannot be empty")
	ErrInvalidAppType        = errors.New("invalid application type")
	ErrAppInactiveOrNotFound = errors.New("application not found or inactive")
)

type ApplicationRepository interface {
	CreateApplication(ctx context.Context, app *entity.Application) error
	GetApplicationByID(ctx context.Context, id uuid.UUID) (*entity.Application, error)
	ListApplications(ctx context.Context) ([]*entity.Application, error)
	UpdateApplication(ctx context.Context, app *entity.Application) error
	DeleteApplication(ctx context.Context, id uuid.UUID) error
	ExistsActive(ctx context.Context, id uuid.UUID) (bool, error)
}

type ApplicationService struct {
	repo ApplicationRepository
}

func NewApplicationService(repo ApplicationRepository) *ApplicationService {
	return &ApplicationService{
		repo: repo,
	}
}

func (s *ApplicationService) CreateApplication(ctx context.Context, name string, appType entity.ApplicationType, description string) (*entity.Application, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, ErrInvalidAppName
	}

	if appType == "" {
		appType = entity.AppTypeWeb
	}

	switch appType {
	case entity.AppTypeWeb, entity.AppTypeIOS, entity.AppTypeAndroid, entity.AppTypeDesktop, entity.AppTypeOther:
	default:
		return nil, fmt.Errorf("%w: %s", ErrInvalidAppType, appType)
	}

	now := time.Now().UTC()
	app := &entity.Application{
		ID:          uuid.New(),
		Name:        name,
		Type:        appType,
		Description: strings.TrimSpace(description),
		IsActive:    true,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.repo.CreateApplication(ctx, app); err != nil {
		return nil, err
	}

	return app, nil
}

func (s *ApplicationService) GetApplication(ctx context.Context, id uuid.UUID) (*entity.Application, error) {
	return s.repo.GetApplicationByID(ctx, id)
}

func (s *ApplicationService) ListApplications(ctx context.Context) ([]*entity.Application, error) {
	return s.repo.ListApplications(ctx)
}

func (s *ApplicationService) UpdateApplication(ctx context.Context, id uuid.UUID, name string, appType entity.ApplicationType, description string, isActive bool) (*entity.Application, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, ErrInvalidAppName
	}

	if appType == "" {
		appType = entity.AppTypeWeb
	}

	switch appType {
	case entity.AppTypeWeb, entity.AppTypeIOS, entity.AppTypeAndroid, entity.AppTypeDesktop, entity.AppTypeOther:
	default:
		return nil, fmt.Errorf("%w: %s", ErrInvalidAppType, appType)
	}

	app, err := s.repo.GetApplicationByID(ctx, id)
	if err != nil {
		return nil, err
	}

	app.Name = name
	app.Type = appType
	app.Description = strings.TrimSpace(description)
	app.IsActive = isActive
	app.UpdatedAt = time.Now().UTC()

	if err := s.repo.UpdateApplication(ctx, app); err != nil {
		return nil, err
	}

	return app, nil
}

func (s *ApplicationService) DeleteApplication(ctx context.Context, id uuid.UUID) error {
	return s.repo.DeleteApplication(ctx, id)
}

func (s *ApplicationService) ValidateAppID(ctx context.Context, id uuid.UUID) error {
	if id == uuid.Nil() {
		return errors.New("app_id is required")
	}

	exists, err := s.repo.ExistsActive(ctx, id)
	if err != nil {
		return fmt.Errorf("check app validity: %w", err)
	}
	if !exists {
		return ErrAppInactiveOrNotFound
	}

	return nil
}
