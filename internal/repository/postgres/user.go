package postgres

import (
	"context"
	"errors"

	"parking-system/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// ── User ─────────────────────────────────

type UserRepo struct{ db DBTX }

func NewUserRepo(db DBTX) *UserRepo { return &UserRepo{db: db} }

func (r *UserRepo) Create(ctx context.Context, u *domain.User) error {
	_, err := r.db.Exec(ctx,
		"INSERT INTO users (id,name,email,role,password_hash,created_at) VALUES ($1,$2,$3,$4,$5,$6)",
		u.ID, u.Name, u.Email, string(u.Role), u.PasswordHash, u.CreatedAt,
	)
	return err
}

func (r *UserRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	row := r.db.QueryRow(ctx,
		"SELECT id,name,email,role,password_hash,created_at FROM users WHERE id=$1", id)
	return scanUser(row)
}

func (r *UserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	row := r.db.QueryRow(ctx,
		"SELECT id,name,email,role,password_hash,created_at FROM users WHERE email=$1", email)
	return scanUser(row)
}

func (r *UserRepo) List(ctx context.Context) ([]*domain.User, error) {
	rows, err := r.db.Query(ctx,
		"SELECT id,name,email,role,password_hash,created_at FROM users ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*domain.User
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// ── Site ─────────────────────────────────

type SiteRepo struct{ db DBTX }

func NewSiteRepo(db DBTX) *SiteRepo { return &SiteRepo{db: db} }

func (r *SiteRepo) Create(ctx context.Context, s *domain.Site) error {
	_, err := r.db.Exec(ctx,
		"INSERT INTO sites (id,name,description,total_slots,created_at) VALUES ($1,$2,$3,$4,$5)",
		s.ID, s.Name, s.Description, s.TotalSlots, s.CreatedAt,
	)
	return err
}

func (r *SiteRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Site, error) {
	row := r.db.QueryRow(ctx,
		"SELECT id,name,description,total_slots,created_at FROM sites WHERE id=$1", id)
	var s domain.Site
	err := row.Scan(&s.ID, &s.Name, &s.Description, &s.TotalSlots, &s.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return &s, err
}

func (r *SiteRepo) List(ctx context.Context) ([]*domain.Site, error) {
	rows, err := r.db.Query(ctx, "SELECT id,name,description,total_slots,created_at FROM sites ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*domain.Site
	for rows.Next() {
		var s domain.Site
		if err := rows.Scan(&s.ID, &s.Name, &s.Description, &s.TotalSlots, &s.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &s)
	}
	return out, rows.Err()
}

func (r *SiteRepo) ListByIDs(ctx context.Context, ids []uuid.UUID) ([]*domain.Site, error) {
	if len(ids) == 0 {
		return []*domain.Site{}, nil
	}
	rows, err := r.db.Query(ctx, `
		SELECT id,name,description,total_slots,created_at
		FROM sites
		WHERE id = ANY($1)
		ORDER BY name`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*domain.Site
	for rows.Next() {
		var s domain.Site
		if err := rows.Scan(&s.ID, &s.Name, &s.Description, &s.TotalSlots, &s.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &s)
	}
	return out, rows.Err()
}

func (r *SiteRepo) UpdateTotalSlots(ctx context.Context, id uuid.UUID, totalSlots int) error {
	_, err := r.db.Exec(ctx, `UPDATE sites SET total_slots=$1 WHERE id=$2`, totalSlots, id)
	return err
}

func (r *SiteRepo) GetUnifiConfig(ctx context.Context, siteID uuid.UUID) (*domain.SiteUnifiConfig, error) {
	row := r.db.QueryRow(ctx, `
		SELECT id, unifi_url, unifi_api_token, unifi_api_base_url, unifi_ws_url, unifi_unlock_url_template
		FROM sites
		WHERE id=$1`, siteID)

	var cfg domain.SiteUnifiConfig
	if err := row.Scan(
		&cfg.SiteID,
		&cfg.UnifiURL,
		&cfg.UnifiAPIToken,
		&cfg.UnifiAPIBaseURL,
		&cfg.UnifiWSURL,
		&cfg.UnifiUnlockURLTemplate,
	); errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	} else if err != nil {
		return nil, err
	}

	return &cfg, nil
}

func (r *SiteRepo) UpsertUnifiConfig(ctx context.Context, cfg *domain.SiteUnifiConfig) error {
	if cfg == nil {
		return nil
	}

	_, err := r.db.Exec(ctx, `
		UPDATE sites
		SET unifi_url=$1,
		    unifi_api_token=$2,
		    unifi_api_base_url=$3,
		    unifi_ws_url=$4,
		    unifi_unlock_url_template=$5
		WHERE id=$6`,
		cfg.UnifiURL,
		cfg.UnifiAPIToken,
		cfg.UnifiAPIBaseURL,
		cfg.UnifiWSURL,
		cfg.UnifiUnlockURLTemplate,
		cfg.SiteID,
	)
	return err
}

// ── Vehicle ──────────────────────────────

type VehicleRepo struct{ db DBTX }

func NewVehicleRepo(db DBTX) *VehicleRepo { return &VehicleRepo{db: db} }

func (r *VehicleRepo) Create(ctx context.Context, v *domain.Vehicle) error {
	_, err := r.db.Exec(ctx,
		"INSERT INTO vehicles (id,license_plate,owner_id,created_at) VALUES ($1,$2,$3,$4)",
		v.ID, v.LicensePlate, v.OwnerID, v.CreatedAt,
	)
	return err
}

func (r *VehicleRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Vehicle, error) {
	row := r.db.QueryRow(ctx,
		"SELECT id,license_plate,owner_id,created_at FROM vehicles WHERE id=$1", id)
	return scanVehicle(row)
}

func (r *VehicleRepo) GetByPlate(ctx context.Context, plate string) (*domain.Vehicle, error) {
	row := r.db.QueryRow(ctx,
		"SELECT id,license_plate,owner_id,created_at FROM vehicles WHERE license_plate=$1", plate)
	return scanVehicle(row)
}

func (r *VehicleRepo) ListByOwner(ctx context.Context, ownerID uuid.UUID) ([]*domain.Vehicle, error) {
	rows, err := r.db.Query(ctx,
		"SELECT id,license_plate,owner_id,created_at FROM vehicles WHERE owner_id=$1 ORDER BY created_at DESC", ownerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]*domain.Vehicle, 0)
	for rows.Next() {
		v, err := scanVehicle(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (r *VehicleRepo) Upsert(ctx context.Context, plate string, ownerID *uuid.UUID) (*domain.Vehicle, error) {
	row := r.db.QueryRow(ctx, `
		INSERT INTO vehicles (id,license_plate,owner_id,created_at)
		VALUES (gen_random_uuid(),$1,$2,NOW())
		ON CONFLICT (license_plate) DO UPDATE
			SET owner_id = COALESCE(EXCLUDED.owner_id, vehicles.owner_id)
		RETURNING id,license_plate,owner_id,created_at`, plate, ownerID)
	return scanVehicle(row)
}

func (r *VehicleRepo) UpdateLicensePlate(ctx context.Context, id uuid.UUID, plate string) (*domain.Vehicle, error) {
	row := r.db.QueryRow(ctx, `
		UPDATE vehicles
		SET license_plate = $1
		WHERE id = $2
		RETURNING id,license_plate,owner_id,created_at`,
		plate, id,
	)
	return scanVehicle(row)
}

// ── scan helpers ──────────────────────────

// bookingScanner abstracts pgx.Row and pgx.Rows so scan helpers can be reused.
type bookingScanner interface {
	Scan(dest ...any) error
}

func scanUser(s bookingScanner) (*domain.User, error) {
	var u domain.User
	var role string
	err := s.Scan(&u.ID, &u.Name, &u.Email, &role, &u.PasswordHash, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	u.Role = domain.UserRole(role)
	return &u, nil
}

func scanVehicle(s bookingScanner) (*domain.Vehicle, error) {
	var v domain.Vehicle
	err := s.Scan(&v.ID, &v.LicensePlate, &v.OwnerID, &v.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return &v, err
}
