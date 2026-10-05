package handler

import (
	"analytics/internal/entity"
	"context"
	"errors"
	"strings"
	"uuid"

	"github.com/gofiber/fiber/v3"
)

type ApplicationService interface {
	CreateApplication(ctx context.Context, name string, appType entity.ApplicationType, description string) (*entity.Application, error)
	GetApplication(ctx context.Context, id uuid.UUID) (*entity.Application, error)
	ListApplications(ctx context.Context) ([]*entity.Application, error)
	UpdateApplication(ctx context.Context, id uuid.UUID, name string, appType entity.ApplicationType, description string, isActive bool) (*entity.Application, error)
	DeleteApplication(ctx context.Context, id uuid.UUID) error
	ValidateAppID(ctx context.Context, id uuid.UUID) error
}

type CreateAppRequest struct {
	Name        string                 `json:"name"`
	Type        entity.ApplicationType `json:"type,omitzero"`
	Description string                 `json:"description,omitzero"`
}

type UpdateAppRequest struct {
	Name        string                 `json:"name"`
	Type        entity.ApplicationType `json:"type,omitzero"`
	Description string                 `json:"description,omitzero"`
	IsActive    bool                   `json:"is_active"`
}

type AppHandler struct {
	apps ApplicationService
}

func NewAppHandler(apps ApplicationService) *AppHandler {
	return &AppHandler{
		apps: apps,
	}
}

// CreateApplication godoc
// @Summary Создать новое приложение
// @Description Регистрирует новое приложение для трекинга событий
// @Tags applications
// @Accept json
// @Produce json
// @Param request body CreateAppRequest true "Параметры приложения"
// @Success 201 {object} entity.Application "Приложение создано"
// @Failure 400 {object} ErrorResponse "Неверный формат запроса"
// @Failure 403 {object} ErrorResponse "Недостаточно прав"
// @Router /apps [post]
func (h *AppHandler) CreateApplication(c fiber.Ctx) error {
	var req CreateAppRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "name is required",
		})
	}

	app, err := h.apps.CreateApplication(c.Context(), req.Name, req.Type, req.Description)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(app)
}

// ListApplications godoc
// @Summary Список приложений
// @Description Возвращает список всех зарегистрированных приложений
// @Tags applications
// @Produce json
// @Success 200 {array} entity.Application "Список приложений"
// @Failure 403 {object} ErrorResponse "Недостаточно прав"
// @Router /apps [get]
func (h *AppHandler) ListApplications(c fiber.Ctx) error {
	apps, err := h.apps.ListApplications(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to list applications",
		})
	}

	return c.Status(fiber.StatusOK).JSON(apps)
}

// GetApplication godoc
// @Summary Получить приложение по ID
// @Tags applications
// @Produce json
// @Param id path string true "ID приложения"
// @Success 200 {object} entity.Application "Данные приложения"
// @Failure 404 {object} ErrorResponse "Приложение не найдено"
// @Router /apps/{id} [get]
func (h *AppHandler) GetApplication(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid application id format",
		})
	}

	app, err := h.apps.GetApplication(c.Context(), id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "application not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(app)
}

// UpdateApplication godoc
// @Summary Обновить информацию о приложении
// @Tags applications
// @Accept json
// @Produce json
// @Param id path string true "ID приложения"
// @Param request body UpdateAppRequest true "Обновленные данные"
// @Success 200 {object} entity.Application "Обновленное приложение"
// @Failure 400 {object} ErrorResponse "Неверный запрос"
// @Failure 404 {object} ErrorResponse "Приложение не найдено"
// @Router /apps/{id} [put]
func (h *AppHandler) UpdateApplication(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid application id format",
		})
	}

	var req UpdateAppRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	app, err := h.apps.UpdateApplication(c.Context(), id, req.Name, req.Type, req.Description, req.IsActive)
	if err != nil {
		if errors.Is(err, errors.New("application not found")) || strings.Contains(err.Error(), "not found") {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "application not found",
			})
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(app)
}

// DeleteApplication godoc
// @Summary Удалить приложение
// @Tags applications
// @Param id path string true "ID приложения"
// @Success 200 {object} map[string]string "Приложение удалено"
// @Failure 404 {object} ErrorResponse "Приложение не найдено"
// @Router /apps/{id} [delete]
func (h *AppHandler) DeleteApplication(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid application id format",
		})
	}

	if err := h.apps.DeleteApplication(c.Context(), id); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "application not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": "deleted",
	})
}
