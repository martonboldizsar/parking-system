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
	VehicleID uuid.UUID
	SiteID    uuid.UUID
	SpotLabel string
	StartAt   time.Time
	EndAt     time.Time
	ActorID   uuid.UUID
}

type bookingService struct {
	bookings repository.BookingRepository
	audit    AuditService
}

// NewBookingService returns a new BookingService.
func NewBookingService(
	bookings repository.BookingRepository,
	audit AuditService,
) BookingService {
	return &bookingService{bookings: bookings, audit: audit}
}

func (s *bookingService) CreateBooking(ctx context.Context, req CreateBookingRequest) (*domain.Booking, error) {
	if !req.EndAt.After(req.StartAt) {
		return nil, fmt.Errorf("%w: end_at must be after start_at", domain.ErrInvalidInput)
	}

	overlap, err := s.bookings.HasOverlap(ctx, req.VehicleID, req.StartAt, req.EndAt, nil)
	if err != nil {
		return nil, err
	}
	if overlap {
		return nil, domain.ErrBookingOverlap
	}

	b := &domain.Booking{
		ID:        uuid.New(),
		VehicleID: req.VehicleID,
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
