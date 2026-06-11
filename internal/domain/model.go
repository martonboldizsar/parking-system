package domain

import (
	"time"

	"github.com/google/uuid"
)

// ──────────────────────────────────────────
// Users
// ──────────────────────────────────────────

type UserRole string

const (
	RoleAdmin       UserRole = "admin"
	RoleSiteManager UserRole = "site_manager"
	RoleOperator    UserRole = "operator"
	RoleUser        UserRole = "user"
	RoleVisitor     UserRole = "visitor"
)

type User struct {
	ID           uuid.UUID
	Name         string
	Email        string
	Role         UserRole
	PasswordHash string `json:"-"`
	CreatedAt    time.Time
}

// ──────────────────────────────────────────
// Sites
// ──────────────────────────────────────────

type Site struct {
	ID          uuid.UUID
	Name        string
	Description string
	TotalSlots  int
	CreatedAt   time.Time
}

// SiteUnifiConfig stores controller-level UniFi connectivity for a site.
// APIToken is stored server-side and must never be returned to non-admin users.
type SiteUnifiConfig struct {
	SiteID                uuid.UUID
	UnifiURL              string
	UnifiAPIToken         string
	UnifiAPIBaseURL       string
	UnifiWSURL            string
	UnifiUnlockURLTemplate string
}

// SiteSlotBooking provides booking-level details for slot planning views.
type SiteSlotBooking struct {
	BookingID    uuid.UUID
	VehicleID    uuid.UUID
	LicensePlate string
	UserID       *uuid.UUID
	UserName     string
	SpotLabel    string
	StartAt      time.Time
	EndAt        time.Time
	Status       BookingStatus
	InvitationID *uuid.UUID
}

// SiteSlotSession provides active occupancy details per site.
type SiteSlotSession struct {
	SessionID    uuid.UUID
	VehicleID    uuid.UUID
	LicensePlate string
	EntryAt      time.Time
	BookingID    *uuid.UUID
	InvitationID *uuid.UUID
}

// SiteSlotMetrics represents derived slot state for a site in a time window.
type SiteSlotMetrics struct {
	SiteID         uuid.UUID
	WindowFrom     time.Time
	WindowUntil    time.Time
	TotalSlots     int
	OccupiedNow    int
	BookedInWindow int
	AvailableNow   int
	Bookings       []*SiteSlotBooking
	ActiveSessions []*SiteSlotSession
}

// ──────────────────────────────────────────
// Gates
// ──────────────────────────────────────────

type GateDirection string

const (
	DirectionEntry GateDirection = "entry"
	DirectionExit  GateDirection = "exit"
	DirectionBoth  GateDirection = "both"
)

type GateStatus string

const (
	GateStatusOnline  GateStatus = "online"
	GateStatusOffline GateStatus = "offline"
	GateStatusUnknown GateStatus = "unknown"
)

type Gate struct {
	ID            uuid.UUID
	SiteID        uuid.UUID
	Name          string
	UnifiDeviceID string // UniFi Access device reference
	UnifiDoorID   string // UniFi Access door/relay ID
	Direction     GateDirection
	Status        GateStatus
	CreatedAt     time.Time
}

// ──────────────────────────────────────────
// Vehicles
// ──────────────────────────────────────────

type Vehicle struct {
	ID           uuid.UUID
	LicensePlate string
	OwnerID      *uuid.UUID // nil for transient visitor vehicles
	CreatedAt    time.Time
}

// ──────────────────────────────────────────
// Invitations (visitor pre-authorisation)
// ──────────────────────────────────────────

type InvitationStatus string

const (
	InvitationPending  InvitationStatus = "pending"
	InvitationAccepted InvitationStatus = "accepted"
	InvitationExpired  InvitationStatus = "expired"
	InvitationRevoked  InvitationStatus = "revoked"
)

type Invitation struct {
	ID           uuid.UUID
	SiteID       uuid.UUID
	InviterID    uuid.UUID
	VisitorName  string
	VisitorEmail string
	LicensePlate string // pre-authorised plate
	ValidFrom    time.Time
	ValidUntil   time.Time
	Token        string // secure random token for the accept link
	Status       InvitationStatus
	CreatedAt    time.Time
}

// ──────────────────────────────────────────
// Bookings
// ──────────────────────────────────────────

type BookingStatus string

const (
	BookingConfirmed BookingStatus = "confirmed"
	BookingCancelled BookingStatus = "cancelled"
	BookingCompleted BookingStatus = "completed"
	BookingNoShow    BookingStatus = "no_show"
)

type Booking struct {
	ID           uuid.UUID
	SiteID       uuid.UUID
	VehicleID    uuid.UUID
	LicensePlate string
	SpotLabel    string // optional spot / zone label
	StartAt      time.Time
	EndAt        time.Time
	Status       BookingStatus
	InvitationID *uuid.UUID
	CreatedAt    time.Time
}

// ──────────────────────────────────────────
// Parking sessions
// ──────────────────────────────────────────

type SessionStatus string

const (
	SessionActive    SessionStatus = "active"
	SessionCompleted SessionStatus = "completed"
)

type SessionSource string

const (
	SourceLPR     SessionSource = "lpr"
	SourceManual  SessionSource = "manual"
	SourceBooking SessionSource = "booking"
)

type ParkingSession struct {
	ID             uuid.UUID
	SiteID         uuid.UUID
	EntryGateID    uuid.UUID
	ExitGateID     *uuid.UUID
	VehicleID      uuid.UUID
	LicensePlate   string
	BookingID      *uuid.UUID
	InvitationID   *uuid.UUID
	EntryAt        time.Time
	ExitAt         *time.Time
	Status         SessionStatus
	Source         SessionSource
	IdempotencyKey string // stable key preventing duplicate sessions per real event
	CreatedAt      time.Time
}

// ──────────────────────────────────────────
// Gate actions
// ──────────────────────────────────────────

type GateCommand string

const (
	CommandUnlock GateCommand = "unlock"
	CommandLock   GateCommand = "lock"
)

type GateActionStatus string

const (
	GateActionPending   GateActionStatus = "pending"
	GateActionSent      GateActionStatus = "sent"
	GateActionConfirmed GateActionStatus = "confirmed"
	GateActionFailed    GateActionStatus = "failed"
)

type GateAction struct {
	ID            uuid.UUID
	GateID        uuid.UUID
	Command       GateCommand
	Reason        string
	OperatorID    *uuid.UUID // nil when automated
	CorrelationID uuid.UUID  // links to an AuditEvent
	Status        GateActionStatus
	AttemptCount  int
	LastError     string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// ──────────────────────────────────────────
// Audit events (append-only)
// ──────────────────────────────────────────

type AuditActorType string

const (
	ActorUser   AuditActorType = "user"
	ActorSystem AuditActorType = "system"
	ActorUnifi  AuditActorType = "unifi"
)

type AuditEvent struct {
	ID            uuid.UUID
	EntityType    string
	EntityID      uuid.UUID
	EventType     string
	ActorID       *uuid.UUID
	ActorType     AuditActorType
	Payload       map[string]any
	OccurredAt    time.Time
	SourceSystem  string
	CorrelationID *uuid.UUID
}
