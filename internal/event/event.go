// Package event defines the normalised internal event contract.
// All external signals (UniFi Access, manual operator actions, system jobs)
// are converted to this representation before any business logic processes them.
package event

import (
	"fmt"
	"time"
)

// Type identifies what happened.
type Type string

const (
	TypeLPRDetected      Type = "lpr.detected"
	TypeGateUnlocked     Type = "gate.unlocked"
	TypeGateOpened       Type = "gate.opened"
	TypeGateClosed       Type = "gate.closed"
	TypeIntercomRing     Type = "intercom.ring"
	TypeIntercomAnswered Type = "intercom.answered"
	TypeManualOverride   Type = "manual.override"
	TypeBookingCheckedIn Type = "booking.checked_in"
	TypeBookingExpired   Type = "booking.expired"
	TypeSessionStarted   Type = "session.started"
	TypeSessionEnded     Type = "session.ended"
)

// SourceSystem constants identify the origin of an event.
const (
	SourceUnifiAccess = "unifi-access"
	SourceManual      = "manual"
	SourceSystem      = "system"
)

// Event is the canonical internal event representation.
// The ID field MUST be a stable idempotency key: identical real-world
// occurrences must produce the same ID so duplicate deliveries are discarded.
type Event struct {
	ID              string         // idempotency key
	Type            Type
	SourceSystem    string
	SourceTimestamp time.Time // when the event happened at its source
	ReceivedAt      time.Time // when this service received it
	Payload         map[string]any
}

// LPRPayload holds structured data for TypeLPRDetected events.
// GateID is our internal gate UUID (string form), resolved by the ingestor
// from the UniFi device/door ID before being placed in the event.
type LPRPayload struct {
	LicensePlate string  `json:"license_plate"`
	Direction    string  `json:"direction"`    // "entry" | "exit"
	GateID       string  `json:"gate_id"`      // internal gate UUID string
	DeviceID     string  `json:"device_id"`    // UniFi device ID (raw)
	UnifiDoorID  string  `json:"unifi_door_id"` // UniFi door ID (raw)
	CameraID     string  `json:"camera_id"`
	Confidence   float64 `json:"confidence"`
	ImageURL     string  `json:"image_url"`
}

// AsLPRPayload extracts the LPRPayload from an event whose type is TypeLPRDetected.
func AsLPRPayload(e Event) (LPRPayload, error) {
	var p LPRPayload
	m := e.Payload
	if v, ok := m["license_plate"].(string); ok {
		p.LicensePlate = v
	}
	if v, ok := m["direction"].(string); ok {
		p.Direction = v
	}
	if v, ok := m["gate_id"].(string); ok {
		p.GateID = v
	}
	if v, ok := m["device_id"].(string); ok {
		p.DeviceID = v
	}
	if v, ok := m["unifi_door_id"].(string); ok {
		p.UnifiDoorID = v
	}
	if v, ok := m["camera_id"].(string); ok {
		p.CameraID = v
	}
	if v, ok := m["confidence"].(float64); ok {
		p.Confidence = v
	}
	if v, ok := m["image_url"].(string); ok {
		p.ImageURL = v
	}
	if p.LicensePlate == "" {
		return p, fmt.Errorf("lpr payload missing license_plate")
	}
	return p, nil
}

// GatePayload holds structured data for gate lifecycle events.
type GatePayload struct {
	DeviceID      string `json:"device_id"`
	UnifiDoorID   string `json:"unifi_door_id"`
	TriggerSource string `json:"trigger_source"` // "lpr" | "credential" | "remote" | "manual"
	ActorID       string `json:"actor_id"`       // UniFi credential/user ID when available
}
