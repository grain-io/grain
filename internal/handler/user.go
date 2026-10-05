package handler

import (
	"analytics/internal/service"
	"log/slog"
	"uuid"

	"github.com/gofiber/fiber/v3"
)

type UserHandler struct {
	users *service.UserService
}

func NewUserHandler(users *service.UserService) *UserHandler {
	return &UserHandler{
		users: users,
	}
}

// ListUsers godoc
// @Summary Список пользователей
// @Description Возвращает всех зарегистрированных пользователей системы
// @Tags users
// @Produce json
// @Success 200 {array} entity.User "Список пользователей"
// @Failure 403 {object} ErrorResponse "Недостаточно прав"
// @Router /users [get]
func (h *UserHandler) ListUsers(c fiber.Ctx) error {
	users, err := h.users.ListUsers(c.Context())
	if err != nil {
		slog.Error("failed to list users", "error", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to list users",
		})
	}

	return c.Status(fiber.StatusOK).JSON(users)
}

// GetUser godoc
// @Summary Получить пользователя по ID
// @Tags users
// @Produce json
// @Param id path string true "ID пользователя"
// @Success 200 {object} entity.User "Данные пользователя"
// @Failure 404 {object} ErrorResponse "Пользователь не найден"
// @Router /users/{id} [get]
func (h *UserHandler) GetUser(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid user id format",
		})
	}

	user, err := h.users.GetUser(c.Context(), id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "user not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(user)
}

// UpdateUserRole godoc
// @Summary Изменение роли пользователя
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "ID пользователя"
// @Param request body UpdateRoleRequest true "Новая роль"
// @Success 200 {object} map[string]string "Роль успешно изменена"
// @Failure 400 {object} ErrorResponse "Неверный запрос"
// @Failure 403 {object} ErrorResponse "Недостаточно прав"
// @Router /users/{id}/role [put]
func (h *UserHandler) UpdateUserRole(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid user id format",
		})
	}

	var req UpdateRoleRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if err := h.users.UpdateUserRole(c.Context(), id, req.Role); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": "updated",
	})
}

// UpdateUserStatus godoc
// @Summary Активация/деактивация пользователя
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "ID пользователя"
// @Param request body UpdateStatusRequest true "Статус активности"
// @Success 200 {object} map[string]string "Статус успешно обновлен"
// @Router /users/{id}/status [put]
func (h *UserHandler) UpdateUserStatus(c fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid user id format",
		})
	}

	var req UpdateStatusRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if err := h.users.UpdateUserStatus(c.Context(), id, req.IsActive); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": "updated",
	})
}

// ListRoles godoc
// @Summary Список всех доступных ролей и прав
// @Tags rbac
// @Produce json
// @Success 200 {array} entity.Role "Список ролей"
// @Router /roles [get]
func (h *UserHandler) ListRoles(c fiber.Ctx) error {
	roles, err := h.users.ListRoles(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "failed to list roles",
		})
	}

	return c.Status(fiber.StatusOK).JSON(roles)
}
