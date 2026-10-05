package handler

import (
	"analytics/internal/db"
	"analytics/internal/service"
	"log/slog"
	"strings"

	"github.com/gofiber/fiber/v3"
)

type DashboardHandler struct {
	migrationProvider *db.MigrationProvider
	users             *service.UserService
}

func NewDashboardHandler(migrationProvider *db.MigrationProvider, users *service.UserService) *DashboardHandler {
	return &DashboardHandler{
		migrationProvider: migrationProvider,
		users:             users,
	}
}

type DashboardResponse struct {
	NeedDBUpdate bool `json:"need_db_update"`
}

func (h *DashboardHandler) Dashboard(c fiber.Ctx) error {
	pending, err := h.migrationProvider.HasPending(c)
	if err != nil {
		return err
	}

	if err = c.JSON(&DashboardResponse{
		NeedDBUpdate: pending,
	}); err != nil {
		return err
	}

	return nil
}

func (h *DashboardHandler) Migrate(c fiber.Ctx) error {
	err := h.migrationProvider.Migrate(c)
	if err != nil {
		return err
	}

	c.Status(fiber.StatusNoContent)

	return nil
}

// SetupStatus godoc
// @Summary Проверка статуса первичной настройки
// @Description Возвращает информацию о необходимости создания первого администратора
// @Tags auth
// @Produce json
// @Success 200 {object} SetupStatusResponse "Статус первичной настройки"
// @Router /auth/setup-status [get]
func (h *DashboardHandler) SetupStatus(c fiber.Ctx) error {
	count, err := h.users.CountUsers(c.Context())
	if err != nil {
		slog.Error("failed to get setup status", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to check setup status",
		})
	}

	return c.Status(fiber.StatusOK).JSON(SetupStatusResponse{
		NeedsSetup: count == 0,
		UserCount:  count,
	})
}

// Setup godoc
// @Summary Создание первого администратора
// @Description Создает первого администратора системы при ее первичной настройке
// @Tags auth
// @Accept json
// @Produce json
// @Param request body SetupRequest true "Данные первого администратора"
// @Success 201 {object} AuthResponse "Администратор успешно создан и авторизован"
// @Failure 400 {object} ErrorResponse "Ошибка валидации или система уже настроена"
// @Router /auth/setup [post]
func (h *DashboardHandler) Setup(c fiber.Ctx) error {
	var req SetupRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	req.Email = strings.TrimSpace(req.Email)
	req.Password = strings.TrimSpace(req.Password)
	if req.Email == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "email and password are required",
		})
	}

	user, token, err := h.users.SetupInitialAdmin(c.Context(), req.Email, req.Password, req.FullName)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(AuthResponse{
		Token: token,
		User:  user,
	})
}
