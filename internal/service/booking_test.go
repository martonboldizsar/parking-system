package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"parking-system/internal/domain"
	"parking-system/internal/repository"

	"github.com/google/uuid"
)

type testBookingRepo struct {
	createFn                         func(ctx context.Context, b *domain.Booking) error
	hasOverlapFn                     func(ctx context.Context, vehicleID uuid.UUID, start, end time.Time, excludeID *uuid.UUID) (bool, error)
	countConfirmedOverlappingSiteFn  func(ctx context.Context, siteID uuid.UUID, start, end time.Time) (int, error)
	getByIDFn                        func(ctx context.Context, id uuid.UUID) (*domain.Booking, error)
	updateStatusFn                   func(ctx context.Context, id uuid.UUID, status domain.BookingStatus) error
	listFn                           func(ctx context.Context, f repository.BookingFilter) ([]*domain.Booking, error)
	findActiveForVehicleFn           func(ctx context.Context, vehicleID uuid.UUID, at time.Time) (*domain.Booking, error)
	listExpiredConfirmedFn           func(ctx context.Context, before time.Time) ([]*domain.Booking, error)
	listDetailedBySiteWindowFn       func(ctx context.Context, siteID uuid.UUID, from, until time.Time, limit int) ([]*domain.SiteSlotBooking, error)
}

func (m *testBookingRepo) Create(ctx context.Context, b *domain.Booking) error {
	if m.createFn != nil {
		return m.createFn(ctx, b)
	}
	return nil
}

func (m *testBookingRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Booking, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, id)
	}
	return nil, domain.ErrNotFound
}

func (m *testBookingRepo) HasOverlap(ctx context.Context, vehicleID uuid.UUID, start, end time.Time, excludeID *uuid.UUID) (bool, error) {
	if m.hasOverlapFn != nil {
		return m.hasOverlapFn(ctx, vehicleID, start, end, excludeID)
	}
	return false, nil
}

func (m *testBookingRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.BookingStatus) error {
	if m.updateStatusFn != nil {
		return m.updateStatusFn(ctx, id, status)
	}
	return nil
}

func (m *testBookingRepo) List(ctx context.Context, f repository.BookingFilter) ([]*domain.Booking, error) {
	if m.listFn != nil {
		return m.listFn(ctx, f)
	}
	return nil, nil
}

func (m *testBookingRepo) FindActiveForVehicle(ctx context.Context, vehicleID uuid.UUID, at time.Time) (*domain.Booking, error) {
	if m.findActiveForVehicleFn != nil {
		return m.findActiveForVehicleFn(ctx, vehicleID, at)
	}
	return nil, nil
}

func (m *testBookingRepo) ListExpiredConfirmed(ctx context.Context, before time.Time) ([]*domain.Booking, error) {
	if m.listExpiredConfirmedFn != nil {
		return m.listExpiredConfirmedFn(ctx, before)
	}
	return nil, nil
}

func (m *testBookingRepo) CountConfirmedOverlappingSite(ctx context.Context, siteID uuid.UUID, start, end time.Time) (int, error) {
	if m.countConfirmedOverlappingSiteFn != nil {
		return m.countConfirmedOverlappingSiteFn(ctx, siteID, start, end)
	}
	return 0, nil
}

func (m *testBookingRepo) ListDetailedBySiteWindow(ctx context.Context, siteID uuid.UUID, from, until time.Time, limit int) ([]*domain.SiteSlotBooking, error) {
	if m.listDetailedBySiteWindowFn != nil {
		return m.listDetailedBySiteWindowFn(ctx, siteID, from, until, limit)
	}
	return nil, nil
}

type testVehicleRepo struct {
	upsertFn func(ctx context.Context, plate string, ownerID *uuid.UUID) (*domain.Vehicle, error)
}

func (m *testVehicleRepo) Create(ctx context.Context, v *domain.Vehicle) error { return nil }
func (m *testVehicleRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Vehicle, error) {
	return nil, domain.ErrNotFound
}
func (m *testVehicleRepo) GetByPlate(ctx context.Context, plate string) (*domain.Vehicle, error) {
	return nil, domain.ErrNotFound
}
func (m *testVehicleRepo) ListByOwner(ctx context.Context, ownerID uuid.UUID) ([]*domain.Vehicle, error) {
	return nil, nil
}
func (m *testVehicleRepo) Upsert(ctx context.Context, plate string, ownerID *uuid.UUID) (*domain.Vehicle, error) {
	if m.upsertFn != nil {
		return m.upsertFn(ctx, plate, ownerID)
	}
	return nil, errors.New("unexpected call to Upsert")
}
func (m *testVehicleRepo) UpdateLicensePlate(ctx context.Context, id uuid.UUID, plate string) (*domain.Vehicle, error) {
	return nil, errors.New("unexpected call to UpdateLicensePlate")
}

