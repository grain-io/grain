package handler

import (
	_ "analytics/docs"
	"analytics/internal/entity"
	"uuid"

	"github.com/gofiber/contrib/v3/swaggo"
	"github.com/gofiber/fiber/v3"
)

func RegisterRoutes(
	router fiber.Router, ingester *IngestHandler, dashboard *DashboardHandler, auth *AuthHandler,
	user *UserHandler, app *AppHandler,
) {
	ingestAPI := router.Group("ingest")
	ingestAPI.Post("", ingester.CollectSingleEvent)
	ingestAPI.Post("/batch", ingester.CollectEvents)

	managementAPI := router.Group("/api")
	managementAPI.Get("/v1/setup-status", dashboard.SetupStatus)
	managementAPI.Post("/v1/setup", dashboard.Setup)

	authGroup := managementAPI.Group("/v1/auth")
	authGroup.Post("/register", auth.Register)
	authGroup.Post("/login", auth.Login)
	authGroup.Get("/me", AuthMiddleware(auth.users), auth.Me)

	userGroup := managementAPI.Group("/v1/users", AuthMiddleware(auth.users))
	userGroup.Get("/", RequirePermission(auth.users, entity.PermUsersRead), user.ListUsers)
	userGroup.Post("/", RequirePermission(auth.users, entity.PermUsersWrite), auth.Register)
	userGroup.Get("/:id", RequirePermission(auth.users, entity.PermUsersRead), user.GetUser)
	userGroup.Put("/:id/role", RequirePermission(auth.users, entity.PermUsersWrite), user.UpdateUserRole)
	userGroup.Put("/:id/status", RequirePermission(auth.users, entity.PermUsersWrite), user.UpdateUserStatus)

	rolesGroup := router.Group("/api/v1/roles", AuthMiddleware(auth.users))
	rolesGroup.Get("/", RequirePermission(auth.users, entity.PermUsersRead), user.ListRoles)

	appsGroup := router.Group("/api/v1/apps", AuthMiddleware(auth.users))
	appsGroup.Post("/", RequirePermission(auth.users, entity.PermAppsManage), app.CreateApplication)
	appsGroup.Get("/", RequirePermission(auth.users, entity.PermEventsRead), app.ListApplications)
	appsGroup.Get("/:id", RequirePermission(auth.users, entity.PermEventsRead), app.GetApplication)
	appsGroup.Put("/:id", RequirePermission(auth.users, entity.PermAppsManage), app.UpdateApplication)
	appsGroup.Delete("/:id", RequirePermission(auth.users, entity.PermAppsManage), app.DeleteApplication)

	router.Get("/docs/*", swaggo.New())
}

type ErrorResponse struct {
	Error string `json:"error" example:"invalid request body"`
}

type BatchResponse struct {
	Status string `json:"status" example:"accepted"`
	Count  int    `json:"count" example:"2"`
}

type SingleResponse struct {
	Status string    `json:"status" example:"accepted"`
	ID     uuid.UUID `json:"id" example:"a59d9c24-5d51-4d1a-a035-7c15ea411fa2"`
}
