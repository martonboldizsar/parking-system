package repository

import (
	"context"
	"time"

	"parking-system/internal/domain"

	"github.com/google/uuid"
)

// ──────────────────────────────────────────
// Shared helpers
// ──────────────────────────────────────────

// SessionFilter selects parking sessions.
type SessionFilter struct {
	SiteID    *uuid.UUID
	VehicleID *uuid.UUID
	// OwnerID, when set, restricts results to sessions whose vehicle is owned by this user.
	OwnerID *uuid.UUID
	Status  *domain.SessionStatus
	From    *time.Time
	Until   *time.Time
	Limit   int
	Offset  int
}

// BookingFilter selects bookings.
type BookingFilter struct {
	SiteID    *uuid.UUID
	VehicleID *uuid.UUID
	// OwnerID, when set, restricts results to bookings whose vehicle is owned by this user.
	OwnerID *uuid.UUID
	Status  *domain.BookingStatus
	From    *time.Time
	Until   *time.Time
	Limit   int
	Offset  int
}

// InvitationFilter selects invitations.
type InvitationFilter struct {
	SiteID    *uuid.UUID
	InviterID *uuid.UUID
	VisitorEmail *string
	// OwnedByActor, when true, uses an OR condition: inviter_id = InviterID OR visitor_email = VisitorEmail.
	// Both InviterID and VisitorEmail must be set when this flag is true.
	OwnedByActor bool
	Status       *domain.InvitationStatus
	Limit        int
	Offset       int
}

// AuditFilter selects audit events.
type AuditFilter struct {
	EntityType    *string
	EntityID      *uuid.UUID
	CorrelationID *uuid.UUID
	From          *time.Time
	Until         *time.Time
	Limit         int
	Offset        int
}

// ──────────────────────────────────────────
// UserRepository
// ──────────────────────────────────────────

type UserRepository interface {
	Create(ctx context.Context, u *domain.User) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	List(ctx context.Context) ([]*domain.User, error)
}

// ──────────────────────────────────────────
// SiteRepository
// ──────────────────────────────────────────

type SiteRepository interface {
	Create(ctx context.Context, s *domain.Site) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Site, error)
	List(ctx context.Context) ([]*domain.Site, error)
	ListByIDs(ctx context.Context, ids []uuid.UUID) ([]*domain.Site, error)
	UpdateTotalSlots(ctx context.Context, id uuid.UUID, totalSlots int) error
	GetUnifiConfig(ctx context.Context, siteID uuid.UUID) (*domain.SiteUnifiConfig, error)
	UpsertUnifiConfig(ctx context.Context, cfg *domain.SiteUnifiConfig) error
}

// SiteAuthorizationRepository stores user-to-site booking permissions.
type SiteAuthorizationRepository interface {
	Grant(ctx context.Context, userID, siteID uuid.UUID) error
	Revoke(ctx context.Context, userID, siteID uuid.UUID) error
	IsAuthorized(ctx context.Context, userID, siteID uuid.UUID) (bool, error)
	ListSiteIDsByUser(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error)
	ListUserIDsBySite(ctx context.Context, siteID uuid.UUID) ([]uuid.UUID, error)
}

// SiteManagerRepository stores user-to-site manager role assignments.
type SiteManagerRepository interface {
	Grant(ctx context.Context, userID, siteID uuid.UUID) error
	Revoke(ctx context.Context, userID, siteID uuid.UUID) error
	CheckByUserAndSite(ctx context.Context, userID, siteID uuid.UUID) (bool, error)
	ListSiteIDsByManager(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error)
	ListManagerIDsBySite(ctx context.Context, siteID uuid.UUID) ([]uuid.UUID, error)
}

// ──────────────────────────────────────────
// GateRepository
// ──────────────────────────────────────────

type GateRepository interface {
	Create(ctx context.Context, g *domain.Gate) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Gate, error)
	GetByUnifiDoorID(ctx context.Context, doorID string) (*domain.Gate, error)
	ListBySite(ctx context.Context, siteID uuid.UUID) ([]*domain.Gate, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status domain.GateStatus) error
}

// ──────────────────────────────────────────
// VehicleRepository
// ──────────────────────────────────────────

