package service

import (
	"context"
	"strings"
	"time"

	"parking-system/internal/domain"
	"parking-system/internal/repository"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// UnifiSyncService provides bidirectional data sync payloads between Parking System and UniFi side integrations.
type UnifiSyncService interface {
	ExportSnapshot(ctx context.Context, req UnifiExportRequest) (*UnifiSnapshot, error)
	ImportSnapshot(ctx context.Context, snapshot UnifiSnapshot) (*UnifiImportResult, error)
}

type UnifiExportRequest struct {
	From *time.Time
	To   *time.Time
}

type UnifiSnapshot struct {
	GeneratedAt    time.Time              `json:"generated_at"`
	Users          []UnifiUser            `json:"users"`
	Sites          []UnifiSite            `json:"sites"`
	Authorizations []UnifiAuthorization   `json:"authorizations"`
	Invitations    []UnifiInvitation      `json:"invitations"`
	Bookings       []UnifiBooking         `json:"bookings"`
	Sessions       []UnifiSession         `json:"sessions"`
	Audit          []UnifiAuditEvent      `json:"audit"`
}

type UnifiUser struct {
	ID    uuid.UUID       `json:"id"`
	Name  string          `json:"name"`
	Email string          `json:"email"`
	Role  domain.UserRole `json:"role"`
}

type UnifiSite struct {
	ID         uuid.UUID `json:"id"`
	Name       string    `json:"name"`
	TotalSlots int       `json:"total_slots"`
}

type UnifiAuthorization struct {
	UserEmail string `json:"user_email"`
	SiteName  string `json:"site_name"`
	Kind      string `json:"kind"` // site_authorization | site_manager
}

type UnifiInvitation struct {
	ID           uuid.UUID                `json:"id"`
	SiteName     string                   `json:"site_name"`
	InviterEmail string                   `json:"inviter_email"`
	VisitorName  string                   `json:"visitor_name"`
	VisitorEmail string                   `json:"visitor_email"`
	LicensePlate string                   `json:"license_plate"`
	ValidFrom    time.Time                `json:"valid_from"`
	ValidUntil   time.Time                `json:"valid_until"`
	Token        string                   `json:"token"`
	Status       domain.InvitationStatus  `json:"status"`
	CreatedAt    time.Time                `json:"created_at"`
}

type UnifiBooking struct {
	ID           uuid.UUID             `json:"id"`
	SiteName     string                `json:"site_name"`
	VehicleID    uuid.UUID             `json:"vehicle_id"`
	LicensePlate string                `json:"license_plate"`
	SpotLabel    string                `json:"spot_label"`
	StartAt      time.Time             `json:"start_at"`
	EndAt        time.Time             `json:"end_at"`
	Status       domain.BookingStatus  `json:"status"`
	InvitationID *uuid.UUID            `json:"invitation_id,omitempty"`
	CreatedAt    time.Time             `json:"created_at"`
}

type UnifiSession struct {
	ID                  uuid.UUID             `json:"id"`
	SiteName            string                `json:"site_name"`
	LicensePlate        string                `json:"license_plate"`
	EntryGateUnifiDoor  string                `json:"entry_gate_unifi_door_id"`
	ExitGateUnifiDoor   string                `json:"exit_gate_unifi_door_id,omitempty"`
	EntryAt             time.Time             `json:"entry_at"`
	ExitAt              *time.Time            `json:"exit_at,omitempty"`
	Status              domain.SessionStatus  `json:"status"`
	Source              domain.SessionSource  `json:"source"`
	IdempotencyKey      string                `json:"idempotency_key"`
	CreatedAt           time.Time             `json:"created_at"`
}

type UnifiAuditEvent struct {
	EntityType   string              `json:"entity_type"`
	EventType    string              `json:"event_type"`
	ActorType    domain.AuditActorType `json:"actor_type"`
	OccurredAt   time.Time           `json:"occurred_at"`
	SourceSystem string              `json:"source_system"`
	Payload      map[string]any      `json:"payload"`
}

type UnifiImportResult struct {
	UsersCreated          int `json:"users_created"`
	UsersSkipped          int `json:"users_skipped"`
	AuthorizationsApplied int `json:"authorizations_applied"`
	InvitationsCreated    int `json:"invitations_created"`
	InvitationsSkipped    int `json:"invitations_skipped"`
	BookingsCreated       int `json:"bookings_created"`
	BookingsSkipped       int `json:"bookings_skipped"`
	SessionsCreated       int `json:"sessions_created"`
	SessionsSkipped       int `json:"sessions_skipped"`
	AuditImported         int `json:"audit_imported"`
}

type unifiSyncService struct {
	users        repository.UserRepository
	sites        repository.SiteRepository
	siteAccess   repository.SiteAuthorizationRepository
	siteManagers repository.SiteManagerRepository
	vehicles     repository.VehicleRepository
	invitations  repository.InvitationRepository
	bookings     repository.BookingRepository
	sessions     repository.SessionRepository
	gates        repository.GateRepository
	audit        repository.AuditRepository
}

func NewUnifiSyncService(
	users repository.UserRepository,
	sites repository.SiteRepository,
	siteAccess repository.SiteAuthorizationRepository,
	siteManagers repository.SiteManagerRepository,
	vehicles repository.VehicleRepository,
	invitations repository.InvitationRepository,
	bookings repository.BookingRepository,
	sessions repository.SessionRepository,
	gates repository.GateRepository,
	audit repository.AuditRepository,
) UnifiSyncService {
	return &unifiSyncService{
		users:        users,
		sites:        sites,
		siteAccess:   siteAccess,
		siteManagers: siteManagers,
		vehicles:     vehicles,
		invitations:  invitations,
		bookings:     bookings,
		sessions:     sessions,
		gates:        gates,
		audit:        audit,
	}
}

func (s *unifiSyncService) ExportSnapshot(ctx context.Context, req UnifiExportRequest) (*UnifiSnapshot, error) {
	users, err := s.users.List(ctx)
	if err != nil {
		return nil, err
	}
	sites, err := s.sites.List(ctx)
	if err != nil {
		return nil, err
	}

	siteNameByID := make(map[uuid.UUID]string, len(sites))
	for _, site := range sites {
		siteNameByID[site.ID] = site.Name
	}

	out := &UnifiSnapshot{
		GeneratedAt:    time.Now().UTC(),
		Users:          make([]UnifiUser, 0, len(users)),
		Sites:          make([]UnifiSite, 0, len(sites)),
		Authorizations: make([]UnifiAuthorization, 0),
		Invitations:    make([]UnifiInvitation, 0),
		Bookings:       make([]UnifiBooking, 0),
		Sessions:       make([]UnifiSession, 0),
		Audit:          make([]UnifiAuditEvent, 0),
	}

	for _, u := range users {
		out.Users = append(out.Users, UnifiUser{ID: u.ID, Name: u.Name, Email: u.Email, Role: u.Role})

		authSiteIDs, err := s.siteAccess.ListSiteIDsByUser(ctx, u.ID)
		if err == nil {
			for _, siteID := range authSiteIDs {
				if siteNameByID[siteID] == "" {
					continue
				}
				out.Authorizations = append(out.Authorizations, UnifiAuthorization{UserEmail: u.Email, SiteName: siteNameByID[siteID], Kind: "site_authorization"})
			}
		}

		managerSiteIDs, err := s.siteManagers.ListSiteIDsByManager(ctx, u.ID)
		if err == nil {
			for _, siteID := range managerSiteIDs {
				if siteNameByID[siteID] == "" {
					continue
				}
				out.Authorizations = append(out.Authorizations, UnifiAuthorization{UserEmail: u.Email, SiteName: siteNameByID[siteID], Kind: "site_manager"})
			}
		}
	}

	for _, site := range sites {
		out.Sites = append(out.Sites, UnifiSite{ID: site.ID, Name: site.Name, TotalSlots: site.TotalSlots})
	}

	invList, err := s.invitations.List(ctx, repository.InvitationFilter{Limit: 5000})
	if err != nil {
		return nil, err
	}
	userEmailByID := make(map[uuid.UUID]string, len(users))
	for _, u := range users {
		userEmailByID[u.ID] = u.Email
	}
	for _, inv := range invList {
		if req.From != nil && inv.CreatedAt.Before(*req.From) {
			continue
		}
		if req.To != nil && inv.CreatedAt.After(*req.To) {
			continue
		}
		out.Invitations = append(out.Invitations, UnifiInvitation{
			ID:           inv.ID,
			SiteName:     siteNameByID[inv.SiteID],
			InviterEmail: userEmailByID[inv.InviterID],
			VisitorName:  inv.VisitorName,
			VisitorEmail: inv.VisitorEmail,
			LicensePlate: inv.LicensePlate,
			ValidFrom:    inv.ValidFrom,
			ValidUntil:   inv.ValidUntil,
			Token:        inv.Token,
			Status:       inv.Status,
			CreatedAt:    inv.CreatedAt,
		})
	}

	bookingList, err := s.bookings.List(ctx, repository.BookingFilter{Limit: 5000})
	if err != nil {
		return nil, err
	}
	for _, b := range bookingList {
		if req.From != nil && b.CreatedAt.Before(*req.From) {
			continue
		}
		if req.To != nil && b.CreatedAt.After(*req.To) {
			continue
		}
		out.Bookings = append(out.Bookings, UnifiBooking{
			ID:           b.ID,
			SiteName:     siteNameByID[b.SiteID],
			VehicleID:    b.VehicleID,
			LicensePlate: b.LicensePlate,
			SpotLabel:    b.SpotLabel,
			StartAt:      b.StartAt,
			EndAt:        b.EndAt,
			Status:       b.Status,
			InvitationID: b.InvitationID,
			CreatedAt:    b.CreatedAt,
		})
	}

	sessionList, err := s.sessions.List(ctx, repository.SessionFilter{Limit: 5000})
	if err != nil {
		return nil, err
	}
	for _, sess := range sessionList {
		if req.From != nil && sess.CreatedAt.Before(*req.From) {
			continue
		}
		if req.To != nil && sess.CreatedAt.After(*req.To) {
			continue
		}
		entryDoor := ""
		exitDoor := ""
		if g, err := s.gates.GetByID(ctx, sess.EntryGateID); err == nil {
			entryDoor = g.UnifiDoorID
		}
		if sess.ExitGateID != nil {
			if g, err := s.gates.GetByID(ctx, *sess.ExitGateID); err == nil {
				exitDoor = g.UnifiDoorID
			}
		}
		out.Sessions = append(out.Sessions, UnifiSession{
			ID:                 sess.ID,
			SiteName:           siteNameByID[sess.SiteID],
			LicensePlate:       sess.LicensePlate,
			EntryGateUnifiDoor: entryDoor,
			ExitGateUnifiDoor:  exitDoor,
			EntryAt:            sess.EntryAt,
			ExitAt:             sess.ExitAt,
			Status:             sess.Status,
			Source:             sess.Source,
			IdempotencyKey:     sess.IdempotencyKey,
			CreatedAt:          sess.CreatedAt,
		})
	}

	auditList, err := s.audit.List(ctx, repository.AuditFilter{Limit: 5000})
	if err != nil {
		return nil, err
	}
	for _, a := range auditList {
		if req.From != nil && a.OccurredAt.Before(*req.From) {
			continue
		}
		if req.To != nil && a.OccurredAt.After(*req.To) {
			continue
		}
		out.Audit = append(out.Audit, UnifiAuditEvent{
			EntityType:   a.EntityType,
			EventType:    a.EventType,
			ActorType:    a.ActorType,
			OccurredAt:   a.OccurredAt,
			SourceSystem: a.SourceSystem,
			Payload:      a.Payload,
		})
	}

	return out, nil
}

func (s *unifiSyncService) ImportSnapshot(ctx context.Context, snapshot UnifiSnapshot) (*UnifiImportResult, error) {
	res := &UnifiImportResult{}

	allUsers, err := s.users.List(ctx)
	if err != nil {
		return nil, err
	}
	allSites, err := s.sites.List(ctx)
	if err != nil {
		return nil, err
	}

	userByEmail := make(map[string]*domain.User, len(allUsers))
	for _, u := range allUsers {
		userByEmail[strings.ToLower(strings.TrimSpace(u.Email))] = u
	}
	siteByName := make(map[string]*domain.Site, len(allSites))
	for _, site := range allSites {
		siteByName[strings.ToLower(strings.TrimSpace(site.Name))] = site
	}

	for _, u := range snapshot.Users {
		emailKey := strings.ToLower(strings.TrimSpace(u.Email))
		if emailKey == "" {
			res.UsersSkipped++
			continue
		}
		if _, exists := userByEmail[emailKey]; exists {
			res.UsersSkipped++
			continue
		}
		hash, hashErr := bcrypt.GenerateFromPassword([]byte("synced-external-user"), bcrypt.DefaultCost)
		if hashErr != nil {
			return nil, hashErr
		}
		role := u.Role
		switch role {
		case domain.RoleAdmin, domain.RoleSiteManager, domain.RoleOperator, domain.RoleUser, domain.RoleVisitor:
		default:
			role = domain.RoleVisitor
		}
		created := &domain.User{
			ID:           uuid.New(),
			Name:         strings.TrimSpace(u.Name),
			Email:        strings.TrimSpace(u.Email),
			Role:         role,
			PasswordHash: string(hash),
			CreatedAt:    time.Now().UTC(),
		}
		if created.Name == "" {
			created.Name = created.Email
		}
		if err := s.users.Create(ctx, created); err != nil {
			res.UsersSkipped++
			continue
		}
		userByEmail[emailKey] = created
		res.UsersCreated++
	}

	for _, a := range snapshot.Authorizations {
		u := userByEmail[strings.ToLower(strings.TrimSpace(a.UserEmail))]
		site := siteByName[strings.ToLower(strings.TrimSpace(a.SiteName))]
		if u == nil || site == nil {
			continue
		}
		var applyErr error
		if a.Kind == "site_manager" {
			applyErr = s.siteManagers.Grant(ctx, u.ID, site.ID)
		} else {
			applyErr = s.siteAccess.Grant(ctx, u.ID, site.ID)
		}
		if applyErr == nil {
			res.AuthorizationsApplied++
		}
	}

	invIDByToken := make(map[string]uuid.UUID)
	for _, inv := range snapshot.Invitations {
		if inv.Token == "" {
			res.InvitationsSkipped++
			continue
		}
		if _, err := s.invitations.GetByToken(ctx, inv.Token); err == nil {
			res.InvitationsSkipped++
			continue
		}
		inviter := userByEmail[strings.ToLower(strings.TrimSpace(inv.InviterEmail))]
		site := siteByName[strings.ToLower(strings.TrimSpace(inv.SiteName))]
		if inviter == nil || site == nil {
			res.InvitationsSkipped++
			continue
		}
		entity := &domain.Invitation{
			ID:           uuid.New(),
			SiteID:       site.ID,
			InviterID:    inviter.ID,
			VisitorName:  inv.VisitorName,
			VisitorEmail: inv.VisitorEmail,
			LicensePlate: inv.LicensePlate,
			ValidFrom:    inv.ValidFrom,
			ValidUntil:   inv.ValidUntil,
			Token:        inv.Token,
			Status:       inv.Status,
			CreatedAt:    inv.CreatedAt,
		}
		if entity.CreatedAt.IsZero() {
			entity.CreatedAt = time.Now().UTC()
		}
		if err := s.invitations.Create(ctx, entity); err != nil {
			res.InvitationsSkipped++
			continue
		}
		invIDByToken[inv.Token] = entity.ID
		res.InvitationsCreated++
	}

	for _, b := range snapshot.Bookings {
		if _, err := s.bookings.GetByID(ctx, b.ID); err == nil {
			res.BookingsSkipped++
			continue
		}
		site := siteByName[strings.ToLower(strings.TrimSpace(b.SiteName))]
		if site == nil || strings.TrimSpace(b.LicensePlate) == "" {
			res.BookingsSkipped++
			continue
		}
		vehicle, err := s.vehicles.Upsert(ctx, strings.TrimSpace(b.LicensePlate), nil)
		if err != nil {
			res.BookingsSkipped++
			continue
		}
		entity := &domain.Booking{
			ID:        b.ID,
			SiteID:    site.ID,
			VehicleID: vehicle.ID,
			SpotLabel: b.SpotLabel,
			StartAt:   b.StartAt,
			EndAt:     b.EndAt,
			Status:    b.Status,
			CreatedAt: b.CreatedAt,
		}
		if entity.ID == uuid.Nil {
			entity.ID = uuid.New()
		}
		if entity.CreatedAt.IsZero() {
			entity.CreatedAt = time.Now().UTC()
		}
		if !entity.EndAt.After(entity.StartAt) {
			res.BookingsSkipped++
			continue
		}
		if err := s.bookings.Create(ctx, entity); err != nil {
			res.BookingsSkipped++
			continue
		}
		res.BookingsCreated++
	}

	for _, sess := range snapshot.Sessions {
		if _, err := s.sessions.GetByID(ctx, sess.ID); err == nil {
			res.SessionsSkipped++
			continue
		}
		site := siteByName[strings.ToLower(strings.TrimSpace(sess.SiteName))]
		if site == nil || strings.TrimSpace(sess.LicensePlate) == "" || strings.TrimSpace(sess.EntryGateUnifiDoor) == "" {
			res.SessionsSkipped++
			continue
		}
		entryGate, err := s.gates.GetByUnifiDoorID(ctx, strings.TrimSpace(sess.EntryGateUnifiDoor))
		if err != nil {
			res.SessionsSkipped++
			continue
		}
		vehicle, err := s.vehicles.Upsert(ctx, strings.TrimSpace(sess.LicensePlate), nil)
		if err != nil {
			res.SessionsSkipped++
			continue
		}
		entity := &domain.ParkingSession{
			ID:             sess.ID,
			SiteID:         site.ID,
			EntryGateID:    entryGate.ID,
			VehicleID:      vehicle.ID,
			EntryAt:        sess.EntryAt,
			ExitAt:         sess.ExitAt,
			Status:         sess.Status,
			Source:         sess.Source,
			IdempotencyKey: sess.IdempotencyKey,
			CreatedAt:      sess.CreatedAt,
		}
		if entity.ID == uuid.Nil {
			entity.ID = uuid.New()
		}
		if entity.IdempotencyKey == "" {
			entity.IdempotencyKey = "sync:" + entity.ID.String()
		}
		if entity.CreatedAt.IsZero() {
			entity.CreatedAt = time.Now().UTC()
		}
		if entity.EntryAt.IsZero() {
			entity.EntryAt = entity.CreatedAt
		}
		if strings.TrimSpace(sess.ExitGateUnifiDoor) != "" {
			if exitGate, exitErr := s.gates.GetByUnifiDoorID(ctx, strings.TrimSpace(sess.ExitGateUnifiDoor)); exitErr == nil {
				entity.ExitGateID = &exitGate.ID
			}
		}
		if err := s.sessions.Create(ctx, entity); err != nil {
			res.SessionsSkipped++
			continue
		}
		res.SessionsCreated++
	}

	for _, evt := range snapshot.Audit {
		ae := &domain.AuditEvent{
			ID:           uuid.New(),
			EntityType:   evt.EntityType,
			EntityID:     uuid.New(),
			EventType:    evt.EventType,
			ActorType:    evt.ActorType,
			Payload:      evt.Payload,
			OccurredAt:   evt.OccurredAt,
			SourceSystem: "unifi-sync",
		}
		if ae.EntityType == "" {
			ae.EntityType = "sync"
		}
		if ae.EventType == "" {
			ae.EventType = "unifi.history.imported"
		}
		if ae.OccurredAt.IsZero() {
			ae.OccurredAt = time.Now().UTC()
		}
		if appendErr := s.audit.Append(ctx, ae); appendErr == nil {
			res.AuditImported++
		}
	}

	return res, nil
}
