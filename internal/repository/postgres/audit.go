package postgres

import (
	"context"
	"strconv"

	"parking-system/internal/domain"
	"parking-system/internal/repository"
)

// AuditRepo appends immutable audit events and supports filtered queries.
type AuditRepo struct{ db DBTX }

func NewAuditRepo(db DBTX) *AuditRepo { return &AuditRepo{db: db} }

func (r *AuditRepo) Append(ctx context.Context, e *domain.AuditEvent) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO audit_events
			(id, entity_type, entity_id, event_type, actor_id, actor_type,
			 payload, occurred_at, source_system, correlation_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		e.ID, e.EntityType, e.EntityID, e.EventType, e.ActorID, string(e.ActorType),
		e.Payload, e.OccurredAt, e.SourceSystem, e.CorrelationID,
	)
	return err
}

func (r *AuditRepo) List(ctx context.Context, f repository.AuditFilter) ([]*domain.AuditEvent, error) {
	q := `SELECT id, entity_type, entity_id, event_type, actor_id, actor_type,
		         payload, occurred_at, source_system, correlation_id
		  FROM audit_events WHERE 1=1`
	args := []any{}
	n := 1

	if f.EntityType != nil {
		q += " AND entity_type = $" + strconv.Itoa(n)
		args = append(args, *f.EntityType)
		n++
	}
	if f.EntityID != nil {
		q += " AND entity_id = $" + strconv.Itoa(n)
		args = append(args, *f.EntityID)
		n++
	}
	if f.CorrelationID != nil {
		q += " AND correlation_id = $" + strconv.Itoa(n)
		args = append(args, *f.CorrelationID)
		n++
	}
	if f.From != nil {
		q += " AND occurred_at >= $" + strconv.Itoa(n)
		args = append(args, *f.From)
		n++
	}
	if f.Until != nil {
		q += " AND occurred_at <= $" + strconv.Itoa(n)
		args = append(args, *f.Until)
		n++
	}

	q += " ORDER BY occurred_at DESC"
	limit := f.Limit
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	q += " LIMIT $" + strconv.Itoa(n) + " OFFSET $" + strconv.Itoa(n+1)
	args = append(args, limit, f.Offset)

	rows, err := r.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*domain.AuditEvent, 0)
	for rows.Next() {
		var e domain.AuditEvent
		var actorType string
		if err := rows.Scan(
			&e.ID, &e.EntityType, &e.EntityID, &e.EventType, &e.ActorID, &actorType,
			&e.Payload, &e.OccurredAt, &e.SourceSystem, &e.CorrelationID,
		); err != nil {
			return nil, err
		}
		e.ActorType = domain.AuditActorType(actorType)
		out = append(out, &e)
	}
	return out, rows.Err()
}
