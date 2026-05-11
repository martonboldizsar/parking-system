package service

import (
	"context"
	"strings"
	"time"

	"parking-system/internal/domain"
	"parking-system/internal/repository"

	"github.com/google/uuid"
)

type PersonType string

const (
	PersonTypeUser    PersonType = "user"
	PersonTypeVisitor PersonType = "visitor"
)

type PeopleService interface {
	ListPeople(ctx context.Context, req PeopleFilter) ([]*PersonRecord, error)
	UpdateUserVehiclePlate(ctx context.Context, req UpdateUserVehiclePlateRequest) (*domain.Vehicle, error)
}

type PeopleFilter struct {
	ActorRole     domain.UserRole
	AuthorizedSet map[uuid.UUID]struct{}
	SiteID        *uuid.UUID
	Name          string
	LicensePlate  string
	Status        *domain.SessionStatus
	From          *time.Time
	Until         *time.Time
	Limit         int
}

type PersonRecord struct {
	SessionID      uuid.UUID            `json:"session_id"`
	SiteID         uuid.UUID            `json:"site_id"`
	VehicleID      uuid.UUID            `json:"vehicle_id"`
	UserID         *uuid.UUID           `json:"user_id,omitempty"`
	InvitationID   *uuid.UUID           `json:"invitation_id,omitempty"`
	Type           PersonType           `json:"type"`
	Name           string               `json:"name"`
	Email          string               `json:"email,omitempty"`
	LicensePlate   string               `json:"license_plate"`
	EntryAt        time.Time            `json:"entry_at"`
	ExitAt         *time.Time           `json:"exit_at,omitempty"`
	SessionStatus  domain.SessionStatus `json:"session_status"`
	SessionSource  domain.SessionSource `json:"session_source"`
}

type UpdateUserVehiclePlateRequest struct {
	VehicleID     uuid.UUID
	LicensePlate  string
	ActorID       uuid.UUID
	ActorRole     domain.UserRole
}

type peopleService struct {
	sessions    repository.SessionRepository
	vehicles    repository.VehicleRepository
	users       repository.UserRepository
	invitations repository.InvitationRepository
	siteAccess  repository.SiteAuthorizationRepository
	siteManagers repository.SiteManagerRepository
}

func NewPeopleService(
	sessions repository.SessionRepository,
	vehicles repository.VehicleRepository,
	users repository.UserRepository,
	invitations repository.InvitationRepository,
	siteAccess repository.SiteAuthorizationRepository,
	siteManagers repository.SiteManagerRepository,
) PeopleService {
	return &peopleService{
		sessions:    sessions,
		vehicles:    vehicles,
		users:       users,
		invitations: invitations,
		siteAccess:  siteAccess,
		siteManagers: siteManagers,
	}
}

func (s *peopleService) UpdateUserVehiclePlate(ctx context.Context, req UpdateUserVehiclePlateRequest) (*domain.Vehicle, error) {
	if req.ActorID == uuid.Nil {
		return nil, domain.ErrUnauthorized
	}
	plate := strings.ToUpper(strings.TrimSpace(req.LicensePlate))
	if plate == "" {
		return nil, domain.ErrInvalidInput
	}

	vehicle, err := s.vehicles.GetByID(ctx, req.VehicleID)
	if err != nil {
		return nil, err
	}
	if vehicle.OwnerID == nil {
		return nil, domain.ErrForbidden
	}

	switch req.ActorRole {
	case domain.RoleAdmin:
		// allowed
	case domain.RoleUser:
		if *vehicle.OwnerID != req.ActorID {
			return nil, domain.ErrForbidden
		}
	case domain.RoleSiteManager:
		managerSiteIDs, err := s.siteManagers.ListSiteIDsByManager(ctx, req.ActorID)
		if err != nil {
			return nil, err
		}
		ownerSiteIDs, err := s.siteAccess.ListSiteIDsByUser(ctx, *vehicle.OwnerID)
		if err != nil {
			return nil, err
		}
		if !hasSiteIntersection(managerSiteIDs, ownerSiteIDs) {
			return nil, domain.ErrForbidden
		}
	default:
		return nil, domain.ErrForbidden
	}

	updated, err := s.vehicles.UpdateLicensePlate(ctx, req.VehicleID, plate)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate key") {
			return nil, domain.ErrConflict
		}
		return nil, err
	}
	return updated, nil
}