type testSiteRepo struct {
	getByIDFn func(ctx context.Context, id uuid.UUID) (*domain.Site, error)
}

func (m *testSiteRepo) Create(ctx context.Context, s *domain.Site) error { return nil }
func (m *testSiteRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Site, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, id)
	}
	return nil, domain.ErrNotFound
}
func (m *testSiteRepo) List(ctx context.Context) ([]*domain.Site, error) { return nil, nil }
func (m *testSiteRepo) ListByIDs(ctx context.Context, ids []uuid.UUID) ([]*domain.Site, error) {
	return nil, nil
}
func (m *testSiteRepo) UpdateTotalSlots(ctx context.Context, id uuid.UUID, totalSlots int) error {
	return nil
}
func (m *testSiteRepo) GetUnifiConfig(ctx context.Context, siteID uuid.UUID) (*domain.SiteUnifiConfig, error) {
	return &domain.SiteUnifiConfig{SiteID: siteID}, nil
}
func (m *testSiteRepo) UpsertUnifiConfig(ctx context.Context, cfg *domain.SiteUnifiConfig) error {
	return nil
}

type testSiteAuthorizationRepo struct {
	isAuthorizedFn      func(ctx context.Context, userID, siteID uuid.UUID) (bool, error)
	listSiteIDsByUserFn func(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error)
	listUserIDsBySiteFn func(ctx context.Context, siteID uuid.UUID) ([]uuid.UUID, error)
}

func (m *testSiteAuthorizationRepo) Grant(ctx context.Context, userID, siteID uuid.UUID) error { return nil }
func (m *testSiteAuthorizationRepo) Revoke(ctx context.Context, userID, siteID uuid.UUID) error { return nil }
func (m *testSiteAuthorizationRepo) IsAuthorized(ctx context.Context, userID, siteID uuid.UUID) (bool, error) {
	if m.isAuthorizedFn != nil {
		return m.isAuthorizedFn(ctx, userID, siteID)
	}
	return false, nil
}
func (m *testSiteAuthorizationRepo) ListSiteIDsByUser(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error) {
	if m.listSiteIDsByUserFn != nil {
		return m.listSiteIDsByUserFn(ctx, userID)
	}
	return nil, nil
}
func (m *testSiteAuthorizationRepo) ListUserIDsBySite(ctx context.Context, siteID uuid.UUID) ([]uuid.UUID, error) {
	if m.listUserIDsBySiteFn != nil {
		return m.listUserIDsBySiteFn(ctx, siteID)
	}
	return nil, nil
}

type testSiteManagerRepo struct {
	checkByUserAndSiteFn func(ctx context.Context, userID, siteID uuid.UUID) (bool, error)
}

func (m *testSiteManagerRepo) Grant(ctx context.Context, userID, siteID uuid.UUID) error { return nil }
func (m *testSiteManagerRepo) Revoke(ctx context.Context, userID, siteID uuid.UUID) error { return nil }
func (m *testSiteManagerRepo) CheckByUserAndSite(ctx context.Context, userID, siteID uuid.UUID) (bool, error) {
	if m.checkByUserAndSiteFn != nil {
		return m.checkByUserAndSiteFn(ctx, userID, siteID)
	}
	return false, nil
}
func (m *testSiteManagerRepo) ListSiteIDsByManager(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error) {
	return nil, nil
}
func (m *testSiteManagerRepo) ListManagerIDsBySite(ctx context.Context, siteID uuid.UUID) ([]uuid.UUID, error) {
	return nil, nil
}

type testAuditService struct{}

func (a *testAuditService) Append(ctx context.Context, e *domain.AuditEvent) error { return nil }
func (a *testAuditService) List(ctx context.Context, f repository.AuditFilter) ([]*domain.AuditEvent, error) {
	return nil, nil
}

func TestCreateBookingRejectsUnauthorizedActor(t *testing.T) {
	svc := NewBookingService(
		&testBookingRepo{},
		&testVehicleRepo{},
		&testSiteRepo{},
		&testSiteAuthorizationRepo{},
		&testSiteManagerRepo{},
		&testAuditService{},
	)

	now := time.Now().UTC()
	_, err := svc.CreateBooking(context.Background(), CreateBookingRequest{
		ActorID:   uuid.Nil,
		ActorRole: domain.RoleOperator,
		SiteID:    uuid.New(),
		VehicleID: uuid.New(),
		StartAt:   now,
		EndAt:     now.Add(30 * time.Minute),
	})
	if !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("expected unauthorized, got %v", err)
	}
}

