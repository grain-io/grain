package handler

import (
	"analytics/internal/entity"
	"analytics/internal/service"
	"context"
	"strings"
	"uuid"

	"github.com/gofiber/fiber/v3"
)

type UserService interface {
	Register(ctx context.Context, email, password, fullName string, role entity.RoleName) (*entity.User, error)
	Login(ctx context.Context, email, password string) (string, *entity.User, error)
	VerifyToken(ctx context.Context, token string) (*entity.User, error)
	HasPermission(ctx context.Context, roleName entity.RoleName, perm entity.Permission) (bool, error)
	GetUser(ctx context.Context, id uuid.UUID) (*entity.User, error)
	ListUsers(ctx context.Context) ([]*entity.User, error)
	CountUsers(ctx context.Context) (int64, error)
	SetupInitialAdmin(ctx context.Context, email, password, fullName string) (*entity.User, string, error)
	UpdateUserRole(ctx context.Context, id uuid.UUID, role entity.RoleName) error
	UpdateUserStatus(ctx context.Context, id uuid.UUID, isActive bool) error
	ListRoles(ctx context.Context) ([]entity.Role, error)
}

type SetupStatusResponse struct {
	NeedsSetup bool  `json:"needs_setup"`
	UserCount  int64 `json:"user_count"`
}

type SetupRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	FullName string `json:"full_name,omitzero"`
}

type RegisterRequest struct {
	Email    string          `json:"email"`
	Password string          `json:"password"`
	FullName string          `json:"full_name,omitzero"`
	Role     entity.RoleName `json:"role,omitzero"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResponse struct {
	Token string       `json:"token"`
	User  *entity.User `json:"user"`
}

type UpdateRoleRequest struct {
	Role entity.RoleName `json:"role"`
}

type UpdateStatusRequest struct {
	IsActive bool `json:"is_active"`
}

type AuthHandler struct {
	users *service.UserService
}

func NewAuthHandler(users *service.UserService) *AuthHandler {
	return &AuthHandler{
		users: users,
	}
}

// Register godoc
// @Summary Регистрация нового пользователя
// @Description Создает учетную запись пользователя с заданной ролью
// @Tags auth
// @Accept json
// @Produce json
// @Param request body RegisterRequest true "Данные регистрации"
// @Success 201 {object} entity.User "Пользователь успешно создан"
// @Failure 400 {object} ErrorResponse "Ошибка валидации входных данных"
// @Failure 409 {object} ErrorResponse "Пользователь с таким email уже существует"
// @Router /auth/register [post]
func (h *AuthHandler) Register(c fiber.Ctx) error {
	var req RegisterRequest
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

	user, err := h.users.Register(c.Context(), req.Email, req.Password, req.FullName, req.Role)
	if err != nil {
		if strings.Contains(err.Error(), "already exists") {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"error": "user with this email already exists",
			})
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(user)
}

// Login godoc
// @Summary Аутентификация пользователя
// @Description Проверяет учетные данные и возвращает токен доступа
// @Tags auth
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Учетные данные"
// @Success 200 {object} AuthResponse "Успешная аутентификация"
// @Failure 400 {object} ErrorResponse "Неверный формат запроса"
// @Failure 401 {object} ErrorResponse "Неверный логин или пароль"
// @Router /auth/login [post]
func (h *AuthHandler) Login(c fiber.Ctx) error {
	var req LoginRequest
	if err := c.Bind().Body(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	token, user, err := h.users.Login(c.Context(), req.Email, req.Password)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(AuthResponse{
		Token: token,
		User:  user,
	})
}

// Me godoc
// @Summary Получить информацию о текущем пользователе
// @Description Возвращает профиль аутентифицированного пользователя
// @Tags auth
// @Produce json
// @Success 200 {object} entity.User "Профиль пользователя"
// @Failure 401 {object} ErrorResponse "Не авторизован"
// @Router /auth/me [get]
func (h *AuthHandler) Me(c fiber.Ctx) error {
	user := CurrentUser(c)
	if user == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "unauthorized",
		})
	}
	return c.Status(fiber.StatusOK).JSON(user)
}