func (s *peopleService) ListPeople(ctx context.Context, req PeopleFilter) ([]*PersonRecord, error) {
	if req.ActorRole != domain.RoleAdmin && req.ActorRole != domain.RoleSiteManager {
		return nil, domain.ErrForbidden
	}

	if req.SiteID != nil {
		if _, ok := req.AuthorizedSet[*req.SiteID]; !ok {
			return nil, domain.ErrForbidden
		}
	}

	limit := req.Limit
	if limit <= 0 || limit > 500 {
		limit = 200
	}

	sessionFilter := repository.SessionFilter{
		SiteID:  req.SiteID,
		Status:  req.Status,
		From:    req.From,
		Until:   req.Until,
		Limit:   limit,
		Offset:  0,
	}
	sessions, err := s.sessions.List(ctx, sessionFilter)
	if err != nil {
		return nil, err
	}

	nameNeedle := strings.ToLower(strings.TrimSpace(req.Name))
	plateNeedle := strings.ToLower(strings.TrimSpace(req.LicensePlate))

	vehicleCache := map[uuid.UUID]*domain.Vehicle{}
	userCache := map[uuid.UUID]*domain.User{}
	invitationCache := map[uuid.UUID]*domain.Invitation{}

	out := make([]*PersonRecord, 0, len(sessions))
	for _, sess := range sessions {
		if _, ok := req.AuthorizedSet[sess.SiteID]; !ok {
			continue
		}

		if plateNeedle != "" && !strings.Contains(strings.ToLower(sess.LicensePlate), plateNeedle) {
			continue
		}

		rec := &PersonRecord{
			SessionID:     sess.ID,
			SiteID:        sess.SiteID,
			VehicleID:     sess.VehicleID,
			InvitationID:  sess.InvitationID,
			Type:          PersonTypeVisitor,
			Name:          "Visitor",
			LicensePlate:  sess.LicensePlate,
			EntryAt:       sess.EntryAt,
			ExitAt:        sess.ExitAt,
			SessionStatus: sess.Status,
			SessionSource: sess.Source,
		}

		vehicle := vehicleCache[sess.VehicleID]
		if vehicle == nil {
			if v, vErr := s.vehicles.GetByID(ctx, sess.VehicleID); vErr == nil {
				vehicle = v
				vehicleCache[sess.VehicleID] = v
			}
		}

		if vehicle != nil && vehicle.OwnerID != nil {
			u := userCache[*vehicle.OwnerID]
			if u == nil {
				if fetched, uErr := s.users.GetByID(ctx, *vehicle.OwnerID); uErr == nil {
					u = fetched
					userCache[*vehicle.OwnerID] = fetched
				}
			}
			if u != nil {
				rec.Type = PersonTypeUser
				rec.UserID = &u.ID
				rec.Name = u.Name
				rec.Email = u.Email
			}
		}

		if rec.Type == PersonTypeVisitor && sess.InvitationID != nil {
			inv := invitationCache[*sess.InvitationID]
			if inv == nil {
				if fetched, invErr := s.invitations.GetByID(ctx, *sess.InvitationID); invErr == nil {
					inv = fetched
					invitationCache[*sess.InvitationID] = fetched
				}
			}
			if inv != nil {
				if strings.TrimSpace(inv.VisitorName) != "" {
					rec.Name = inv.VisitorName
				}
				rec.Email = inv.VisitorEmail
			}
		}

		if nameNeedle != "" &&
			!strings.Contains(strings.ToLower(rec.Name), nameNeedle) &&
			!strings.Contains(strings.ToLower(rec.Email), nameNeedle) {
			continue
		}

		out = append(out, rec)
	}

	return out, nil
}

func hasSiteIntersection(a []uuid.UUID, b []uuid.UUID) bool {
	if len(a) == 0 || len(b) == 0 {
		return false
	}
	set := make(map[uuid.UUID]struct{}, len(a))
	for _, id := range a {
		set[id] = struct{}{}
	}
	for _, id := range b {
		if _, ok := set[id]; ok {
			return true
		}
	}
	return false
}