func TestCreateBookingRejectsUnauthorizedSiteAccess(t *testing.T) {
	svc := NewBookingService(
		&testBookingRepo{},
		&testVehicleRepo{},
		&testSiteRepo{},
		&testSiteAuthorizationRepo{
			isAuthorizedFn: func(ctx context.Context, userID, siteID uuid.UUID) (bool, error) {
				return false, nil
			},
		},
		&testSiteManagerRepo{},
		&testAuditService{},
	)

	now := time.Now().UTC()
	_, err := svc.CreateBooking(context.Background(), CreateBookingRequest{
		ActorID:   uuid.New(),
		ActorRole: domain.RoleOperator,
		SiteID:    uuid.New(),
		VehicleID: uuid.New(),
		StartAt:   now,
		EndAt:     now.Add(30 * time.Minute),
	})
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected forbidden, got %v", err)
	}
}

func TestCreateBookingRejectsWhenSiteCapacityIsFull(t *testing.T) {
	siteID := uuid.New()
	svc := NewBookingService(
		&testBookingRepo{
			countConfirmedOverlappingSiteFn: func(ctx context.Context, inSiteID uuid.UUID, start, end time.Time) (int, error) {
				if inSiteID != siteID {
					t.Fatalf("unexpected site id: %v", inSiteID)
				}
				return 3, nil
			},
		},
		&testVehicleRepo{},
		&testSiteRepo{
			getByIDFn: func(ctx context.Context, id uuid.UUID) (*domain.Site, error) {
				return &domain.Site{ID: id, TotalSlots: 3}, nil
			},
		},
		&testSiteAuthorizationRepo{
			isAuthorizedFn: func(ctx context.Context, userID, inSiteID uuid.UUID) (bool, error) {
				return true, nil
			},
		},
		&testSiteManagerRepo{},
		&testAuditService{},
	)

	now := time.Now().UTC()
	_, err := svc.CreateBooking(context.Background(), CreateBookingRequest{
		ActorID:   uuid.New(),
		ActorRole: domain.RoleAdmin,
		SiteID:    siteID,
		VehicleID: uuid.New(),
		StartAt:   now,
		EndAt:     now.Add(time.Hour),
	})
	if !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected conflict, got %v", err)
	}
}

func TestCreateBookingWithLicensePlateSucceeds(t *testing.T) {
	siteID := uuid.New()
	vehicleID := uuid.New()
	var created *domain.Booking

	svc := NewBookingService(
		&testBookingRepo{
			countConfirmedOverlappingSiteFn: func(ctx context.Context, inSiteID uuid.UUID, start, end time.Time) (int, error) {
				return 1, nil
			},
			hasOverlapFn: func(ctx context.Context, inVehicleID uuid.UUID, start, end time.Time, excludeID *uuid.UUID) (bool, error) {
				if inVehicleID != vehicleID {
					t.Fatalf("expected vehicle id %v, got %v", vehicleID, inVehicleID)
				}
				return false, nil
			},
			createFn: func(ctx context.Context, b *domain.Booking) error {
				created = b
				return nil
			},
		},
		&testVehicleRepo{
			upsertFn: func(ctx context.Context, plate string, ownerID *uuid.UUID) (*domain.Vehicle, error) {
				if plate != "ABC-123" {
					t.Fatalf("expected plate ABC-123, got %s", plate)
				}
				return &domain.Vehicle{ID: vehicleID, LicensePlate: plate, OwnerID: ownerID}, nil
			},
		},
		&testSiteRepo{
			getByIDFn: func(ctx context.Context, id uuid.UUID) (*domain.Site, error) {
				return &domain.Site{ID: id, TotalSlots: 10}, nil
			},
		},
		&testSiteAuthorizationRepo{
			isAuthorizedFn: func(ctx context.Context, userID, inSiteID uuid.UUID) (bool, error) {
				return true, nil
			},
		},
		&testSiteManagerRepo{},
		&testAuditService{},
	)

	now := time.Now().UTC()
	booking, err := svc.CreateBooking(context.Background(), CreateBookingRequest{
		ActorID:      uuid.New(),
		ActorRole:    domain.RoleAdmin,
		SiteID:       siteID,
		LicensePlate: "ABC-123",
		SpotLabel:    "A-12",
		StartAt:      now,
		EndAt:        now.Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if booking == nil {
		t.Fatal("expected booking, got nil")
	}
	if created == nil {
		t.Fatal("expected booking to be persisted")
	}
	if booking.VehicleID != vehicleID {
		t.Fatalf("expected vehicle id %v, got %v", vehicleID, booking.VehicleID)
	}
}

func TestCreateBookingRejectsVisitor(t *testing.T) {
	svc := NewBookingService(
		&testBookingRepo{},
		&testVehicleRepo{},
		&testSiteRepo{},
		&testSiteAuthorizationRepo{},
		&testSiteManagerRepo{},
		&testAuditService{},
	)

	now := time.Now().UTC()
	_, err := svc.CreateBooking(context.Background(), CreateBookingRequest{
		ActorID:   uuid.New(),
		ActorRole: domain.RoleVisitor,
		SiteID:    uuid.New(),
		VehicleID: uuid.New(),
		StartAt:   now,
		EndAt:     now.Add(30 * time.Minute),
	})
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected forbidden, got %v", err)
	}
}

func TestCreateBookingRejectsOperator(t *testing.T) {
	svc := NewBookingService(
		&testBookingRepo{},
		&testVehicleRepo{},
		&testSiteRepo{},
		&testSiteAuthorizationRepo{},
		&testSiteManagerRepo{},
		&testAuditService{},
	)

	now := time.Now().UTC()
	_, err := svc.CreateBooking(context.Background(), CreateBookingRequest{
		ActorID:   uuid.New(),
		ActorRole: domain.RoleOperator,
		SiteID:    uuid.New(),
		VehicleID: uuid.New(),
		StartAt:   now,
		EndAt:     now.Add(30 * time.Minute),
	})
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected forbidden, got %v", err)
	}
}

