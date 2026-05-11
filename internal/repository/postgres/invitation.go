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

type InvitationRepo struct{ db DBTX }

func NewInvitationRepo(db DBTX) *InvitationRepo { return &InvitationRepo{db: db} }

func (r *InvitationRepo) Create(ctx context.Context, inv *domain.Invitation) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO invitations
			(id, site_id, inviter_id, visitor_name, visitor_email, license_plate,
			 valid_from, valid_until, token, status, created_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
		inv.ID, inv.SiteID, inv.InviterID, inv.VisitorName, inv.VisitorEmail,
		inv.LicensePlate, inv.ValidFrom, inv.ValidUntil, inv.Token, string(inv.Status), inv.CreatedAt,
	)
	return err
}

func (r *InvitationRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Invitation, error) {
	row := r.db.QueryRow(ctx, `
		SELECT id, site_id, inviter_id, visitor_name, visitor_email, license_plate,
		       valid_from, valid_until, token, status, created_at
		FROM invitations WHERE id = $1`, id)
	return scanInvitation(row)
}

func (r *InvitationRepo) GetByToken(ctx context.Context, token string) (*domain.Invitation, error) {
	row := r.db.QueryRow(ctx, `
		SELECT id, site_id, inviter_id, visitor_name, visitor_email, license_plate,
		       valid_from, valid_until, token, status, created_at
		FROM invitations WHERE token = $1`, token)
	return scanInvitation(row)
}

func (r *InvitationRepo) FindValidByPlate(ctx context.Context, siteID *uuid.UUID, plate string, at time.Time) (*domain.Invitation, error) {
	var row pgx.Row
	if siteID != nil {
		row = r.db.QueryRow(ctx, `
			SELECT id, site_id, inviter_id, visitor_name, visitor_email, license_plate,
			       valid_from, valid_until, token, status, created_at
			FROM invitations
			WHERE site_id = $1
			  AND license_plate = $2
			  AND status IN ('pending','accepted')
			  AND valid_from <= $3
			  AND valid_until > $3
			ORDER BY valid_from DESC LIMIT 1`, *siteID, plate, at)
	} else {
		row = r.db.QueryRow(ctx, `
			SELECT id, site_id, inviter_id, visitor_name, visitor_email, license_plate,
			       valid_from, valid_until, token, status, created_at
			FROM invitations
			WHERE license_plate = $1
			  AND status IN ('pending','accepted')
			  AND valid_from <= $2
			  AND valid_until > $2
			ORDER BY valid_from DESC LIMIT 1`, plate, at)
	}
	inv, err := scanInvitation(row)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, nil
	}
	return inv, err
}

func (r *InvitationRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.InvitationStatus) error {
	_, err := r.db.Exec(ctx, `UPDATE invitations SET status=$1 WHERE id=$2`, string(status), id)
	return err
}

func (r *InvitationRepo) List(ctx context.Context, f repository.InvitationFilter) ([]*domain.Invitation, error) {
	q := `SELECT id, site_id, inviter_id, visitor_name, visitor_email, license_plate,
		         valid_from, valid_until, token, status, created_at
		  FROM invitations WHERE 1=1`
	args := []any{}
	n := 1

	if f.SiteID != nil {
		q += " AND site_id = $" + itoa(n)
		args = append(args, *f.SiteID)
		n++
	}
	if f.OwnedByActor && f.InviterID != nil && f.VisitorEmail != nil {
		q += " AND (inviter_id = $" + itoa(n) + " OR LOWER(visitor_email) = LOWER($" + itoa(n+1) + "))"
		args = append(args, *f.InviterID, *f.VisitorEmail)
		n += 2
	} else {
		if f.InviterID != nil {
			q += " AND inviter_id = $" + itoa(n)
			args = append(args, *f.InviterID)
			n++
		}
		if f.VisitorEmail != nil {
			q += " AND LOWER(visitor_email) = LOWER($" + itoa(n) + ")"
			args = append(args, *f.VisitorEmail)
			n++
		}
	}
	if f.Status != nil {
		q += " AND status = $" + itoa(n)
		args = append(args, string(*f.Status))
		n++
	}

	q += " ORDER BY created_at DESC"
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
	out := make([]*domain.Invitation, 0)
	defer rows.Close()

	for rows.Next() {
		inv, err := scanInvitation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, inv)
	}
	return out, rows.Err()
}

// ── scan helpers ──────────────────────────

func scanInvitation(s bookingScanner) (*domain.Invitation, error) {
	var inv domain.Invitation
	var status string
	err := s.Scan(
		&inv.ID, &inv.SiteID, &inv.InviterID, &inv.VisitorName, &inv.VisitorEmail,
		&inv.LicensePlate, &inv.ValidFrom, &inv.ValidUntil, &inv.Token, &status, &inv.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	inv.Status = domain.InvitationStatus(status)
	return &inv, nil
}
