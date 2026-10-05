package handler_test

import (
	"analytics/internal/entity"
	"analytics/internal/handler"
	"analytics/internal/service"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

type mockEventService struct {
	batchFn func(ctx context.Context, events []*entity.Event) error
}

func (m *mockEventService) Batch(ctx context.Context, events []*entity.Event) error {
	if m.batchFn != nil {
		return m.batchFn(ctx, events)
	}
	return nil
}

func TestCollectSingleEvent(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		var capturedEvents []*entity.Event
		mockSvc := &mockEventService{
			batchFn: func(ctx context.Context, events []*entity.Event) error {
				capturedEvents = events
				return nil
			},
		}

		app := fiber.New()
		h := handler.NewHandler(mockSvc)
		h.RegisterRoutes(app)

		payload := map[string]any{
			"app_id":      uuid.New().String(),
			"action":      "page_view",
			"user_id":     "user-123",
			"entity_type": "article",
			"entity_id":   "art-456",
		}
		body, _ := json.Marshal(payload)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/event", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "TestBrowser/1.0")

		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if resp.StatusCode != http.StatusAccepted {
			t.Fatalf("expected status %d, got %d", http.StatusAccepted, resp.StatusCode)
		}

		if len(capturedEvents) != 1 {
			t.Fatalf("expected 1 captured event, got %d", len(capturedEvents))
		}

		ev := capturedEvents[0]
		if ev.Action != "page_view" || ev.UserID != "user-123" {
			t.Errorf("unexpected event content: %+v", ev)
		}
		if ev.ID == uuid.Nil {
			t.Error("expected non-nil UUID for event ID")
		}
		if ev.UserAgent != "TestBrowser/1.0" {
			t.Errorf("expected User-Agent TestBrowser/1.0, got %s", ev.UserAgent)
		}
		if ev.CreatedAt.IsZero() {
			t.Error("expected non-zero CreatedAt timestamp")
		}
	})

	t.Run("invalid json", func(t *testing.T) {
		mockSvc := &mockEventService{}
		app := fiber.New()
		h := handler.NewHandler(mockSvc)
		h.RegisterRoutes(app)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/event", bytes.NewReader([]byte("{invalid-json")))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
		}
	})

	t.Run("missing app_id error", func(t *testing.T) {
		mockSvc := &mockEventService{}
		app := fiber.New()
		h := handler.NewHandler(mockSvc)
		h.RegisterRoutes(app)

		payload := map[string]any{
			"action":  "page_view",
			"user_id": "user-123",
		}
		body, _ := json.Marshal(payload)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/event", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
		}
	})

	t.Run("service failure", func(t *testing.T) {
		mockSvc := &mockEventService{
			batchFn: func(ctx context.Context, events []*entity.Event) error {
				return errors.New("database error")
			},
		}

		app := fiber.New()
		h := handler.NewHandler(mockSvc)
		h.RegisterRoutes(app)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/event", bytes.NewReader([]byte(`{"app_id":"`+uuid.New().String()+`","action":"click"}`)))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if resp.StatusCode != http.StatusInternalServerError {
			t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, resp.StatusCode)
		}
	})
}

