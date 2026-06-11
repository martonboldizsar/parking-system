package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"parking-system/internal/domain"
	"parking-system/internal/repository"
	"parking-system/internal/unifi"
	"parking-system/internal/unifi/native"

	"github.com/google/uuid"
)

// SiteService manages parking sites.
type SiteService interface {
	CreateSite(ctx context.Context, name, description string, totalSlots int) (*domain.Site, error)
	ListSites(ctx context.Context, actorID uuid.UUID, actorRole domain.UserRole) ([]*domain.Site, error)
	GetSite(ctx context.Context, id uuid.UUID) (*domain.Site, error)
	UpdateCapacity(ctx context.Context, siteID uuid.UUID, totalSlots int) error
	GetUnifiConfig(ctx context.Context, actorID, siteID uuid.UUID, actorRole domain.UserRole) (*domain.SiteUnifiConfig, error)
	UpdateUnifiConfig(ctx context.Context, actorID uuid.UUID, actorRole domain.UserRole, cfg *domain.SiteUnifiConfig) error
	IsAuthorized(ctx context.Context, actorID, siteID uuid.UUID, actorRole domain.UserRole) (bool, error)
	GrantAccess(ctx context.Context, actorID, userID, siteID uuid.UUID, actorRole domain.UserRole) error
	RevokeAccess(ctx context.Context, actorID, userID, siteID uuid.UUID, actorRole domain.UserRole) error
	ListAuthorizedUserIDs(ctx context.Context, actorID, siteID uuid.UUID, actorRole domain.UserRole) ([]uuid.UUID, error)
	GetSlotMetrics(ctx context.Context, req SlotMetricsRequest) (*domain.SiteSlotMetrics, error)
}

type SlotMetricsRequest struct {
	SiteID    uuid.UUID
	From      time.Time
	Until     time.Time
	ActorID   uuid.UUID
	ActorRole domain.UserRole
}

type siteService struct {
	sites        repository.SiteRepository
	siteAccess   repository.SiteAuthorizationRepository
	siteManagers repository.SiteManagerRepository
	bookings     repository.BookingRepository
	sessions     repository.SessionRepository
}

// NewSiteService returns a new SiteService.
func NewSiteService(
	sites repository.SiteRepository,
	siteAccess repository.SiteAuthorizationRepository,
	siteManagers repository.SiteManagerRepository,
	bookings repository.BookingRepository,
	sessions repository.SessionRepository,
) SiteService {
	return &siteService{
		sites:        sites,
		siteAccess:   siteAccess,
		siteManagers: siteManagers,
		bookings:     bookings,
		sessions:     sessions,
	}
}

func (s *siteService) CreateSite(ctx context.Context, name, description string, totalSlots int) (*domain.Site, error) {
	if totalSlots < 0 {
		return nil, fmt.Errorf("%w: total_slots cannot be negative", domain.ErrInvalidInput)
	}

	site := &domain.Site{
		ID:          uuid.New(),
		Name:        name,
		Description: description,
		TotalSlots:  totalSlots,
		CreatedAt:   time.Now().UTC(),
	}
	if err := s.sites.Create(ctx, site); err != nil {
		return nil, err
	}
	return site, nil
}

func (s *siteService) ListSites(ctx context.Context, actorID uuid.UUID, actorRole domain.UserRole) ([]*domain.Site, error) {
	if actorRole == domain.RoleAdmin {
		return s.sites.List(ctx)
	}
	if actorRole == domain.RoleSiteManager {
		// Site managers see only their assigned sites
		if actorID == uuid.Nil {
			return nil, domain.ErrUnauthorized
		}
		siteIDs, err := s.siteManagers.ListSiteIDsByManager(ctx, actorID)
		if err != nil {
			return nil, err
		}
		return s.sites.ListByIDs(ctx, siteIDs)
	}
	if actorRole == domain.RoleVisitor {
		// Visitors cannot list sites
		return nil, domain.ErrForbidden
	}
	// RoleUser and RoleOperator see authorized sites
	if actorID == uuid.Nil {
		return nil, domain.ErrUnauthorized
	}
	siteIDs, err := s.siteAccess.ListSiteIDsByUser(ctx, actorID)
	if err != nil {
		return nil, err
	}
	return s.sites.ListByIDs(ctx, siteIDs)
}

