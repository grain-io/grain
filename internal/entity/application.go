package entity

import (
	"time"

	"uuid"
)

// ApplicationType определяет тип приложения/платформы (например, web, ios, android, desktop, other).
type ApplicationType string

const (
	AppTypeWeb     ApplicationType = "web"
	AppTypeIOS     ApplicationType = "ios"
	AppTypeAndroid ApplicationType = "android"
	AppTypeDesktop ApplicationType = "desktop"
	AppTypeOther   ApplicationType = "other"
)

// Application представляет регистрируемое в аналитической системе приложение или веб-сайт.
type Application struct {
	ID          uuid.UUID       `json:"id"`
	Name        string          `json:"name"`
	Type        ApplicationType `json:"type"`
	Description string          `json:"description,omitzero"`
	IsActive    bool            `json:"is_active"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}
