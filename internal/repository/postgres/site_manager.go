package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SiteManagerRepository implements repository.SiteManagerRepository.
type SiteManagerRepository struct {
	pool *pgxpool.Pool
}

// NewSiteManagerRepository creates a new SiteManagerRepository.
func NewSiteManagerRepository(pool *pgxpool.Pool) *SiteManagerRepository {
	return &SiteManagerRepository{pool: pool}
}

// Grant assigns site manager role to a user for a site.
func (r *SiteManagerRepository) Grant(ctx context.Context, userID, siteID uuid.UUID) error {
	_, err := r.pool.Exec(
		ctx,
		`INSERT INTO site_managers (user_id, site_id) VALUES ($1, $2)
		 ON CONFLICT DO NOTHING`,
		userID, siteID,
	)
	return err
}

// Revoke removes site manager role from a user for a site.
func (r *SiteManagerRepository) Revoke(ctx context.Context, userID, siteID uuid.UUID) error {
	_, err := r.pool.Exec(
		ctx,
		`DELETE FROM site_managers WHERE user_id = $1 AND site_id = $2`,
		userID, siteID,
	)
	return err
}

// CheckByUserAndSite returns true if userID is a site manager for siteID.
func (r *SiteManagerRepository) CheckByUserAndSite(ctx context.Context, userID, siteID uuid.UUID) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(
		ctx,
		`SELECT EXISTS(SELECT 1 FROM site_managers WHERE user_id = $1 AND site_id = $2)`,
		userID, siteID,
	).Scan(&exists)
	return exists, err
}

// ListSiteIDsByManager returns all sites where userID is a site manager.
func (r *SiteManagerRepository) ListSiteIDsByManager(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := r.pool.Query(
		ctx,
		`SELECT site_id FROM site_managers WHERE user_id = $1 ORDER BY created_at`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var siteIDs []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		siteIDs = append(siteIDs, id)
	}
	return siteIDs, rows.Err()
}

// ListManagerIDsBySite returns all users who are site managers for siteID.
func (r *SiteManagerRepository) ListManagerIDsBySite(ctx context.Context, siteID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := r.pool.Query(
		ctx,
		`SELECT user_id FROM site_managers WHERE site_id = $1 ORDER BY created_at`,
		siteID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var userIDs []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		userIDs = append(userIDs, id)
	}
	return userIDs, rows.Err()
}
