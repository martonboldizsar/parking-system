package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"parking-system/internal/domain"
	"parking-system/internal/repository"

	"github.com/google/uuid"
)

// InvitationService manages visitor invitations.
type InvitationService interface {
	CreateInvitation(ctx context.Context, req CreateInvitationRequest) (*domain.Invitation, error)
	RevokeInvitation(ctx context.Context, id, actorID uuid.UUID) error
	GetInvitation(ctx context.Context, id uuid.UUID) (*domain.Invitation, error)
	GetByToken(ctx context.Context, token string) (*domain.Invitation, error)
	ListInvitations(ctx context.Context, f repository.InvitationFilter) ([]*domain.Invitation, error)
	// ValidatePlate checks whether a licence plate has a valid, un-expired invitation.
	ValidatePlate(ctx context.Context, plate string) (*domain.Invitation, error)
}

// CreateInvitationRequest carries the inputs for a new visitor invitation.
type CreateInvitationRequest struct {
	LicensePlate string
	SiteID       uuid.UUID
	ValidFrom    time.Time
	ValidUntil   time.Time
	ActorID      uuid.UUID
	Note         string
}

type invitationService struct {
	invitations repository.InvitationRepository
	audit       AuditService
}

// NewInvitationService returns a new InvitationService.
func NewInvitationService(invitations repository.InvitationRepository, audit AuditService) InvitationService {
	return &invitationService{invitations: invitations, audit: audit}
}

func (s *invitationService) CreateInvitation(ctx context.Context, req CreateInvitationRequest) (*domain.Invitation, error) {
	if !req.ValidUntil.After(req.ValidFrom) {
		return nil, fmt.Errorf("%w: valid_until must be after valid_from", domain.ErrInvalidInput)
	}

	tok, err := secureToken()
	if err != nil {
		return nil, fmt.Errorf("generate token: %w", err)
	}

	inv := &domain.Invitation{
		ID:           uuid.New(),
		LicensePlate: req.LicensePlate,
		SiteID:       req.SiteID,
		Token:        tok,
		Status:       domain.InvitationPending,
		ValidFrom:    req.ValidFrom,
		ValidUntil:   req.ValidUntil,
				CreatedAt:    time.Now().UTC(),
	}
	if err := s.invitations.Create(ctx, inv); err != nil {
		return nil, err
	}

	_ = s.audit.Append(ctx, &domain.AuditEvent{
		EntityType:   "invitation",
		EntityID:     inv.ID,
		EventType:    "invitation.created",
		ActorID:      &req.ActorID,
		ActorType:    domain.ActorUser,
		SourceSystem: "system",
	})

	return inv, nil
}

func (s *invitationService) RevokeInvitation(ctx context.Context, id, actorID uuid.UUID) error {
	inv, err := s.invitations.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if inv.Status != domain.InvitationPending {
		return fmt.Errorf("%w: invitation is not pending", domain.ErrInvalidInput)
	}
	if err := s.invitations.UpdateStatus(ctx, id, domain.InvitationRevoked); err != nil {
		return err
	}

	_ = s.audit.Append(ctx, &domain.AuditEvent{
		EntityType:   "invitation",
		EntityID:     id,
		EventType:    "invitation.revoked",
		ActorID:      &actorID,
		ActorType:    domain.ActorUser,
		SourceSystem: "system",
	})

	return nil
}

func (s *invitationService) GetInvitation(ctx context.Context, id uuid.UUID) (*domain.Invitation, error) {
	return s.invitations.GetByID(ctx, id)
}

func (s *invitationService) GetByToken(ctx context.Context, token string) (*domain.Invitation, error) {
	return s.invitations.GetByToken(ctx, token)
}

func (s *invitationService) ListInvitations(ctx context.Context, f repository.InvitationFilter) ([]*domain.Invitation, error) {
	return s.invitations.List(ctx, f)
}

func (s *invitationService) ValidatePlate(ctx context.Context, plate string) (*domain.Invitation, error) {
	inv, err := s.invitations.FindValidByPlate(ctx, nil, plate, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	return inv, nil
}

// secureToken generates a 32-byte cryptographically-random hex token.
func secureToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