type VehicleRepository interface {
	Create(ctx context.Context, v *domain.Vehicle) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Vehicle, error)
	GetByPlate(ctx context.Context, plate string) (*domain.Vehicle, error)
	ListByOwner(ctx context.Context, ownerID uuid.UUID) ([]*domain.Vehicle, error)
	// Upsert returns the existing vehicle or creates it; used during LPR ingestion.
	Upsert(ctx context.Context, plate string, ownerID *uuid.UUID) (*domain.Vehicle, error)
	UpdateLicensePlate(ctx context.Context, id uuid.UUID, plate string) (*domain.Vehicle, error)
}

// ──────────────────────────────────────────
// InvitationRepository
// ──────────────────────────────────────────

type InvitationRepository interface {
	Create(ctx context.Context, inv *domain.Invitation) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Invitation, error)
	GetByToken(ctx context.Context, token string) (*domain.Invitation, error)
	// FindValidByPlate returns an active invitation for the given plate at the given site and time.
	// FindValidByPlate returns an active invitation for the given plate; optionally scoped to siteID (nil = any site).
	FindValidByPlate(ctx context.Context, siteID *uuid.UUID, plate string, at time.Time) (*domain.Invitation, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status domain.InvitationStatus) error
	List(ctx context.Context, f InvitationFilter) ([]*domain.Invitation, error)
}

// ──────────────────────────────────────────
// BookingRepository
// ──────────────────────────────────────────

type BookingRepository interface {
	Create(ctx context.Context, b *domain.Booking) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Booking, error)
	// HasOverlap reports whether a confirmed booking already exists for the vehicle in [start, end).
	HasOverlap(ctx context.Context, vehicleID uuid.UUID, start, end time.Time, excludeID *uuid.UUID) (bool, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status domain.BookingStatus) error
	List(ctx context.Context, f BookingFilter) ([]*domain.Booking, error)
	// FindActiveForVehicle finds a confirmed booking covering the given moment.
	FindActiveForVehicle(ctx context.Context, vehicleID uuid.UUID, at time.Time) (*domain.Booking, error)
	// ListExpiredConfirmed returns confirmed bookings whose end_at has passed.
	ListExpiredConfirmed(ctx context.Context, before time.Time) ([]*domain.Booking, error)
	// CountConfirmedOverlappingSite counts confirmed bookings that overlap [start, end) at a site.
	CountConfirmedOverlappingSite(ctx context.Context, siteID uuid.UUID, start, end time.Time) (int, error)
	// ListDetailedBySiteWindow returns bookings with vehicle/owner details in a window.
	ListDetailedBySiteWindow(ctx context.Context, siteID uuid.UUID, from, until time.Time, limit int) ([]*domain.SiteSlotBooking, error)
}

// ──────────────────────────────────────────
// SessionRepository
// ──────────────────────────────────────────

type SessionRepository interface {
	Create(ctx context.Context, s *domain.ParkingSession) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.ParkingSession, error)
	GetByIdempotencyKey(ctx context.Context, key string) (*domain.ParkingSession, error)
	// GetActiveByVehicle returns the current active session for a vehicle, or nil.
	GetActiveByVehicle(ctx context.Context, vehicleID uuid.UUID) (*domain.ParkingSession, error)
	Update(ctx context.Context, s *domain.ParkingSession) error
	List(ctx context.Context, f SessionFilter) ([]*domain.ParkingSession, error)
	// ListStaleSessions returns active sessions older than the given threshold.
	ListStaleSessions(ctx context.Context, olderThan time.Time) ([]*domain.ParkingSession, error)
	// CountActiveBySite counts active sessions (currently occupied slots) for a site.
	CountActiveBySite(ctx context.Context, siteID uuid.UUID) (int, error)
	// ListActiveDetailedBySite returns active occupancy details with vehicle plate.
	ListActiveDetailedBySite(ctx context.Context, siteID uuid.UUID, limit int) ([]*domain.SiteSlotSession, error)
}

// ──────────────────────────────────────────
// GateActionRepository
// ──────────────────────────────────────────

type GateActionRepository interface {
	Create(ctx context.Context, a *domain.GateAction) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.GateAction, error)
	Update(ctx context.Context, a *domain.GateAction) error
}

// ──────────────────────────────────────────
// AuditRepository
// ──────────────────────────────────────────

type AuditRepository interface {
	Append(ctx context.Context, e *domain.AuditEvent) error
	List(ctx context.Context, f AuditFilter) ([]*domain.AuditEvent, error)
}
