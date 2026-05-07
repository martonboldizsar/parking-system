package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"parking-system/internal/domain"
	"parking-system/internal/event"
	"parking-system/internal/repository"
	"parking-system/internal/repository/postgres"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SessionService manages parking sessions, including LPR-triggered entry/exit.
type SessionService interface {
	StartSession(ctx context.Context, req StartSessionRequest) (*domain.ParkingSession, error)
	EndSession(ctx context.Context, sessionID, actorID uuid.UUID) (*domain.ParkingSession, error)
	GetSession(ctx context.Context, id uuid.UUID) (*domain.ParkingSession, error)
	ListSessions(ctx context.Context, f repository.SessionFilter) ([]*domain.ParkingSession, error)
	HandleLPREvent(ctx context.Context, e event.Event) error
}

// StartSessionRequest carries the parameters for manually starting a session.
type StartSessionRequest struct {
	LicensePlate string
	EntryGateID  uuid.UUID
	Source       domain.SessionSource
	ActorID      uuid.UUID
}

type sessionService struct {
	db          *pgxpool.Pool
	sessions    repository.SessionRepository
	gates       repository.GateRepository
	vehicles    repository.VehicleRepository
	bookings    repository.BookingRepository
	invitations repository.InvitationRepository
	audit       AuditService
}

// NewSessionService returns a new SessionService.
func NewSessionService(
	db *pgxpool.Pool,
	sessions repository.SessionRepository,
	gates repository.GateRepository,
	vehicles repository.VehicleRepository,
	bookings repository.BookingRepository,
	invitations repository.InvitationRepository,
	audit AuditService,
) SessionService {
	return &sessionService{
		db:          db,
		sessions:    sessions,
		gates:       gates,
		vehicles:    vehicles,
		bookings:    bookings,
		invitations: invitations,
		audit:       audit,
	}
}

