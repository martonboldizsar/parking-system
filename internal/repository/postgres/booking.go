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

type BookingRepo struct{ db DBTX }

func NewBookingRepo(db DBTX) *BookingRepo { return &BookingRepo{db: db} }

func (r *BookingRepo) Create(ctx context.Context, b *domain.Booking) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO bookings
			(id, site_id, vehicle_id, spot_label, start_at, end_at, status, invitation_id, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		b.ID, b.SiteID, b.VehicleID, b.SpotLabel,
		b.StartAt, b.EndAt, string(b.Status), b.InvitationID, b.CreatedAt,
	)
	return err
}

func (r *BookingRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Booking, error) {
	row := r.db.QueryRow(ctx, `
		SELECT b.id, b.site_id, b.vehicle_id, v.license_plate, b.spot_label, b.start_at, b.end_at, b.status, b.invitation_id, b.created_at
		FROM bookings b
		JOIN vehicles v ON v.id = b.vehicle_id
		WHERE b.id = $1`, id)
	return scanBooking(row)
}

func (r *BookingRepo) HasOverlap(ctx context.Context, vehicleID uuid.UUID, start, end time.Time, excludeID *uuid.UUID) (bool, error) {
	q := `
		SELECT COUNT(1) FROM bookings
		WHERE vehicle_id = $1
		  AND status = 'confirmed'
		  AND tstzrange(start_at, end_at, '[)') && tstzrange($2, $3, '[)')`
	args := []any{vehicleID, start, end}
	if excludeID != nil {
		q += " AND id != $4"
		args = append(args, *excludeID)
	}
	var count int
	if err := r.db.QueryRow(ctx, q, args...).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *BookingRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.BookingStatus) error {
	_, err := r.db.Exec(ctx, `UPDATE bookings SET status=$1 WHERE id=$2`, string(status), id)
	return err
}

func (r *BookingRepo) List(ctx context.Context, f repository.BookingFilter) ([]*domain.Booking, error) {
	q := `SELECT b.id, b.site_id, b.vehicle_id, v.license_plate, b.spot_label, b.start_at, b.end_at, b.status, b.invitation_id, b.created_at
		  FROM bookings b
		  JOIN vehicles v ON v.id = b.vehicle_id
		  WHERE 1=1`
	args := []any{}
	n := 1

	if f.SiteID != nil {
		q += " AND b.site_id = $" + itoa(n)
		args = append(args, *f.SiteID)
		n++
	}
	if f.VehicleID != nil {
		q += " AND b.vehicle_id = $" + itoa(n)
		args = append(args, *f.VehicleID)
		n++
	}
	if f.OwnerID != nil {
		q += " AND b.vehicle_id IN (SELECT id FROM vehicles WHERE owner_id = $" + itoa(n) + ")"
		args = append(args, *f.OwnerID)
		n++
	}
	if f.Status != nil {
		q += " AND b.status = $" + itoa(n)
		args = append(args, string(*f.Status))
		n++
	}
	if f.From != nil {
		q += " AND b.start_at >= $" + itoa(n)
		args = append(args, *f.From)
		n++
	}
	if f.Until != nil {
		q += " AND b.end_at <= $" + itoa(n)
		args = append(args, *f.Until)
		n++
	}

	q += " ORDER BY b.start_at DESC"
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

	out := make([]*domain.Booking, 0)
	for rows.Next() {
		b, err := scanBooking(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (r *BookingRepo) FindActiveForVehicle(ctx context.Context, vehicleID uuid.UUID, at time.Time) (*domain.Booking, error) {
	row := r.db.QueryRow(ctx, `
		SELECT b.id, b.site_id, b.vehicle_id, v.license_plate, b.spot_label, b.start_at, b.end_at, b.status, b.invitation_id, b.created_at
		FROM bookings b
		JOIN vehicles v ON v.id = b.vehicle_id
		WHERE b.vehicle_id = $1 AND b.status = 'confirmed'
		  AND b.start_at <= $2 AND b.end_at > $2
		ORDER BY b.start_at
		LIMIT 1`, vehicleID, at)
	b, err := scanBooking(row)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, nil
	}
	return b, err
}

func (r *BookingRepo) ListExpiredConfirmed(ctx context.Context, before time.Time) ([]*domain.Booking, error) {
	rows, err := r.db.Query(ctx, `
		SELECT b.id, b.site_id, b.vehicle_id, v.license_plate, b.spot_label, b.start_at, b.end_at, b.status, b.invitation_id, b.created_at
		FROM bookings b
		JOIN vehicles v ON v.id = b.vehicle_id
		WHERE b.status = 'confirmed' AND b.end_at < $1
		ORDER BY b.end_at`, before)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*domain.Booking, 0)
	for rows.Next() {
		b, err := scanBooking(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (r *BookingRepo) CountConfirmedOverlappingSite(ctx context.Context, siteID uuid.UUID, start, end time.Time) (int, error) {
	var count int
	err := r.db.QueryRow(ctx, `
		SELECT COUNT(1)
		FROM bookings
		WHERE site_id = $1
		  AND status = 'confirmed'
		  AND tstzrange(start_at, end_at, '[)') && tstzrange($2, $3, '[)')`,
		siteID, start, end,
	).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (r *BookingRepo) ListDetailedBySiteWindow(ctx context.Context, siteID uuid.UUID, from, until time.Time, limit int) ([]*domain.SiteSlotBooking, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}

	rows, err := r.db.Query(ctx, `
		SELECT
			b.id,
			b.vehicle_id,
			v.license_plate,
			v.owner_id,
			COALESCE(u.name, ''),
			b.spot_label,
			b.start_at,
			b.end_at,
			b.status,
			b.invitation_id
		FROM bookings b
		JOIN vehicles v ON v.id = b.vehicle_id
		LEFT JOIN users u ON u.id = v.owner_id
		WHERE b.site_id = $1
		  AND b.end_at > $2
		  AND b.start_at < $3
		ORDER BY b.start_at ASC
		LIMIT $4`,
		siteID, from, until, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*domain.SiteSlotBooking
	for rows.Next() {
		var rec domain.SiteSlotBooking
		var status string
		if err := rows.Scan(
			&rec.BookingID,
			&rec.VehicleID,
			&rec.LicensePlate,
			&rec.UserID,
			&rec.UserName,
			&rec.SpotLabel,
			&rec.StartAt,
			&rec.EndAt,
			&status,
			&rec.InvitationID,
		); err != nil {
			return nil, err
		}
		rec.Status = domain.BookingStatus(status)
		out = append(out, &rec)
	}
	return out, rows.Err()
}

// ── scan helpers ──────────────────────────

func scanBooking(s bookingScanner) (*domain.Booking, error) {
	var b domain.Booking
	var status string
	err := s.Scan(
		&b.ID, &b.SiteID, &b.VehicleID, &b.LicensePlate, &b.SpotLabel,
		&b.StartAt, &b.EndAt, &status, &b.InvitationID, &b.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	b.Status = domain.BookingStatus(status)
	return &b, nil
}
