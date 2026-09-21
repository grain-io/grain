package entity

import (
	"encoding/json"
	"time"
	"uuid"
)

type Event struct {
	ID             uuid.UUID
	CreatedAt      time.Time
	AppID          uuid.UUID
	ClientID       uuid.UUID
	UserID         string
	SessionID      string
	Action         string
	EntityID       string
	UtmSource      string
	UtmMedium      string
	UtmCampaign    string
	UtmTerm        string
	UtmContent     string
	Referrer       string
	Platform       string
	UserAgent      string
	OS             string
	OSVersion      string
	IP             string
	IPv6           string
	Country        string
	City           string
	DeviceModel    string
	DeviceType     string
	GoogleAID      string
	HuaweiOAID     string
	IOSIFA         string
	IOSIFV         string
	WindowsAID     string
	MobileOperator string

	Data json.RawMessage
}
