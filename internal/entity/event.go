package entity

import (
	"encoding/json"
	"time"

	"uuid"
)

type Event struct {
	ID             uuid.UUID       `json:"id" ch:"id"`
	CreatedAt      time.Time       `json:"created_at" ch:"created_at"`
	AppID          uuid.UUID       `json:"app_id" ch:"app_id"`
	UserID         string          `json:"user_id" ch:"user_id"`
	SessionID      string          `json:"session_id" ch:"session_id"`
	FlowID         string          `json:"flow_id" ch:"flow_id"`
	Action         string          `json:"action" ch:"action"`
	EntityType     string          `json:"entity_type" ch:"entity_type"`
	EntityID       string          `json:"entity_id" ch:"entity_id"`
	AppVersion     string          `json:"app_version" ch:"app_version"`
	AppBuildNumber string          `json:"app_build_number" ch:"app_build_number"`
	UtmSource      string          `json:"utm_source" ch:"utm_source"`
	UtmMedium      string          `json:"utm_medium" ch:"utm_medium"`
	UtmCampaign    string          `json:"utm_campaign" ch:"utm_campaign"`
	UtmTerm        string          `json:"utm_term" ch:"utm_term"`
	UtmContent     string          `json:"utm_content" ch:"utm_content"`
	Referrer       string          `json:"referrer" ch:"referrer"`
	Platform       string          `json:"platform" ch:"platform"`
	UserAgent      string          `json:"user_agent" ch:"user_agent"`
	OS             string          `json:"os" ch:"os"`
	OSVersion      string          `json:"os_version" ch:"os_version"`
	IP             string          `json:"ip" ch:"ip"`
	IPv6           string          `json:"ipv6" ch:"ipv6"`
	Country        string          `json:"country" ch:"country"`
	City           string          `json:"city" ch:"city"`
	DeviceModel    string          `json:"device_model" ch:"device_model"`
	DeviceType     string          `json:"device_type" ch:"device_type"`
	GoogleAID      string          `json:"google_aid" ch:"google_aid"`
	HuaweiOAID     string          `json:"huawei_oaid" ch:"huawei_oaid"`
	AppleIDFA      string          `json:"apple_idfa" ch:"apple_idfa"`
	AppleIDFV      string          `json:"apple_idfv" ch:"apple_idfv"`
	WindowsAID     string          `json:"windows_aid" ch:"windows_aid"`
	FallbackID     string          `json:"fallback_id" ch:"fallback_id"`
	MobileOperator string          `json:"mobile_operator" ch:"mobile_operator"`
	Data           json.RawMessage `json:"data,omitzero" ch:"data" swaggertype:"object"`
}
