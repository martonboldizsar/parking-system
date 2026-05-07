package service

import (
	"context"
	"fmt"
	"time"

	"parking-system/internal/domain"
	"parking-system/internal/repository"
	"parking-system/internal/unifi"

	"github.com/google/uuid"
)

// SiteService manages parking sites.
type SiteService interface {
	CreateSite(ctx context.Context, name, description string) (*domain.Site, error)
	ListSites(ctx context.Context) ([]*domain.Site, error)
	GetSite(ctx context.Context, id uuid.UUID) (*domain.Site, error)
}

type siteService struct{ sites repository.SiteRepository }

// NewSiteService returns a new SiteService.
func NewSiteService(sites repository.SiteRepository) SiteService {
	return &siteService{sites: sites}
}

func (s *siteService) CreateSite(ctx context.Context, name, description string) (*domain.Site, error) {
	site := &domain.Site{
		ID:          uuid.New(),
		Name:        name,
		Description: description,
		CreatedAt:   time.Now().UTC(),
	}
	if err := s.sites.Create(ctx, site); err != nil {
		return nil, err
	}
	return site, nil
}

func (s *siteService) ListSites(ctx context.Context) ([]*domain.Site, error) {
	return s.sites.List(ctx)
}

func (s *siteService) GetSite(ctx context.Context, id uuid.UUID) (*domain.Site, error) {
	return s.sites.GetByID(ctx, id)
}

// GateService controls physical gates and records actions.
type GateService interface {
	CreateGate(ctx context.Context, siteID uuid.UUID, name, unifiDeviceID, unifiDoorID string, direction domain.GateDirection) (*domain.Gate, error)
	UnlockGate(ctx context.Context, gateID, operatorID uuid.UUID, reason string) (*domain.GateAction, error)
	GetGate(ctx context.Context, id uuid.UUID) (*domain.Gate, error)
	ListGates(ctx context.Context, siteID uuid.UUID) ([]*domain.Gate, error)
	UpdateGateStatus(ctx context.Context, id uuid.UUID, status domain.GateStatus) error
}

type gateService struct {
	gates       repository.GateRepository
	gateActions repository.GateActionRepository
	provider    unifi.AccessProvider
	audit       AuditService
}

// NewGateService returns a new GateService.
func NewGateService(
	gates repository.GateRepository,
	gateActions repository.GateActionRepository,
	provider unifi.AccessProvider,
	audit AuditService,
) GateService {
	return &gateService{
		gates:       gates,
		gateActions: gateActions,
		provider:    provider,
		audit:       audit,
	}
}

func (s *gateService) UnlockGate(ctx context.Context, gateID, operatorID uuid.UUID, reason string) (*domain.GateAction, error) {
	gate, err := s.gates.GetByID(ctx, gateID)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	correlationID := uuid.New()
	action := &domain.GateAction{
		ID:            uuid.New(),
		GateID:        gateID,
		Command:       domain.CommandUnlock,
		Reason:        reason,
		OperatorID:    &operatorID,
		CorrelationID: correlationID,
		Status:        domain.GateActionPending,
		AttemptCount:  0,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := s.gateActions.Create(ctx, action); err != nil {
		return nil, fmt.Errorf("create gate action: %w", err)
	}

	// Attempt to unlock via provider.
	if err := s.provider.UnlockDoor(ctx, gate.UnifiDoorID); err != nil {
		action.Status = domain.GateActionFailed
		action.LastError = err.Error()
		action.AttemptCount++
		action.UpdatedAt = time.Now().UTC()
		_ = s.gateActions.Update(ctx, action)

		_ = s.audit.Append(ctx, &domain.AuditEvent{
			EntityType:    "gate",
			EntityID:      gateID,
			EventType:     "gate.unlock_failed",
			ActorID:       &operatorID,
			ActorType:     domain.ActorUser,
			CorrelationID: &correlationID,
			SourceSystem:  "system",
			Payload:       map[string]any{"error": err.Error(), "reason": reason},
		})

		return nil, fmt.Errorf("%w: %s", domain.ErrGateUnreachable, err.Error())
	}

	action.Status = domain.GateActionSent
	action.AttemptCount++
	action.UpdatedAt = time.Now().UTC()
	_ = s.gateActions.Update(ctx, action)

	_ = s.audit.Append(ctx, &domain.AuditEvent{
		EntityType:    "gate",
		EntityID:      gateID,
		EventType:     "gate.unlocked",
		ActorID:       &operatorID,
		ActorType:    domain.ActorUser,
		CorrelationID: &correlationID,
		SourceSystem:  "system",
		Payload:       map[string]any{"reason": reason, "unifi_door_id": gate.UnifiDoorID},
	})

	return action, nil
}

func (s *gateService) CreateGate(ctx context.Context, siteID uuid.UUID, name, unifiDeviceID, unifiDoorID string, direction domain.GateDirection) (*domain.Gate, error) {
	gate := &domain.Gate{
		ID:            uuid.New(),
		SiteID:        siteID,
		Name:          name,
		UnifiDeviceID: unifiDeviceID,
		UnifiDoorID:   unifiDoorID,
		Direction:     direction,
		Status:        domain.GateStatusUnknown,
		CreatedAt:     time.Now().UTC(),
	}
	if err := s.gates.Create(ctx, gate); err != nil {
		return nil, err
	}
	return gate, nil
}

func (s *gateService) GetGate(ctx context.Context, id uuid.UUID) (*domain.Gate, error) {
	return s.gates.GetByID(ctx, id)
}

func (s *gateService) ListGates(ctx context.Context, siteID uuid.UUID) ([]*domain.Gate, error) {
	return s.gates.ListBySite(ctx, siteID)
}

func (s *gateService) UpdateGateStatus(ctx context.Context, id uuid.UUID, status domain.GateStatus) error {
	return s.gates.UpdateStatus(ctx, id, status)
}