func (s *sessionService) StartSession(ctx context.Context, req StartSessionRequest) (*domain.ParkingSession, error) {
	var session *domain.ParkingSession

	err := postgres.WithTx(ctx, s.db, func(tx pgx.Tx) error {
		txVehicles := postgres.NewVehicleRepo(tx)
		txSessions := postgres.NewSessionRepo(tx)
		txBookings := postgres.NewBookingRepo(tx)
		txGates := postgres.NewGateRepo(tx)

		gate, err := txGates.GetByID(ctx, req.EntryGateID)
		if err != nil {
			return err
		}

		vehicle, err := txVehicles.Upsert(ctx, req.LicensePlate, nil)
		if err != nil {
			return fmt.Errorf("upsert vehicle: %w", err)
		}

		existing, err := txSessions.GetActiveByVehicle(ctx, vehicle.ID)
		if err != nil && !errors.Is(err, domain.ErrNotFound) {
			return err
		}
		if existing != nil {
			return domain.ErrSessionAlreadyActive
		}

		// Optionally link an active booking for this vehicle.
		now := time.Now().UTC()
		var bookingID *uuid.UUID
		if booking, err := txBookings.FindActiveForVehicle(ctx, vehicle.ID, now); err == nil && booking != nil {
			bookingID = &booking.ID
		}

		session = &domain.ParkingSession{
			ID:             uuid.New(),
			SiteID:         gate.SiteID,
			VehicleID:      vehicle.ID,
			EntryGateID:    req.EntryGateID,
			Source:         req.Source,
			BookingID:      bookingID,
			Status:         domain.SessionActive,
			EntryAt:        now,
			IdempotencyKey: uuid.New().String(),
			CreatedAt:      now,
		}
		if err := txSessions.Create(ctx, session); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	_ = s.audit.Append(ctx, &domain.AuditEvent{
		EntityType:   "session",
		EntityID:     session.ID,
		EventType:    "session.started",
		ActorID:      &req.ActorID,
		ActorType:    domain.ActorUser,
		SourceSystem: string(req.Source),
		Payload:      map[string]any{"license_plate": req.LicensePlate},
	})

	return session, nil
}

func (s *sessionService) EndSession(ctx context.Context, sessionID, actorID uuid.UUID) (*domain.ParkingSession, error) {
	sess, err := s.sessions.GetByID(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	if sess.Status != domain.SessionActive {
		return nil, fmt.Errorf("%w: session is not active", domain.ErrInvalidInput)
	}

	now := time.Now().UTC()
	sess.Status = domain.SessionCompleted
	sess.ExitAt = &now

	if err := s.sessions.Update(ctx, sess); err != nil {
		return nil, err
	}

	_ = s.audit.Append(ctx, &domain.AuditEvent{
		EntityType:   "session",
		EntityID:     sessionID,
		EventType:    "session.ended",
		ActorID:      &actorID,
		ActorType:    domain.ActorUser,
		SourceSystem: "system",
	})

	return sess, nil
}

func (s *sessionService) GetSession(ctx context.Context, id uuid.UUID) (*domain.ParkingSession, error) {
	return s.sessions.GetByID(ctx, id)
}

func (s *sessionService) ListSessions(ctx context.Context, f repository.SessionFilter) ([]*domain.ParkingSession, error) {
	return s.sessions.List(ctx, f)
}

// HandleLPREvent processes a normalised LPR event from the UniFi ingestor.
// Entry events open a new session; exit events close an existing active session.
func (s *sessionService) HandleLPREvent(ctx context.Context, e event.Event) error {
	// Idempotency guard: skip if we already processed this event.
	existing, err := s.sessions.GetByIdempotencyKey(ctx, e.ID)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return fmt.Errorf("idempotency check: %w", err)
	}
	if existing != nil {
		return nil // already processed
	}

	payload, err := event.AsLPRPayload(e)
	if err != nil {
		return fmt.Errorf("parse lpr payload: %w", err)
	}

	vehicle, err := s.vehicles.Upsert(ctx, payload.LicensePlate, nil)
	if err != nil {
		return fmt.Errorf("upsert vehicle: %w", err)
	}

	now := time.Now().UTC()

	// Resolve gate ID from the pre-resolved string in the payload.
	gateID, err := uuid.Parse(payload.GateID)
	if err != nil {
		return fmt.Errorf("invalid gate_id in lpr payload: %w", err)
	}

	gate, err := s.gates.GetByID(ctx, gateID)
	if err != nil {
		return err
	}

	switch payload.Direction {
	case "entry":
		// Check for an existing active session — if found, it's a duplicate entry; skip.
		active, err := s.sessions.GetActiveByVehicle(ctx, vehicle.ID)
		if err != nil && !errors.Is(err, domain.ErrNotFound) {
			return err
		}
		if active != nil {
			return nil
		}

		var bookingID *uuid.UUID
		if booking, err := s.bookings.FindActiveForVehicle(ctx, vehicle.ID, now); err == nil && booking != nil {
			bookingID = &booking.ID
		}

		sess := &domain.ParkingSession{
			ID:             uuid.New(),
			SiteID:         gate.SiteID,
			VehicleID:      vehicle.ID,
			EntryGateID:    gateID,
			Source:         domain.SourceLPR,
			BookingID:      bookingID,
			Status:         domain.SessionActive,
			EntryAt:        e.SourceTimestamp,
			IdempotencyKey: e.ID,
			CreatedAt:      now,
		}
		if err := s.sessions.Create(ctx, sess); err != nil {
			return err
		}

		_ = s.audit.Append(ctx, &domain.AuditEvent{
			EntityType:   "session",
			EntityID:     sess.ID,
			EventType:    "session.started",
			ActorType:    domain.ActorUnifi,
			SourceSystem: e.SourceSystem,
			Payload:      map[string]any{"license_plate": payload.LicensePlate, "event_id": e.ID},
		})

	case "exit":
		active, err := s.sessions.GetActiveByVehicle(ctx, vehicle.ID)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return nil // no active session to close
			}
			return err
		}

		active.Status = domain.SessionCompleted
		active.ExitGateID = &gateID
		t := e.SourceTimestamp
		active.ExitAt = &t

		if err := s.sessions.Update(ctx, active); err != nil {
			return err
		}

		_ = s.audit.Append(ctx, &domain.AuditEvent{
			EntityType:   "session",
			EntityID:     active.ID,
			EventType:    "session.ended",
			ActorType:    domain.ActorUnifi,
			SourceSystem: e.SourceSystem,
			Payload:      map[string]any{"license_plate": payload.LicensePlate, "event_id": e.ID},
		})
	}

	return nil
}
