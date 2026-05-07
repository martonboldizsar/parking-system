package postgres

import (
	"context"
	"errors"

	"parking-system/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type GateRepo struct{ db DBTX }
func NewGateRepo(db DBTX) *GateRepo { return &GateRepo{db: db} }

func (r *GateRepo) Create(ctx context.Context, g *domain.Gate) error {
	_, err := r.db.Exec(ctx,
		"INSERT INTO gates (id,site_id,name,unifi_device_id,unifi_door_id,direction,status,created_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)",
		g.ID,g.SiteID,g.Name,g.UnifiDeviceID,g.UnifiDoorID,string(g.Direction),string(g.Status),g.CreatedAt)
	return err
}

func (r *GateRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Gate, error) {
	row := r.db.QueryRow(ctx, "SELECT id,site_id,name,unifi_device_id,unifi_door_id,direction,status,created_at FROM gates WHERE id=$1", id)
	return scanGate(row)
}

func (r *GateRepo) GetByUnifiDoorID(ctx context.Context, doorID string) (*domain.Gate, error) {
	row := r.db.QueryRow(ctx, "SELECT id,site_id,name,unifi_device_id,unifi_door_id,direction,status,created_at FROM gates WHERE unifi_door_id=$1", doorID)
	return scanGate(row)
}

func (r *GateRepo) ListBySite(ctx context.Context, siteID uuid.UUID) ([]*domain.Gate, error) {
	rows, err := r.db.Query(ctx, "SELECT id,site_id,name,unifi_device_id,unifi_door_id,direction,status,created_at FROM gates WHERE site_id=$1 ORDER BY name", siteID)
	if err != nil { return nil, err }
	defer rows.Close()
	var out []*domain.Gate
	for rows.Next() {
		g, err := scanGate(rows)
		if err != nil { return nil, err }
		out = append(out, g)
	}
	return out, rows.Err()
}

func (r *GateRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.GateStatus) error {
	_, err := r.db.Exec(ctx, "UPDATE gates SET status=$1 WHERE id=$2", string(status), id)
	return err
}

type GateActionRepo struct{ db DBTX }
func NewGateActionRepo(db DBTX) *GateActionRepo { return &GateActionRepo{db: db} }

func (r *GateActionRepo) Create(ctx context.Context, a *domain.GateAction) error {
	_, err := r.db.Exec(ctx,
		"INSERT INTO gate_actions (id,gate_id,command,reason,operator_id,correlation_id,status,attempt_count,last_error,created_at,updated_at) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)",
		a.ID,a.GateID,string(a.Command),a.Reason,a.OperatorID,a.CorrelationID,string(a.Status),a.AttemptCount,a.LastError,a.CreatedAt,a.UpdatedAt)
	return err
}

func (r *GateActionRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.GateAction, error) {
	row := r.db.QueryRow(ctx, "SELECT id,gate_id,command,reason,operator_id,correlation_id,status,attempt_count,last_error,created_at,updated_at FROM gate_actions WHERE id=$1", id)
	return scanGateAction(row)
}

func (r *GateActionRepo) Update(ctx context.Context, a *domain.GateAction) error {
	_, err := r.db.Exec(ctx, "UPDATE gate_actions SET status=$1,attempt_count=$2,last_error=$3,updated_at=$4 WHERE id=$5",
		string(a.Status),a.AttemptCount,a.LastError,a.UpdatedAt,a.ID)
	return err
}

func scanGate(s bookingScanner) (*domain.Gate, error) {
	var g domain.Gate
	var direction, status string
	err := s.Scan(&g.ID,&g.SiteID,&g.Name,&g.UnifiDeviceID,&g.UnifiDoorID,&direction,&status,&g.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) { return nil, domain.ErrNotFound }
	if err != nil { return nil, err }
	g.Direction = domain.GateDirection(direction)
	g.Status = domain.GateStatus(status)
	return &g, nil
}

func scanGateAction(s bookingScanner) (*domain.GateAction, error) {
	var a domain.GateAction
	var command, status string
	err := s.Scan(&a.ID,&a.GateID,&command,&a.Reason,&a.OperatorID,&a.CorrelationID,&status,&a.AttemptCount,&a.LastError,&a.CreatedAt,&a.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) { return nil, domain.ErrNotFound }
	if err != nil { return nil, err }
	a.Command = domain.GateCommand(command)
	a.Status = domain.GateActionStatus(status)
	return &a, nil
}
