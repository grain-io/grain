package entity

import (
	"slices"
	"time"

	"uuid"
)

// Permission представляет атомарное право доступа в системе.
type Permission string

const (
	PermUsersRead      Permission = "users:read"
	PermUsersWrite     Permission = "users:write"
	PermUsersDelete    Permission = "users:delete"
	PermEventsRead     Permission = "events:read"
	PermEventsWrite    Permission = "events:write"
	PermAppsManage     Permission = "apps:manage"
	PermCampaignsRead  Permission = "campaigns:read"
	PermCampaignsWrite Permission = "campaigns:write"
	PermReportsRead    Permission = "reports:read"
	PermWildcardAll    Permission = "*"
)

// RoleName определяет строковый идентификатор роли.
type RoleName string

const (
	RoleAdmin   RoleName = "admin"
	RoleManager RoleName = "manager"
	RoleAnalyst RoleName = "analyst"
	RoleViewer  RoleName = "viewer"
)

// Role представляет роль пользователя со списком назначенных прав доступа.
type Role struct {
	Name        RoleName     `json:"name"`
	Description string       `json:"description,omitzero"`
	Permissions []Permission `json:"permissions"`
}

// User представляет пользователя системы.
type User struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	Password  string    `json:"-"`
	FullName  string    `json:"full_name,omitzero"`
	Role      RoleName  `json:"role"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// DefaultRoles возвращает стандартный набор ролей и их прав.
func DefaultRoles() map[RoleName]Role {
	return map[RoleName]Role{
		RoleAdmin: {
			Name:        RoleAdmin,
			Description: "Полный доступ ко всем ресурсам системы",
			Permissions: []Permission{PermWildcardAll},
		},
		RoleManager: {
			Name:        RoleManager,
			Description: "Управление приложениями, кампаниями и просмотр аналитики",
			Permissions: []Permission{
				PermEventsRead,
				PermEventsWrite,
				PermAppsManage,
				PermCampaignsRead,
				PermCampaignsWrite,
				PermReportsRead,
				PermUsersRead,
			},
		},
		RoleAnalyst: {
			Name:        RoleAnalyst,
			Description: "Просмотр аналитических отчетов и данных кампаний",
			Permissions: []Permission{
				PermEventsRead,
				PermCampaignsRead,
				PermReportsRead,
			},
		},
		RoleViewer: {
			Name:        RoleViewer,
			Description: "Базовый просмотр отчетов",
			Permissions: []Permission{
				PermReportsRead,
			},
		},
	}
}

// HasPermission проверяет, разрешено ли действие для заданной роли.
func HasPermission(role Role, target Permission) bool {
	if slices.Contains(role.Permissions, PermWildcardAll) {
		return true
	}
	return slices.Contains(role.Permissions, target)
}