func TestCreateBookingAllowsSiteManagerForOwnSite(t *testing.T) {
	siteID := uuid.New()
	managerID := uuid.New()
	vehicleID := uuid.New()
	var created *domain.Booking

	svc := NewBookingService(
		&testBookingRepo{
			countConfirmedOverlappingSiteFn: func(ctx context.Context, inSiteID uuid.UUID, start, end time.Time) (int, error) {
				return 0, nil
			},
			hasOverlapFn: func(ctx context.Context, inVehicleID uuid.UUID, start, end time.Time, excludeID *uuid.UUID) (bool, error) {
				return false, nil
			},
			createFn: func(ctx context.Context, b *domain.Booking) error {
				created = b
				return nil
			},
		},
		&testVehicleRepo{
			upsertFn: func(ctx context.Context, plate string, ownerID *uuid.UUID) (*domain.Vehicle, error) {
				return &domain.Vehicle{ID: vehicleID, LicensePlate: plate, OwnerID: ownerID}, nil
			},
		},
		&testSiteRepo{
			getByIDFn: func(ctx context.Context, id uuid.UUID) (*domain.Site, error) {
				return &domain.Site{ID: id, TotalSlots: 10}, nil
			},
		},
		&testSiteAuthorizationRepo{},
		&testSiteManagerRepo{
			checkByUserAndSiteFn: func(ctx context.Context, userID, inSiteID uuid.UUID) (bool, error) {
				if userID != managerID || inSiteID != siteID {
					return false, nil
				}
				return true, nil
			},
		},
		&testAuditService{},
	)

	now := time.Now().UTC()
	booking, err := svc.CreateBooking(context.Background(), CreateBookingRequest{
		ActorID:      managerID,
		ActorRole:    domain.RoleSiteManager,
		SiteID:       siteID,
		LicensePlate: "ABC-999",
		SpotLabel:    "B-01",
		StartAt:      now,
		EndAt:        now.Add(time.Hour),
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if booking == nil {
		t.Fatal("expected booking, got nil")
	}
	if created == nil {
		t.Fatal("expected booking to be persisted")
	}
}

func TestCreateBookingRejectsSiteManagerForUnassignedSite(t *testing.T) {
	siteID := uuid.New()
	managerID := uuid.New()

	svc := NewBookingService(
		&testBookingRepo{},
		&testVehicleRepo{},
		&testSiteRepo{},
		&testSiteAuthorizationRepo{},
		&testSiteManagerRepo{
			checkByUserAndSiteFn: func(ctx context.Context, userID, inSiteID uuid.UUID) (bool, error) {
				// Manager is not assigned to this site
				return false, nil
			},
		},
		&testAuditService{},
	)

	now := time.Now().UTC()
	_, err := svc.CreateBooking(context.Background(), CreateBookingRequest{
		ActorID:   managerID,
		ActorRole: domain.RoleSiteManager,
		SiteID:    siteID,
		VehicleID: uuid.New(),
		StartAt:   now,
		EndAt:     now.Add(time.Hour),
	})
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected forbidden, got %v", err)
	}
}
