package handler

import (
	"analytics/internal/service"
	"log/slog"
	"net"
	"uuid"

	"github.com/gofiber/fiber/v3"
)

type CollectEventsReq struct {
	AppID  uuid.UUID           `json:"app_id"`
	Events []*service.EventDTO `json:"events"`
}

type CollectEventReq struct {
	AppID uuid.UUID `json:"app_id"`
	*service.EventDTO
}

type IngestHandler struct {
	ingester *service.IngesterService
}

func NewIngestHandler(ingester *service.IngesterService) *IngestHandler {
	return &IngestHandler{
		ingester: ingester,
	}
}

// CollectEvents godoc
// @Summary Пакетный сбор событий
// @Description Принимает массив аналитических событий, обогащает их метаданными (IP, Geo, User-Agent) и сохраняет в хранилище.
// @Tags events
// @Accept json
// @Produce json
// @Param events body []entity.Event true "Список событий"
// @Success 202 {object} BatchResponse "События успешно приняты в обработку"
// @Failure 400 {object} ErrorResponse "Неверный формат запроса или пустой список"
// @Failure 500 {object} ErrorResponse "Внутренняя ошибка сервера при сохранении событий"
// @Router /events [post]
func (h *IngestHandler) CollectEvents(c fiber.Ctx) error {
	ip := net.ParseIP(c.IP())
	userAgent := c.UserAgent()

	req := new(CollectEventsReq)
	if err := c.Bind().Body(req); err != nil {
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	}

	if err := h.ingester.CollectEvents(c, userAgent, ip, req.AppID, req.Events); err != nil {
		slog.Error("failed to collect events", "error", err)
		return c.SendStatus(fiber.StatusInternalServerError)
	}

	return nil
}

// CollectSingleEvent godoc
// @Summary Сбор одиночного события
// @Description Принимает одно аналитическое событие, обогащает его метаданными (IP, Geo, User-Agent) и сохраняет в хранилище.
// @Tags events
// @Accept json
// @Produce json
// @Param event body entity.Event true "Данные события"
// @Success 202 {object} SingleResponse "Событие успешно принято в обработку"
// @Failure 400 {object} ErrorResponse "Неверный формат запроса"
// @Failure 500 {object} ErrorResponse "Внутренняя ошибка сервера при сохранении события"
// @Router /event [post]
func (h *IngestHandler) CollectSingleEvent(c fiber.Ctx) error {
	ip := net.ParseIP(c.IP())
	userAgent := c.UserAgent()

	req := new(CollectEventReq)
	if err := c.Bind().Body(req); err != nil {
		return c.SendStatus(fiber.StatusUnprocessableEntity)
	}

	if err := h.ingester.CollectEvent(c, userAgent, ip, req.AppID, req.EventDTO); err != nil {
		slog.Error("failed to collect events", "error", err)
		return c.SendStatus(fiber.StatusInternalServerError)
	}

	return nil
}