func (s *siteService) GetSite(ctx context.Context, id uuid.UUID) (*domain.Site, error) {
	return s.sites.GetByID(ctx, id)
}

func (s *siteService) UpdateCapacity(ctx context.Context, siteID uuid.UUID, totalSlots int) error {
	if totalSlots < 0 {
		return fmt.Errorf("%w: total_slots cannot be negative", domain.ErrInvalidInput)
	}
	return s.sites.UpdateTotalSlots(ctx, siteID, totalSlots)
}

func (s *siteService) GetUnifiConfig(ctx context.Context, actorID, siteID uuid.UUID, actorRole domain.UserRole) (*domain.SiteUnifiConfig, error) {
	if actorRole != domain.RoleAdmin {
		return nil, domain.ErrForbidden
	}
	if actorID == uuid.Nil {
		return nil, domain.ErrUnauthorized
	}
	return s.sites.GetUnifiConfig(ctx, siteID)
}

func (s *siteService) UpdateUnifiConfig(ctx context.Context, actorID uuid.UUID, actorRole domain.UserRole, cfg *domain.SiteUnifiConfig) error {
	if actorRole != domain.RoleAdmin {
		return domain.ErrForbidden
	}
	if actorID == uuid.Nil {
		return domain.ErrUnauthorized
	}
	if cfg == nil || cfg.SiteID == uuid.Nil {
		return fmt.Errorf("%w: site_id is required", domain.ErrInvalidInput)
	}

	existing, err := s.sites.GetUnifiConfig(ctx, cfg.SiteID)
	if err != nil {
		return err
	}
	if cfg.UnifiAPIToken == "" {
		cfg.UnifiAPIToken = existing.UnifiAPIToken
	}

	return s.sites.UpsertUnifiConfig(ctx, cfg)
}

func (s *siteService) IsAuthorized(ctx context.Context, actorID, siteID uuid.UUID, actorRole domain.UserRole) (bool, error) {
	if actorRole == domain.RoleAdmin {
		return true, nil
	}
	if actorRole == domain.RoleSiteManager {
		// Site managers are authorized for their assigned sites
		if actorID == uuid.Nil {
			return false, domain.ErrUnauthorized
		}
		return s.siteManagers.CheckByUserAndSite(ctx, actorID, siteID)
	}
	if actorRole == domain.RoleVisitor {
		// Visitors cannot be directly authorized
		return false, nil
	}
	// RoleUser and RoleOperator need explicit authorization
	if actorID == uuid.Nil {
		return false, domain.ErrUnauthorized
	}
	return s.siteAccess.IsAuthorized(ctx, actorID, siteID)
}

func (s *siteService) GrantAccess(ctx context.Context, actorID, userID, siteID uuid.UUID, actorRole domain.UserRole) error {
	if actorRole != domain.RoleAdmin {
		return domain.ErrForbidden
	}
	if actorID == uuid.Nil {
		return domain.ErrUnauthorized
	}
	if userID == uuid.Nil || siteID == uuid.Nil {
		return fmt.Errorf("%w: user_id and site_id are required", domain.ErrInvalidInput)
	}
	return s.siteAccess.Grant(ctx, userID, siteID)
}

func (s *siteService) RevokeAccess(ctx context.Context, actorID, userID, siteID uuid.UUID, actorRole domain.UserRole) error {
	if actorRole != domain.RoleAdmin {
		return domain.ErrForbidden
	}
	if actorID == uuid.Nil {
		return domain.ErrUnauthorized
	}
	if userID == uuid.Nil || siteID == uuid.Nil {
		return fmt.Errorf("%w: user_id and site_id are required", domain.ErrInvalidInput)
	}
	return s.siteAccess.Revoke(ctx, userID, siteID)
}

