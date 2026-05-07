package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"parking-system/internal/domain"
	"parking-system/internal/repository"
)

// AuditService records immutable audit events and supports filtered queries.
type AuditService interface {
	Append(ctx context.Context, e *domain.AuditEvent) error
	List(ctx context.Context, f repository.AuditFilter) ([]*domain.AuditEvent, error)
}

type auditService struct {
	repo repository.AuditRepository
}

// NewAuditService returns a new AuditService backed by the given repository.
func NewAuditService(repo repository.AuditRepository) AuditService {
	return &auditService{repo: repo}
}

func (s *auditService) Append(ctx context.Context, e *domain.AuditEvent) error {
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}
	if e.OccurredAt.IsZero() {
		e.OccurredAt = time.Now().UTC()
	}
	return s.repo.Append(ctx, e)
}

func (s *auditService) List(ctx context.Context, f repository.AuditFilter) ([]*domain.AuditEvent, error) {
	return s.repo.List(ctx, f)
}
