package service

import (
	"analytics/internal/entity"
	"analytics/internal/geoip"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"time"
	"uuid"

	"github.com/mileusna/useragent"
)

type EventDTO struct {
	CreatedAt      time.Time       `json:"created_at,omitempty"`
	UserID         string          `json:"user_id"`
	SessionID      string          `json:"session_id"`
	FlowID         string          `json:"flow_id"`
	Action         string          `json:"action"`
	EntityType     string          `json:"entity_type"`
	EntityID       string          `json:"entity_id"`
	AppVersion     string          `json:"app_version"`
	AppBuildNumber string          `json:"app_build_number"`
	UtmSource      string          `json:"utm_source"`
	UtmMedium      string          `json:"utm_medium"`
	UtmCampaign    string          `json:"utm_campaign"`
	UtmTerm        string          `json:"utm_term"`
	UtmContent     string          `json:"utm_content"`
	Referrer       string          `json:"referrer"`
	OS             string          `json:"os,omitempty"`
	OSVersion      string          `json:"os_version,omitempty"`
	Platform       string          `json:"platform"`
	DeviceModel    string          `json:"device_model"`
	DeviceType     string          `json:"device_type"`
	GoogleAID      string          `json:"google_aid"`
	HuaweiOAID     string          `json:"huawei_oaid"`
	AppleIDFA      string          `json:"apple_idfa"`
	AppleIDFV      string          `json:"apple_idfv"`
	WindowsAID     string          `json:"windows_aid"`
	FallbackID     string          `json:"fallback_id"`
	MobileOperator string          `json:"mobile_operator"`
	Data           json.RawMessage `json:"data,omitzero" swaggertype:"object"`
}

type IngesterService struct {
	batcher Batcher
	geoip   geoip.Resolver
	apps    *ApplicationService
}

func NewIngesterService(batcher Batcher, geoip geoip.Resolver, apps *ApplicationService) *IngesterService {
	return &IngesterService{
		batcher: batcher,
		geoip:   geoip,
		apps:    apps,
	}
}

func (s *IngesterService) CollectEvents(ctx context.Context, userAgent string, ip net.IP, appID uuid.UUID, dtos []*EventDTO) error {
	if err := s.apps.ValidateAppID(ctx, appID); err != nil {
		return err
	}

	// UA, IP и гео общие для всего запроса, поэтому считаются один раз на батч.
	// Значения из UA — лишь запасной вариант: мобильные SDK присылают их явно.
	ua := useragent.Parse(userAgent)
	deviceType := uaDeviceType(ua)
	ipv4, ipv6 := splitIP(ip)
	loc := s.geoip.Lookup(ip)

	now := time.Now().UTC()
	for _, dto := range dtos {
		createdAt := dto.CreatedAt
		if createdAt.IsZero() {
			createdAt = now
		}
		e := &entity.Event{
			ID:             uuid.New(),
			CreatedAt:      createdAt,
			AppID:          appID,
			UserID:         dto.UserID,
			SessionID:      dto.SessionID,
			FlowID:         dto.FlowID,
			Action:         dto.Action,
			EntityType:     dto.EntityType,
			EntityID:       dto.EntityID,
			AppVersion:     dto.AppVersion,
			AppBuildNumber: dto.AppBuildNumber,
			UtmSource:      dto.UtmSource,
			UtmMedium:      dto.UtmMedium,
			UtmCampaign:    dto.UtmCampaign,
			UtmTerm:        dto.UtmTerm,
			UtmContent:     dto.UtmContent,
			Referrer:       dto.Referrer,
			Platform:       dto.Platform,
			UserAgent:      userAgent,
			OS:             orDefault(dto.OS, ua.OS),
			OSVersion:      orDefault(dto.OSVersion, ua.OSVersion),
			IP:             ipv4,
			IPv6:           ipv6,
			Country:        loc.Country,
			City:           loc.City,
			DeviceModel:    orDefault(dto.DeviceModel, ua.Device),
			DeviceType:     orDefault(dto.DeviceType, deviceType),
			GoogleAID:      dto.GoogleAID,
			HuaweiOAID:     dto.HuaweiOAID,
			AppleIDFA:      dto.AppleIDFA,
			AppleIDFV:      dto.AppleIDFV,
			WindowsAID:     dto.WindowsAID,
			FallbackID:     dto.FallbackID,
			MobileOperator: orDefault(dto.MobileOperator, loc.ISP),
			Data:           dto.Data,
		}
		if err := s.batcher.Add(e); err != nil {
			return fmt.Errorf("add event to batch: %w", err)
		}
	}

	return nil
}

func (s *IngesterService) CollectEvent(ctx context.Context, userAgent string, ip net.IP, appID uuid.UUID, dto *EventDTO) error {
	return s.CollectEvents(ctx, userAgent, ip, appID, []*EventDTO{dto})
}

func uaDeviceType(ua useragent.UserAgent) string {
	switch {
	case ua.Bot:
		return "bot"
	case ua.Tablet:
		return "tablet"
	case ua.Mobile:
		return "mobile"
	case ua.Desktop:
		return "desktop"
	default:
		return ""
	}
}

// splitIP раскладывает адрес по колонкам: IPv4 пишется только в IP,
// IPv6 — и в IP, и в IPv6 (как раньше в handler.enrichEvent).
func splitIP(ip net.IP) (ipv4, ipv6 string) {
	if ip == nil {
		return "", ""
	}
	if v4 := ip.To4(); v4 != nil {
		return v4.String(), ""
	}
	s := ip.String()
	return s, s
}

func orDefault[T comparable](v, def T) T {
	var zero T
	if v == zero {
		return def
	}
	return v
}
