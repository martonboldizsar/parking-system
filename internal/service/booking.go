package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"parking-system/internal/domain"
	"parking-system/internal/repository"

	"github.com/google/uuid"
)

// BookingService manages parking space reservations.
type BookingService interface {
	CreateBooking(ctx context.Context, req CreateBookingRequest) (*domain.Booking, error)
	CancelBooking(ctx context.Context, bookingID, actorID uuid.UUID) error
	GetBooking(ctx context.Context, id uuid.UUID) (*domain.Booking, error)
	ListBookings(ctx context.Context, f repository.BookingFilter) ([]*domain.Booking, error)
}

// CreateBookingRequest carries the inputs for a new booking.
type CreateBookingRequest struct {
	VehicleID    uuid.UUID
	LicensePlate string
	SiteID       uuid.UUID
	SpotLabel    string
	StartAt      time.Time
	EndAt        time.Time
	ActorID      uuid.UUID
	ActorRole    domain.UserRole
}

type bookingService struct {
	bookings     repository.BookingRepository
	vehicles     repository.VehicleRepository
	sites        repository.SiteRepository
	siteAccess   repository.SiteAuthorizationRepository
	siteManagers repository.SiteManagerRepository
	audit        AuditService
}

// NewBookingService returns a new BookingService.
func NewBookingService(
	bookings repository.BookingRepository,
	vehicles repository.VehicleRepository,
	sites repository.SiteRepository,
	siteAccess repository.SiteAuthorizationRepository,
	siteManagers repository.SiteManagerRepository,
	audit AuditService,
) BookingService {
	return &bookingService{
		bookings:     bookings,
		vehicles:     vehicles,
		sites:        sites,
		siteAccess:   siteAccess,
		siteManagers: siteManagers,
		audit:        audit,
	}
}

func (s *bookingService) CreateBooking(ctx context.Context, req CreateBookingRequest) (*domain.Booking, error) {
	if req.ActorID == uuid.Nil {
		return nil, domain.ErrUnauthorized
	}
	if !req.EndAt.After(req.StartAt) {
		return nil, fmt.Errorf("%w: end_at must be after start_at", domain.ErrInvalidInput)
	}

	// Visitors and operators cannot create bookings
	if req.ActorRole == domain.RoleVisitor || req.ActorRole == domain.RoleOperator {
		return nil, domain.ErrForbidden
	}

	// Authorization check
	if req.ActorRole == domain.RoleAdmin {
		// Admin can do anything
	} else if req.ActorRole == domain.RoleSiteManager {
		// Site managers can only create bookings for their assigned sites
		if s.siteManagers != nil {
			isManager, err := s.siteManagers.CheckByUserAndSite(ctx, req.ActorID, req.SiteID)
			if err != nil {
				return nil, err
			}
			if !isManager {
				return nil, domain.ErrForbidden
			}
		}
	} else {
		// RoleUser and RoleOperator need explicit authorization
		authorized, err := s.siteAccess.IsAuthorized(ctx, req.ActorID, req.SiteID)
		if err != nil {
			return nil, err
		}
		if !authorized {
			return nil, domain.ErrForbidden
		}
	}

	var vehicleID uuid.UUID
	switch {
	case req.VehicleID != uuid.Nil:
		vehicleID = req.VehicleID
	case req.LicensePlate != "":
		vehicle, err := s.vehicles.Upsert(ctx, req.LicensePlate, &req.ActorID)
		if err != nil {
			return nil, fmt.Errorf("upsert vehicle: %w", err)
		}
		vehicleID = vehicle.ID
	default:
		return nil, fmt.Errorf("%w: vehicle_id or license_plate is required", domain.ErrInvalidInput)
	}

	site, err := s.sites.GetByID(ctx, req.SiteID)
	if err != nil {
		return nil, err
	}
	if site.TotalSlots > 0 {
		overlappingAtSite, err := s.bookings.CountConfirmedOverlappingSite(ctx, req.SiteID, req.StartAt, req.EndAt)
		if err != nil {
			return nil, err
		}
		if overlappingAtSite >= site.TotalSlots {
			return nil, fmt.Errorf("%w: no slot capacity available for the selected window", domain.ErrConflict)
		}
	}

	overlap, err := s.bookings.HasOverlap(ctx, vehicleID, req.StartAt, req.EndAt, nil)
	if err != nil {
		return nil, err
	}
	if overlap {
		return nil, domain.ErrBookingOverlap
	}

	b := &domain.Booking{
		ID:        uuid.New(),
		VehicleID: vehicleID,
		SiteID:    req.SiteID,
		SpotLabel: req.SpotLabel,
		StartAt:   req.StartAt,
		EndAt:     req.EndAt,
		Status:    domain.BookingConfirmed,
		CreatedAt: time.Now().UTC(),
	}
	if err := s.bookings.Create(ctx, b); err != nil {
		return nil, err
	}

	_ = s.audit.Append(ctx, &domain.AuditEvent{
		EntityType:   "booking",
		EntityID:     b.ID,
		EventType:    "booking.created",
		ActorID:      &req.ActorID,
		ActorType:    domain.ActorUser,
		SourceSystem: "system",
	})

	return b, nil
}

func (s *bookingService) CancelBooking(ctx context.Context, bookingID, actorID uuid.UUID) error {
	b, err := s.bookings.GetByID(ctx, bookingID)
	if err != nil {
		return err
	}
	if b.Status != domain.BookingConfirmed {
		return fmt.Errorf("%w: booking is not in confirmed state", domain.ErrInvalidInput)
	}
	if err := s.bookings.UpdateStatus(ctx, bookingID, domain.BookingCancelled); err != nil {
		return err
	}

	_ = s.audit.Append(ctx, &domain.AuditEvent{
		EntityType:   "booking",
		EntityID:     bookingID,
		EventType:    "booking.cancelled",
		ActorID:      &actorID,
		ActorType:    domain.ActorUser,
		SourceSystem: "system",
	})

	return nil
}

func (s *bookingService) GetBooking(ctx context.Context, id uuid.UUID) (*domain.Booking, error) {
	b, err := s.bookings.GetByID(ctx, id)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, domain.ErrNotFound
	}
	return b, err
}

func (s *bookingService) ListBookings(ctx context.Context, f repository.BookingFilter) ([]*domain.Booking, error) {
	return s.bookings.List(ctx, f)
}