func TestCollectEventsBatch(t *testing.T) {
	t.Run("success batch", func(t *testing.T) {
		var capturedEvents []*entity.Event
		mockSvc := &mockEventService{
			batchFn: func(ctx context.Context, events []*entity.Event) error {
				capturedEvents = events
				return nil
			},
		}

		app := fiber.New()
		h := handler.NewHandler(mockSvc)
		h.RegisterRoutes(app)

		payload := []map[string]any{
			{"app_id": uuid.New().String(), "action": "click", "user_id": "u1"},
			{"app_id": uuid.New().String(), "action": "scroll", "user_id": "u1"},
		}
		body, _ := json.Marshal(payload)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/events", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if resp.StatusCode != http.StatusAccepted {
			t.Fatalf("expected status %d, got %d", http.StatusAccepted, resp.StatusCode)
		}

		if len(capturedEvents) != 2 {
			t.Fatalf("expected 2 captured events, got %d", len(capturedEvents))
		}
	})

	t.Run("empty batch error", func(t *testing.T) {
		mockSvc := &mockEventService{}
		app := fiber.New()
		h := handler.NewHandler(mockSvc)
		h.RegisterRoutes(app)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/events", bytes.NewReader([]byte("[]")))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("expected status %d, got %d", http.StatusBadRequest, resp.StatusCode)
		}
	})

	t.Run("ip and geo enrichment", func(t *testing.T) {
		var capturedEvents []*entity.Event
		mockSvc := &mockEventService{
			batchFn: func(ctx context.Context, events []*entity.Event) error {
				capturedEvents = events
				return nil
			},
		}

		app := fiber.New()
		h := handler.NewHandler(mockSvc)
		h.RegisterRoutes(app)

		payload := map[string]any{
			"app_id":  uuid.New().String(),
			"action":  "page_view",
			"user_id": "user-geo",
		}
		body, _ := json.Marshal(payload)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/event", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("CF-IPCountry", "US")
		req.Header.Set("X-City", "New York")
		req.Header.Set("X-Mobile-Operator", "Verizon")

		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.StatusCode != http.StatusAccepted {
			t.Fatalf("expected status %d, got %d", http.StatusAccepted, resp.StatusCode)
		}

		if len(capturedEvents) != 1 {
			t.Fatalf("expected 1 captured event, got %d", len(capturedEvents))
		}

		ev := capturedEvents[0]
		if ev.Country != "US" {
			t.Errorf("expected Country US, got %s", ev.Country)
		}
		if ev.City != "New York" {
			t.Errorf("expected City New York, got %s", ev.City)
		}
		if ev.MobileOperator != "Verizon" {
			t.Errorf("expected MobileOperator Verizon, got %s", ev.MobileOperator)
		}
	})

	t.Run("ipv6 determination", func(t *testing.T) {
		var capturedEvents []*entity.Event
		mockSvc := &mockEventService{
			batchFn: func(ctx context.Context, events []*entity.Event) error {
				capturedEvents = events
				return nil
			},
		}

		app := fiber.New()
		h := handler.NewHandler(mockSvc)
		h.RegisterRoutes(app)

		payload := map[string]any{
			"app_id": uuid.New().String(),
			"action": "page_view",
			"ip":     "2001:0db8:85a3:0000:0000:8a2e:0370:7334",
		}
		body, _ := json.Marshal(payload)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/event", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.StatusCode != http.StatusAccepted {
			t.Fatalf("expected status %d, got %d", http.StatusAccepted, resp.StatusCode)
		}

		if len(capturedEvents) != 1 {
			t.Fatalf("expected 1 captured event, got %d", len(capturedEvents))
		}

		ev := capturedEvents[0]
		if ev.IPv6 == "" {
			t.Errorf("expected IPv6 to be populated, got empty")
		}
	})

	t.Run("geoip resolver integration", func(t *testing.T) {
		var capturedEvents []*entity.Event
		mockSvc := &mockEventService{
			batchFn: func(ctx context.Context, events []*entity.Event) error {
				capturedEvents = events
				return nil
			},
		}

		geoResolver := service.NewMemoryResolver()
		geoResolver.Set("93.184.216.34", service.Location{
			Country:        "US",
			City:           "Norwell",
			MobileOperator: "EDGECAST",
		})

		app := fiber.New()
		h := handler.NewHandler(mockSvc, handler.WithGeoIPResolver(geoResolver))
		h.RegisterRoutes(app)

		payload := map[string]any{
			"app_id": uuid.New().String(),
			"action": "page_view",
			"ip":     "93.184.216.34",
		}
		body, _ := json.Marshal(payload)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/event", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")

		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.StatusCode != http.StatusAccepted {
			t.Fatalf("expected status %d, got %d", http.StatusAccepted, resp.StatusCode)
		}

		if len(capturedEvents) != 1 {
			t.Fatalf("expected 1 captured event, got %d", len(capturedEvents))
		}

		ev := capturedEvents[0]
		if ev.Country != "US" {
			t.Errorf("expected Country US, got %s", ev.Country)
		}
		if ev.City != "Norwell" {
			t.Errorf("expected City Norwell, got %s", ev.City)
		}
		if ev.MobileOperator != "EDGECAST" {
			t.Errorf("expected MobileOperator EDGECAST, got %s", ev.MobileOperator)
		}
	})

	t.Run("swagger routes", func(t *testing.T) {
		app := fiber.New()
		h := handler.NewHandler(&mockEventService{})
		h.RegisterRoutes(app)

		req := httptest.NewRequest(http.MethodGet, "/docs/index.html", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected status 200 for swagger ui, got %d", resp.StatusCode)
		}

		reqDoc := httptest.NewRequest(http.MethodGet, "/docs/doc.json", nil)
		respDoc, err := app.Test(reqDoc)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if respDoc.StatusCode != http.StatusOK {
			t.Fatalf("expected status 200 for doc.json, got %d", respDoc.StatusCode)
		}
	})
}