func (s *siteService) ListAuthorizedUserIDs(ctx context.Context, actorID, siteID uuid.UUID, actorRole domain.UserRole) ([]uuid.UUID, error) {
	if actorRole != domain.RoleAdmin {
		return nil, domain.ErrForbidden
	}
	if actorID == uuid.Nil {
		return nil, domain.ErrUnauthorized
	}
	return s.siteAccess.ListUserIDsBySite(ctx, siteID)
}

func (s *siteService) GetSlotMetrics(ctx context.Context, req SlotMetricsRequest) (*domain.SiteSlotMetrics, error) {
	authorized, err := s.IsAuthorized(ctx, req.ActorID, req.SiteID, req.ActorRole)
	if err != nil {
		return nil, err
	}
	if !authorized {
		return nil, domain.ErrForbidden
	}

	if !req.Until.After(req.From) {
		return nil, fmt.Errorf("%w: until must be after from", domain.ErrInvalidInput)
	}

	site, err := s.sites.GetByID(ctx, req.SiteID)
	if err != nil {
		return nil, err
	}

	occupiedNow, err := s.sessions.CountActiveBySite(ctx, req.SiteID)
	if err != nil {
		return nil, err
	}
	bookedInWindow, err := s.bookings.CountConfirmedOverlappingSite(ctx, req.SiteID, req.From, req.Until)
	if err != nil {
		return nil, err
	}
	bookings, err := s.bookings.ListDetailedBySiteWindow(ctx, req.SiteID, req.From, req.Until, 200)
	if err != nil {
		return nil, err
	}
	activeSessions, err := s.sessions.ListActiveDetailedBySite(ctx, req.SiteID, 200)
	if err != nil {
		return nil, err
	}

	metrics := &domain.SiteSlotMetrics{
		SiteID:         req.SiteID,
		WindowFrom:     req.From,
		WindowUntil:    req.Until,
		TotalSlots:     site.TotalSlots,
		OccupiedNow:    occupiedNow,
		BookedInWindow: bookedInWindow,
		Bookings:       bookings,
		ActiveSessions: activeSessions,
	}
	if site.TotalSlots > 0 {
		available := site.TotalSlots - occupiedNow
		if available < 0 {
			available = 0
		}
		metrics.AvailableNow = available
	}

	return metrics, nil
}

// GateService controls physical gates and records actions.
type GateService interface {
	CreateGate(ctx context.Context, siteID uuid.UUID, name, unifiDeviceID, unifiDoorID string, direction domain.GateDirection) (*domain.Gate, error)
	UnlockGate(ctx context.Context, gateID, operatorID uuid.UUID, reason string) (*domain.GateAction, error)
	GetGate(ctx context.Context, id uuid.UUID) (*domain.Gate, error)
	ListGates(ctx context.Context, siteID uuid.UUID) ([]*domain.Gate, error)
	UpdateGateStatus(ctx context.Context, id uuid.UUID, status domain.GateStatus) error
}

type gateService struct {
	gates       repository.GateRepository
	sites       repository.SiteRepository
	gateActions repository.GateActionRepository
	provider    unifi.AccessProvider
	audit       AuditService
	log         *slog.Logger
}

// NewGateService returns a new GateService.
func NewGateService(
	gates repository.GateRepository,
	gateActions repository.GateActionRepository,
	sites repository.SiteRepository,
	provider unifi.AccessProvider,
	audit AuditService,
	log *slog.Logger,
) GateService {
	return &gateService{
		gates:       gates,
		sites:       sites,
		gateActions: gateActions,
		provider:    provider,
		audit:       audit,
		log:         log,
	}
}

