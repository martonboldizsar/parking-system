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

// GateService controls physical gates and records actions.
type GateService interface {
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

func (s *gateService) GetGate(ctx context.Context, id uuid.UUID) (*domain.Gate, error) {
	return s.gates.GetByID(ctx, id)
}

func (s *gateService) ListGates(ctx context.Context, siteID uuid.UUID) ([]*domain.Gate, error) {
	return s.gates.ListBySite(ctx, siteID)
}

func (s *gateService) UpdateGateStatus(ctx context.Context, id uuid.UUID, status domain.GateStatus) error {
	return s.gates.UpdateStatus(ctx, id, status)
}
