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

type testInvitationRepo struct {
	createFn          func(ctx context.Context, inv *domain.Invitation) error
	getByIDFn         func(ctx context.Context, id uuid.UUID) (*domain.Invitation, error)
	getByTokenFn      func(ctx context.Context, token string) (*domain.Invitation, error)
	findValidByPlateFn func(ctx context.Context, siteID *uuid.UUID, plate string, at time.Time) (*domain.Invitation, error)
	updateStatusFn    func(ctx context.Context, id uuid.UUID, status domain.InvitationStatus) error
	listFn            func(ctx context.Context, f repository.InvitationFilter) ([]*domain.Invitation, error)
}

func (m *testInvitationRepo) Create(ctx context.Context, inv *domain.Invitation) error {
	if m.createFn != nil {
		return m.createFn(ctx, inv)
	}
	return nil
}

func (m *testInvitationRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Invitation, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, id)
	}
	return nil, domain.ErrNotFound
}

func (m *testInvitationRepo) GetByToken(ctx context.Context, token string) (*domain.Invitation, error) {
	if m.getByTokenFn != nil {
		return m.getByTokenFn(ctx, token)
	}
	return nil, domain.ErrNotFound
}

func (m *testInvitationRepo) FindValidByPlate(ctx context.Context, siteID *uuid.UUID, plate string, at time.Time) (*domain.Invitation, error) {
	if m.findValidByPlateFn != nil {
		return m.findValidByPlateFn(ctx, siteID, plate, at)
	}
	return nil, domain.ErrNotFound
}

func (m *testInvitationRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.InvitationStatus) error {
	if m.updateStatusFn != nil {
		return m.updateStatusFn(ctx, id, status)
	}
	return nil
}

func (m *testInvitationRepo) List(ctx context.Context, f repository.InvitationFilter) ([]*domain.Invitation, error) {
	if m.listFn != nil {
		return m.listFn(ctx, f)
	}
	return []*domain.Invitation{}, nil
}

func TestCreateInvitationRejectsForbiddenRoles(t *testing.T) {
	roles := []domain.UserRole{domain.RoleVisitor, domain.RoleOperator}
	for _, role := range roles {
		t.Run(string(role), func(t *testing.T) {
			svc := NewInvitationService(&testInvitationRepo{}, &testAuditService{})
			now := time.Now().UTC()

			_, err := svc.CreateInvitation(context.Background(), CreateInvitationRequest{
				ActorID:      uuid.New(),
				ActorRole:    role,
				SiteID:       uuid.New(),
				LicensePlate: "TEST-123",
				ValidFrom:    now,
				ValidUntil:   now.Add(time.Hour),
			})
			if !errors.Is(err, domain.ErrForbidden) {
				t.Fatalf("expected forbidden for role %s, got %v", role, err)
			}
		})
	}
}

func TestCreateInvitationRejectsInvalidWindow(t *testing.T) {
	svc := NewInvitationService(&testInvitationRepo{}, &testAuditService{})
	now := time.Now().UTC()

	_, err := svc.CreateInvitation(context.Background(), CreateInvitationRequest{
		ActorID:      uuid.New(),
		ActorRole:    domain.RoleUser,
		SiteID:       uuid.New(),
		LicensePlate: "TEST-234",
		ValidFrom:    now,
		ValidUntil:   now,
	})
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected invalid input, got %v", err)
	}
}

func TestAcceptInvitationTransitionsPendingToAccepted(t *testing.T) {
	invID := uuid.New()
	updated := false
	repo := &testInvitationRepo{
		getByTokenFn: func(ctx context.Context, token string) (*domain.Invitation, error) {
			return &domain.Invitation{
				ID:         invID,
				Token:      token,
				Status:     domain.InvitationPending,
				ValidFrom:  time.Now().UTC().Add(-time.Minute),
				ValidUntil: time.Now().UTC().Add(time.Hour),
			}, nil
		},
		updateStatusFn: func(ctx context.Context, id uuid.UUID, status domain.InvitationStatus) error {
			if id != invID {
				t.Fatalf("unexpected id: %v", id)
			}
			if status != domain.InvitationAccepted {
				t.Fatalf("expected accepted, got %s", status)
			}
			updated = true
			return nil
		},
	}

	svc := NewInvitationService(repo, &testAuditService{})
	inv, err := svc.AcceptInvitation(context.Background(), "valid-token")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if inv.Status != domain.InvitationAccepted {
		t.Fatalf("expected invitation accepted, got %s", inv.Status)
	}
	if !updated {
		t.Fatal("expected status update to be called")
	}
}

