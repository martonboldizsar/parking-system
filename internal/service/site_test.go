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

type testSessionRepoForSite struct {
	countActiveBySiteFn      func(ctx context.Context, siteID uuid.UUID) (int, error)
	listActiveDetailedBySiteFn func(ctx context.Context, siteID uuid.UUID, limit int) ([]*domain.SiteSlotSession, error)
}

func (m *testSessionRepoForSite) Create(ctx context.Context, s *domain.ParkingSession) error { return nil }
func (m *testSessionRepoForSite) GetByID(ctx context.Context, id uuid.UUID) (*domain.ParkingSession, error) {
	return nil, domain.ErrNotFound
}
func (m *testSessionRepoForSite) GetByIdempotencyKey(ctx context.Context, key string) (*domain.ParkingSession, error) {
	return nil, domain.ErrNotFound
}
func (m *testSessionRepoForSite) GetActiveByVehicle(ctx context.Context, vehicleID uuid.UUID) (*domain.ParkingSession, error) {
	return nil, domain.ErrNotFound
}
func (m *testSessionRepoForSite) Update(ctx context.Context, s *domain.ParkingSession) error { return nil }
func (m *testSessionRepoForSite) List(ctx context.Context, f repository.SessionFilter) ([]*domain.ParkingSession, error) {
	return []*domain.ParkingSession{}, nil
}
func (m *testSessionRepoForSite) ListStaleSessions(ctx context.Context, olderThan time.Time) ([]*domain.ParkingSession, error) {
	return []*domain.ParkingSession{}, nil
}
func (m *testSessionRepoForSite) CountActiveBySite(ctx context.Context, siteID uuid.UUID) (int, error) {
	if m.countActiveBySiteFn != nil {
		return m.countActiveBySiteFn(ctx, siteID)
	}
	return 0, nil
}
func (m *testSessionRepoForSite) ListActiveDetailedBySite(ctx context.Context, siteID uuid.UUID, limit int) ([]*domain.SiteSlotSession, error) {
	if m.listActiveDetailedBySiteFn != nil {
		return m.listActiveDetailedBySiteFn(ctx, siteID, limit)
	}
	return []*domain.SiteSlotSession{}, nil
}

func TestListSitesBlocksVisitor(t *testing.T) {
	svc := NewSiteService(
		&testSiteRepo{},
		&testSiteAuthorizationRepo{},
		&testSiteManagerRepo{},
		&testBookingRepo{},
		&testSessionRepoForSite{},
	)

	_, err := svc.ListSites(context.Background(), uuid.New(), domain.RoleVisitor)
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected forbidden, got %v", err)
	}
}

func TestListSitesReturnsAuthorizedSitesForOperator(t *testing.T) {
	actorID := uuid.New()
	allowedA := uuid.New()
	allowedB := uuid.New()

	svc := NewSiteService(
		&testSiteRepo{
			getByIDFn: func(ctx context.Context, id uuid.UUID) (*domain.Site, error) { return nil, domain.ErrNotFound },
		},
		&testSiteAuthorizationRepo{
			listSiteIDsByUserFn: func(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error) {
				if userID != actorID {
					t.Fatalf("unexpected actor id: %v", userID)
				}
				return []uuid.UUID{allowedA, allowedB}, nil
			},
		},
		&testSiteManagerRepo{},
		&testBookingRepo{},
		&testSessionRepoForSite{},
	)

	// Override ListByIDs through dedicated repo type to keep other booking tests untouched.
	svcImpl := svc.(*siteService)
	svcImpl.sites = &testSiteRepoForListByIDs{
		listByIDsFn: func(ctx context.Context, ids []uuid.UUID) ([]*domain.Site, error) {
			if len(ids) != 2 {
				t.Fatalf("expected two ids, got %d", len(ids))
			}
			return []*domain.Site{{ID: allowedA, Name: "A"}, {ID: allowedB, Name: "B"}}, nil
		},
	}

	sites, err := svc.ListSites(context.Background(), actorID, domain.RoleOperator)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(sites) != 2 {
		t.Fatalf("expected two sites, got %d", len(sites))
	}
}

func TestIsAuthorizedForSiteManagerUsesAssignment(t *testing.T) {
	actorID := uuid.New()
	siteID := uuid.New()

	svc := NewSiteService(
		&testSiteRepo{},
		&testSiteAuthorizationRepo{},
		&testSiteManagerRepo{
			checkByUserAndSiteFn: func(ctx context.Context, userID, inSiteID uuid.UUID) (bool, error) {
				if userID != actorID || inSiteID != siteID {
					t.Fatalf("unexpected arguments")
				}
				return true, nil
			},
		},
		&testBookingRepo{},
		&testSessionRepoForSite{},
	)

	ok, err := svc.IsAuthorized(context.Background(), actorID, siteID, domain.RoleSiteManager)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !ok {
		t.Fatal("expected manager authorization true")
	}
}

