package postgres

import (
	"context"
	"errors"
	"time"

	"parking-system/internal/domain"
	"parking-system/internal/repository"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type SessionRepo struct{ db DBTX }

func NewSessionRepo(db DBTX) *SessionRepo { return &SessionRepo{db: db} }

func (r *SessionRepo) Create(ctx context.Context, s *domain.ParkingSession) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO parking_sessions
			(id, site_id, entry_gate_id, exit_gate_id, vehicle_id, booking_id, invitation_id,
			 entry_at, exit_at, status, source, idempotency_key, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`,
		s.ID, s.SiteID, s.EntryGateID, s.ExitGateID, s.VehicleID, s.BookingID, s.InvitationID,
		s.EntryAt, s.ExitAt, string(s.Status), string(s.Source), s.IdempotencyKey, s.CreatedAt,
	)
	return err
}

func (r *SessionRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.ParkingSession, error) {
	row := r.db.QueryRow(ctx, `
		SELECT s.id, s.site_id, s.entry_gate_id, s.exit_gate_id, s.vehicle_id, v.license_plate, s.booking_id, s.invitation_id,
		       s.entry_at, s.exit_at, s.status, s.source, s.idempotency_key, s.created_at
		FROM parking_sessions s
		JOIN vehicles v ON v.id = s.vehicle_id
		WHERE s.id = $1`, id)
	return scanSession(row)
}

func (r *SessionRepo) GetByIdempotencyKey(ctx context.Context, key string) (*domain.ParkingSession, error) {
	row := r.db.QueryRow(ctx, `
		SELECT s.id, s.site_id, s.entry_gate_id, s.exit_gate_id, s.vehicle_id, v.license_plate, s.booking_id, s.invitation_id,
		       s.entry_at, s.exit_at, s.status, s.source, s.idempotency_key, s.created_at
		FROM parking_sessions s
		JOIN vehicles v ON v.id = s.vehicle_id
		WHERE s.idempotency_key = $1`, key)
	return scanSession(row)
}

func (r *SessionRepo) GetActiveByVehicle(ctx context.Context, vehicleID uuid.UUID) (*domain.ParkingSession, error) {
	row := r.db.QueryRow(ctx, `
		SELECT s.id, s.site_id, s.entry_gate_id, s.exit_gate_id, s.vehicle_id, v.license_plate, s.booking_id, s.invitation_id,
		       s.entry_at, s.exit_at, s.status, s.source, s.idempotency_key, s.created_at
		FROM parking_sessions s
		JOIN vehicles v ON v.id = s.vehicle_id
		WHERE s.vehicle_id = $1 AND s.status = 'active'`, vehicleID)
	s, err := scanSession(row)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, nil
	}
	return s, err
}

func (r *SessionRepo) Update(ctx context.Context, s *domain.ParkingSession) error {
	_, err := r.db.Exec(ctx, `
		UPDATE parking_sessions
		SET exit_gate_id=$1, exit_at=$2, status=$3
		WHERE id=$4`,
		s.ExitGateID, s.ExitAt, string(s.Status), s.ID,
	)
	return err
}

func (r *SessionRepo) List(ctx context.Context, f repository.SessionFilter) ([]*domain.ParkingSession, error) {
	q := `SELECT s.id, s.site_id, s.entry_gate_id, s.exit_gate_id, s.vehicle_id, v.license_plate, s.booking_id, s.invitation_id,
		         s.entry_at, s.exit_at, s.status, s.source, s.idempotency_key, s.created_at
		  FROM parking_sessions s
		  JOIN vehicles v ON v.id = s.vehicle_id
		  WHERE 1=1`
	args := []any{}
	n := 1

	if f.SiteID != nil {
		q += " AND s.site_id = $" + itoa(n)
		args = append(args, *f.SiteID)
		n++
	}
	if f.VehicleID != nil {
		q += " AND s.vehicle_id = $" + itoa(n)
		args = append(args, *f.VehicleID)
		n++
	}
	if f.OwnerID != nil {
		q += " AND s.vehicle_id IN (SELECT id FROM vehicles WHERE owner_id = $" + itoa(n) + ")"
		args = append(args, *f.OwnerID)
		n++
	}
	if f.Status != nil {
		q += " AND s.status = $" + itoa(n)
		args = append(args, string(*f.Status))
		n++
	}
	if f.From != nil {
		q += " AND s.entry_at >= $" + itoa(n)
		args = append(args, *f.From)
		n++
	}
	if f.Until != nil {
		q += " AND s.entry_at <= $" + itoa(n)
		args = append(args, *f.Until)
		n++
	}

	q += " ORDER BY s.entry_at DESC"

	limit := f.Limit
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	q += " LIMIT $" + itoa(n) + " OFFSET $" + itoa(n+1)
	args = append(args, limit, f.Offset)

	rows, err := r.db.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return collectSessions(rows)
}

func (r *SessionRepo) ListStaleSessions(ctx context.Context, olderThan time.Time) ([]*domain.ParkingSession, error) {
	rows, err := r.db.Query(ctx, `
		SELECT s.id, s.site_id, s.entry_gate_id, s.exit_gate_id, s.vehicle_id, v.license_plate, s.booking_id, s.invitation_id,
		       s.entry_at, s.exit_at, s.status, s.source, s.idempotency_key, s.created_at
		FROM parking_sessions s
		JOIN vehicles v ON v.id = s.vehicle_id
		WHERE s.status = 'active' AND s.entry_at < $1
		ORDER BY s.entry_at ASC`, olderThan)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return collectSessions(rows)
}

func (r *SessionRepo) CountActiveBySite(ctx context.Context, siteID uuid.UUID) (int, error) {
	var count int
	err := r.db.QueryRow(ctx,
		`SELECT COUNT(1) FROM parking_sessions WHERE site_id=$1 AND status='active'`,
		siteID,
	).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *SessionRepo) ListActiveDetailedBySite(ctx context.Context, siteID uuid.UUID, limit int) ([]*domain.SiteSlotSession, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}

	rows, err := r.db.Query(ctx, `
		SELECT
			s.id,
			s.vehicle_id,
			v.license_plate,
			s.entry_at,
			s.booking_id,
			s.invitation_id
		FROM parking_sessions s
		JOIN vehicles v ON v.id = s.vehicle_id
		WHERE s.site_id = $1 AND s.status = 'active'
		ORDER BY s.entry_at DESC
		LIMIT $2`,
		siteID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*domain.SiteSlotSession
	for rows.Next() {
		var rec domain.SiteSlotSession
		if err := rows.Scan(
			&rec.SessionID,
			&rec.VehicleID,
			&rec.LicensePlate,
			&rec.EntryAt,
			&rec.BookingID,
			&rec.InvitationID,
		); err != nil {
			return nil, err
		}
		out = append(out, &rec)
	}
	return out, rows.Err()
}

// ── scan helpers ──────────────────────────

func scanSession(row pgx.Row) (*domain.ParkingSession, error) {
	var s domain.ParkingSession
	var status, source string
	err := row.Scan(
		&s.ID, &s.SiteID, &s.EntryGateID, &s.ExitGateID, &s.VehicleID, &s.LicensePlate,
		&s.BookingID, &s.InvitationID,
		&s.EntryAt, &s.ExitAt, &status, &source, &s.IdempotencyKey, &s.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	s.Status = domain.SessionStatus(status)
	s.Source = domain.SessionSource(source)
	return &s, nil
}

func collectSessions(rows pgx.Rows) ([]*domain.ParkingSession, error) {
	out := make([]*domain.ParkingSession, 0)
	for rows.Next() {
		var s domain.ParkingSession
		var status, source string
		if err := rows.Scan(
			&s.ID, &s.SiteID, &s.EntryGateID, &s.ExitGateID, &s.VehicleID, &s.LicensePlate,
			&s.BookingID, &s.InvitationID,
			&s.EntryAt, &s.ExitAt, &status, &source, &s.IdempotencyKey, &s.CreatedAt,
		); err != nil {
			return nil, err
		}
		s.Status = domain.SessionStatus(status)
		s.Source = domain.SessionSource(source)
		out = append(out, &s)
	}
	return out, rows.Err()
}