func TestAcceptInvitationRejectsRevokedAndExpired(t *testing.T) {
	cases := []struct {
		name   string
		status domain.InvitationStatus
		want   error
	}{
		{name: "revoked", status: domain.InvitationRevoked, want: domain.ErrInvitationRevoked},
		{name: "expired", status: domain.InvitationExpired, want: domain.ErrInvitationExpired},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := &testInvitationRepo{
				getByTokenFn: func(ctx context.Context, token string) (*domain.Invitation, error) {
					return &domain.Invitation{
						ID:         uuid.New(),
						Token:      token,
						Status:     tc.status,
						ValidFrom:  time.Now().UTC().Add(-time.Hour),
						ValidUntil: time.Now().UTC().Add(time.Hour),
					}, nil
				},
			}

			svc := NewInvitationService(repo, &testAuditService{})
			_, err := svc.AcceptInvitation(context.Background(), "token")
			if !errors.Is(err, tc.want) {
				t.Fatalf("expected %v, got %v", tc.want, err)
			}
		})
	}
}

func TestAcceptInvitationRejectsFutureWindow(t *testing.T) {
	repo := &testInvitationRepo{
		getByTokenFn: func(ctx context.Context, token string) (*domain.Invitation, error) {
			return &domain.Invitation{
				ID:         uuid.New(),
				Token:      token,
				Status:     domain.InvitationPending,
				ValidFrom:  time.Now().UTC().Add(2 * time.Hour),
				ValidUntil: time.Now().UTC().Add(3 * time.Hour),
			}, nil
		},
	}

	svc := NewInvitationService(repo, &testAuditService{})
	_, err := svc.AcceptInvitation(context.Background(), "future-token")
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("expected invalid input, got %v", err)
	}
}

func TestAcceptInvitationMarksExpiredWhenPastWindow(t *testing.T) {
	invID := uuid.New()
	updated := false
	repo := &testInvitationRepo{
		getByTokenFn: func(ctx context.Context, token string) (*domain.Invitation, error) {
			return &domain.Invitation{
				ID:         invID,
				Token:      token,
				Status:     domain.InvitationPending,
				ValidFrom:  time.Now().UTC().Add(-3 * time.Hour),
				ValidUntil: time.Now().UTC().Add(-time.Hour),
			}, nil
		},
		updateStatusFn: func(ctx context.Context, id uuid.UUID, status domain.InvitationStatus) error {
			if id != invID || status != domain.InvitationExpired {
				t.Fatalf("unexpected status update %v -> %s", id, status)
			}
			updated = true
			return nil
		},
	}

	svc := NewInvitationService(repo, &testAuditService{})
	_, err := svc.AcceptInvitation(context.Background(), "expired-token")
	if !errors.Is(err, domain.ErrInvitationExpired) {
		t.Fatalf("expected invitation expired, got %v", err)
	}
	if !updated {
		t.Fatal("expected expired status update")
	}
}

func TestValidatePlateDelegatesToRepository(t *testing.T) {
	want := &domain.Invitation{ID: uuid.New(), LicensePlate: "TEST-PLATE"}
	repo := &testInvitationRepo{
		findValidByPlateFn: func(ctx context.Context, siteID *uuid.UUID, plate string, at time.Time) (*domain.Invitation, error) {
			if siteID != nil {
				t.Fatal("expected nil site scope")
			}
			if plate != "TEST-PLATE" {
				t.Fatalf("unexpected plate: %s", plate)
			}
			return want, nil
		},
	}

	svc := NewInvitationService(repo, &testAuditService{})
	got, err := svc.ValidatePlate(context.Background(), "TEST-PLATE")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if got == nil || got.ID != want.ID {
		t.Fatalf("expected invitation %v, got %+v", want.ID, got)
	}
}