func TestGetSlotMetricsRejectsInvalidWindow(t *testing.T) {
	actorID := uuid.New()
	siteID := uuid.New()
	now := time.Now().UTC()

	svc := NewSiteService(
		&testSiteRepo{},
		&testSiteAuthorizationRepo{
			isAuthorizedFn: func(ctx context.Context, userID, inSiteID uuid.UUID) (bool, error) {
				return true, nil
			},
		},
		&testSiteManagerRepo{},
		&testBookingRepo{},
		&testSessionRepoForSite{},
	)

	_, err := svc.GetSlotMetrics(context.Background(), SlotMetricsRequest{
		SiteID:    siteID,
		From:      now,
		Until:     now,
		ActorID:   actorID,
		ActorRole: domain.RoleOperator,
	})
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected invalid input, got %v", err)
	}
}

func TestGetSlotMetricsBuildsExpectedCounts(t *testing.T) {
	actorID := uuid.New()
	siteID := uuid.New()
	from := time.Now().UTC().Add(-time.Hour)
	until := time.Now().UTC().Add(time.Hour)

	svc := NewSiteService(
		&testSiteRepoForListByIDs{
			getByIDFn: func(ctx context.Context, id uuid.UUID) (*domain.Site, error) {
				return &domain.Site{ID: id, TotalSlots: 8}, nil
			},
		},
		&testSiteAuthorizationRepo{
			isAuthorizedFn: func(ctx context.Context, userID, inSiteID uuid.UUID) (bool, error) {
				return true, nil
			},
		},
		&testSiteManagerRepo{},
		&testBookingRepo{
			countConfirmedOverlappingSiteFn: func(ctx context.Context, inSiteID uuid.UUID, start, end time.Time) (int, error) {
				return 5, nil
			},
			listDetailedBySiteWindowFn: func(ctx context.Context, inSiteID uuid.UUID, start, end time.Time, limit int) ([]*domain.SiteSlotBooking, error) {
				return []*domain.SiteSlotBooking{{BookingID: uuid.New()}}, nil
			},
		},
		&testSessionRepoForSite{
			countActiveBySiteFn: func(ctx context.Context, inSiteID uuid.UUID) (int, error) {
				return 3, nil
			},
			listActiveDetailedBySiteFn: func(ctx context.Context, inSiteID uuid.UUID, limit int) ([]*domain.SiteSlotSession, error) {
				return []*domain.SiteSlotSession{{SessionID: uuid.New()}}, nil
			},
		},
	)

	metrics, err := svc.GetSlotMetrics(context.Background(), SlotMetricsRequest{
		SiteID:    siteID,
		From:      from,
		Until:     until,
		ActorID:   actorID,
		ActorRole: domain.RoleOperator,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if metrics.AvailableNow != 5 {
		t.Fatalf("expected available slots 5, got %d", metrics.AvailableNow)
	}
	if metrics.BookedInWindow != 5 {
		t.Fatalf("expected booked in window 5, got %d", metrics.BookedInWindow)
	}
	if len(metrics.Bookings) != 1 || len(metrics.ActiveSessions) != 1 {
		t.Fatalf("expected detailed lists to be populated, got bookings=%d active=%d", len(metrics.Bookings), len(metrics.ActiveSessions))
	}
}

type testSiteRepoForListByIDs struct {
	getByIDFn    func(ctx context.Context, id uuid.UUID) (*domain.Site, error)
	listByIDsFn  func(ctx context.Context, ids []uuid.UUID) ([]*domain.Site, error)
	listFn       func(ctx context.Context) ([]*domain.Site, error)
}

func (m *testSiteRepoForListByIDs) Create(ctx context.Context, s *domain.Site) error { return nil }
func (m *testSiteRepoForListByIDs) GetByID(ctx context.Context, id uuid.UUID) (*domain.Site, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, id)
	}
	return nil, domain.ErrNotFound
}
func (m *testSiteRepoForListByIDs) List(ctx context.Context) ([]*domain.Site, error) {
	if m.listFn != nil {
		return m.listFn(ctx)
	}
	return []*domain.Site{}, nil
}
func (m *testSiteRepoForListByIDs) ListByIDs(ctx context.Context, ids []uuid.UUID) ([]*domain.Site, error) {
	if m.listByIDsFn != nil {
		return m.listByIDsFn(ctx, ids)
	}
	return []*domain.Site{}, nil
}
func (m *testSiteRepoForListByIDs) UpdateTotalSlots(ctx context.Context, id uuid.UUID, totalSlots int) error {
	return nil
}
func (m *testSiteRepoForListByIDs) GetUnifiConfig(ctx context.Context, siteID uuid.UUID) (*domain.SiteUnifiConfig, error) {
	return &domain.SiteUnifiConfig{SiteID: siteID}, nil
}
func (m *testSiteRepoForListByIDs) UpsertUnifiConfig(ctx context.Context, cfg *domain.SiteUnifiConfig) error {
	return nil
}