func (s *gateService) UnlockGate(ctx context.Context, gateID, operatorID uuid.UUID, reason string) (*domain.GateAction, error) {
	gate, err := s.gates.GetByID(ctx, gateID)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	correlationID := uuid.New()
	action := &domain.GateAction{
		ID:            uuid.New(),
		GateID:        gateID,
		Command:       domain.CommandUnlock,
		Reason:        reason,
		OperatorID:    &operatorID,
		CorrelationID: correlationID,
		Status:        domain.GateActionPending,
		AttemptCount:  0,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := s.gateActions.Create(ctx, action); err != nil {
		return nil, fmt.Errorf("create gate action: %w", err)
	}

	provider := s.provider
	if cfg, err := s.sites.GetUnifiConfig(ctx, gate.SiteID); err == nil {
		if cfg.UnifiURL != "" && cfg.UnifiAPIToken != "" {
			provider = native.New(cfg.UnifiURL, cfg.UnifiAPIToken, native.Options{
				APIBaseURL:        cfg.UnifiAPIBaseURL,
				WebsocketURL:      cfg.UnifiWSURL,
				UnlockURLTemplate: cfg.UnifiUnlockURLTemplate,
			}, s.log)
		}
	} else if s.log != nil {
		s.log.Warn("gate unlock: failed to load site UniFi config, falling back to default provider",
			"site_id", gate.SiteID, "error", err)
	}

	// Attempt to unlock via provider.
	if err := provider.UnlockDoor(ctx, gate.UnifiDoorID); err != nil {
		action.Status = domain.GateActionFailed
		action.LastError = err.Error()
		action.AttemptCount++
		action.UpdatedAt = time.Now().UTC()
		_ = s.gateActions.Update(ctx, action)

		_ = s.audit.Append(ctx, &domain.AuditEvent{
			EntityType:    "gate",
			EntityID:      gateID,
			EventType:     "gate.unlock_failed",
			ActorID:       &operatorID,
			ActorType:     domain.ActorUser,
			CorrelationID: &correlationID,
			SourceSystem:  "system",
			Payload:       map[string]any{"error": err.Error(), "reason": reason},
		})

		return nil, fmt.Errorf("%w: %s", domain.ErrGateUnreachable, err.Error())
	}

	action.Status = domain.GateActionSent
	action.AttemptCount++
	action.UpdatedAt = time.Now().UTC()
	_ = s.gateActions.Update(ctx, action)

	_ = s.audit.Append(ctx, &domain.AuditEvent{
		EntityType:    "gate",
		EntityID:      gateID,
		EventType:     "gate.unlocked",
		ActorID:       &operatorID,
		ActorType:    domain.ActorUser,
		CorrelationID: &correlationID,
		SourceSystem:  "system",
		Payload:       map[string]any{"reason": reason, "unifi_door_id": gate.UnifiDoorID},
	})

	return action, nil
}

func (s *gateService) CreateGate(ctx context.Context, siteID uuid.UUID, name, unifiDeviceID, unifiDoorID string, direction domain.GateDirection) (*domain.Gate, error) {
	gate := &domain.Gate{
		ID:            uuid.New(),
		SiteID:        siteID,
		Name:          name,
		UnifiDeviceID: unifiDeviceID,
		UnifiDoorID:   unifiDoorID,
		Direction:     direction,
		Status:        domain.GateStatusUnknown,
		CreatedAt:     time.Now().UTC(),
	}
	if err := s.gates.Create(ctx, gate); err != nil {
		return nil, err
	}
	return gate, nil
}

func (s *gateService) GetGate(ctx context.Context, id uuid.UUID) (*domain.Gate, error) {
	return s.gates.GetByID(ctx, id)
}

func (s *gateService) ListGates(ctx context.Context, siteID uuid.UUID) ([]*domain.Gate, error) {
	return s.gates.ListBySite(ctx, siteID)
}

func (s *gateService) UpdateGateStatus(ctx context.Context, id uuid.UUID, status domain.GateStatus) error {
	return s.gates.UpdateStatus(ctx, id, status)
}
