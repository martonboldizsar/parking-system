package postgres

import (
	"context"

	"github.com/google/uuid"
)

type SiteAuthorizationRepo struct{ db DBTX }

func NewSiteAuthorizationRepo(db DBTX) *SiteAuthorizationRepo {
	return &SiteAuthorizationRepo{db: db}
}

func (r *SiteAuthorizationRepo) Grant(ctx context.Context, userID, siteID uuid.UUID) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO site_authorizations (user_id, site_id)
		VALUES ($1, $2)
		ON CONFLICT (user_id, site_id) DO NOTHING`, userID, siteID)
	return err
}

func (r *SiteAuthorizationRepo) Revoke(ctx context.Context, userID, siteID uuid.UUID) error {
	_, err := r.db.Exec(ctx,
		`DELETE FROM site_authorizations WHERE user_id=$1 AND site_id=$2`,
		userID, siteID,
	)
	return err
}

func (r *SiteAuthorizationRepo) IsAuthorized(ctx context.Context, userID, siteID uuid.UUID) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM site_authorizations WHERE user_id=$1 AND site_id=$2
		)`, userID, siteID).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists, nil
}

func (r *SiteAuthorizationRepo) ListSiteIDsByUser(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := r.db.Query(ctx,
		`SELECT site_id FROM site_authorizations WHERE user_id=$1 ORDER BY site_id`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

func (r *SiteAuthorizationRepo) ListUserIDsBySite(ctx context.Context, siteID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := r.db.Query(ctx,
		`SELECT user_id FROM site_authorizations WHERE site_id=$1 ORDER BY user_id`,
		siteID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}
