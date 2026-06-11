// Package api wires together all HTTP handlers and the chi router.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"parking-system/internal/api/middleware"
	"parking-system/internal/config"
	"parking-system/internal/domain"
	"parking-system/internal/repository"
	"parking-system/internal/service"

	"github.com/go-chi/chi/v5"
	chimid "github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
)

// Services is the set of service dependencies injected into every handler.
type Services struct {
	Auth        service.AuthService
	Sites       service.SiteService
	Sessions    service.SessionService
	People      service.PeopleService
	Bookings    service.BookingService
	Invitations service.InvitationService
	Gates       service.GateService
	Audit       service.AuditService
	UnifiSync   service.UnifiSyncService
	// Simulator is optional. When non-nil (noop mode only), dev simulation
	// endpoints are registered at /api/v1/dev/simulate/*.
	Simulator LPRSimulator
}

// LPRSimulator is implemented by *noop.Adapter and allows injecting fake LPR events.
type LPRSimulator interface {
	SendLPR(plate, direction, unifiDoorID string)
}

// NewRouter builds and returns the chi router with all routes registered.
func NewRouter(cfg *config.Config, svc Services, log *slog.Logger) http.Handler {
	r := chi.NewRouter()

	r.Use(chimid.Recoverer)
	r.Use(middleware.RequestLogging(log))

	// Public endpoints
	r.Get("/health", healthHandler)
	r.Post("/api/v1/auth/login", loginHandler(svc.Auth))
	r.Get("/api/v1/invitations/accept/{token}", acceptInvitationHandler(svc.Invitations))

	// Authenticated routes
	r.Group(func(r chi.Router) {
		r.Use(middleware.RequireAuth(cfg.JWTSecret))

		// Sites
		r.Get("/api/v1/sites", listSitesHandler(svc.Sites))
		r.Post("/api/v1/sites", createSiteHandler(svc.Sites))
		r.Get("/api/v1/sites/{id}", getSiteHandler(svc.Sites))
		r.Get("/api/v1/sites/{id}/slot-metrics", getSiteSlotMetricsHandler(svc.Sites))
		r.Put("/api/v1/sites/{id}/capacity", updateSiteCapacityHandler(svc.Sites))
		r.Get("/api/v1/sites/{id}/unifi-config", getSiteUnifiConfigHandler(svc.Sites))
		r.Put("/api/v1/sites/{id}/unifi-config", updateSiteUnifiConfigHandler(svc.Sites))
		r.Get("/api/v1/sites/{id}/authorizations", listSiteAuthorizationsHandler(svc.Sites))
		r.Post("/api/v1/sites/{id}/authorizations", grantSiteAuthorizationHandler(svc.Sites))
		r.Delete("/api/v1/sites/{id}/authorizations/{user_id}", revokeSiteAuthorizationHandler(svc.Sites))

		// Sessions
		r.Get("/api/v1/sessions", listSessionsHandler(svc.Sessions, svc.Sites))
		r.Post("/api/v1/sessions", startSessionHandler(svc.Sessions))
		r.Get("/api/v1/sessions/{id}", getSessionHandler(svc.Sessions))
		r.Patch("/api/v1/sessions/{id}/end", endSessionHandler(svc.Sessions))
		r.Get("/api/v1/people", listPeopleHandler(svc.People, svc.Sites))
		r.Post("/api/v1/people/users/{user_id}/vehicles", createUserVehicleHandler(svc.People))
		r.Patch("/api/v1/people/vehicles/{vehicle_id}/license-plate", updateUserVehiclePlateHandler(svc.People))

		// Bookings
		r.Get("/api/v1/bookings", listBookingsHandler(svc.Bookings, svc.Sites))
		r.Post("/api/v1/bookings", createBookingHandler(svc.Bookings))
		r.Get("/api/v1/bookings/{id}", getBookingHandler(svc.Bookings))
		r.Delete("/api/v1/bookings/{id}", cancelBookingHandler(svc.Bookings))

		// Invitations
		r.Get("/api/v1/invitations", listInvitationsHandler(svc.Invitations))
		r.Post("/api/v1/invitations", createInvitationHandler(svc.Invitations))
		r.Get("/api/v1/invitations/{id}", getInvitationHandler(svc.Invitations))
		r.Delete("/api/v1/invitations/{id}", revokeInvitationHandler(svc.Invitations))

		// Gates
		r.Get("/api/v1/gates", listGatesHandler(svc.Gates, svc.Sites))
		r.Post("/api/v1/gates", createGateHandler(svc.Gates, svc.Sites))
		r.Get("/api/v1/gates/{id}", getGateHandler(svc.Gates))
		r.Post("/api/v1/gates/{id}/unlock", unlockGateHandler(svc.Gates))

		// Audit
		r.Get("/api/v1/audit", listAuditHandler(svc.Audit))

		if svc.UnifiSync != nil {
			r.Get("/api/v1/unifi/sync/export", exportUnifiSyncHandler(svc.UnifiSync))
			r.Post("/api/v1/unifi/sync/import", importUnifiSyncHandler(svc.UnifiSync))
		}

		// Admin only
		r.Group(func(r chi.Router) {
			r.Use(middleware.RequireRole(string(domain.RoleAdmin)))
			r.Post("/api/v1/auth/users", createUserHandler(svc.Auth))
		})

		// Dev simulation endpoints — only registered when a Simulator is provided (noop mode).
		if svc.Simulator != nil {
			log.Warn("dev simulation endpoints enabled — DO NOT use in production",
				"prefix", "/api/v1/dev")
			r.Post("/api/v1/dev/simulate/lpr", simulateLPRHandler(svc.Simulator))
		}
	})

	return r
}

// ── helpers ──────────────────────────────

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func parseUUID(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}

func actorID(r *http.Request) uuid.UUID {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		return uuid.Nil
	}
	rawSub, ok := claims["sub"]
	if !ok {
		return uuid.Nil
	}

	var sub string
	switch v := rawSub.(type) {
	case string:
		sub = v
	case []byte:
		sub = string(v)
	default:
		sub = fmt.Sprint(v)
	}

	id, err := uuid.Parse(sub)
	if err != nil {
		return uuid.Nil
	}
	return id
}

func actorRole(r *http.Request) domain.UserRole {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		return ""
	}
	rawRole, ok := claims["role"]
	if !ok {
		return ""
	}

	var role string
	switch v := rawRole.(type) {
	case string:
		role = v
	case []byte:
		role = string(v)
	default:
		role = fmt.Sprint(v)
	}
	return domain.UserRole(role)
}

func actorEmail(r *http.Request) string {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		return ""
	}
	rawEmail, ok := claims["email"]
	if !ok {
		return ""
	}

	switch v := rawEmail.(type) {
	case string:
		return v
	case []byte:
		return string(v)
	default:
		return fmt.Sprint(v)
	}
}

func authorizedSiteSet(ctx context.Context, sites service.SiteService, userID uuid.UUID, role domain.UserRole) (map[uuid.UUID]struct{}, error) {
	list, err := sites.ListSites(ctx, userID, role)
	if err != nil {
		return nil, err
	}
	set := make(map[uuid.UUID]struct{}, len(list))
	for _, s := range list {
		set[s.ID] = struct{}{}
	}
	return set, nil
}

func redactInvitationForRole(inv *domain.Invitation, role domain.UserRole) *domain.Invitation {
	if inv == nil || role == domain.RoleAdmin {
		return inv
	}
	copy := *inv
	copy.Token = ""
	return &copy
}

func redactInvitationListForRole(list []*domain.Invitation, role domain.UserRole) []*domain.Invitation {
	if role == domain.RoleAdmin {
		return list
	}
	out := make([]*domain.Invitation, 0, len(list))
	for _, inv := range list {
		out = append(out, redactInvitationForRole(inv, role))
	}
	return out
}

func redactPeopleForRole(list []*service.PersonRecord, role domain.UserRole) []*service.PersonRecord {
	if role == domain.RoleAdmin {
		return list
	}
	out := make([]*service.PersonRecord, 0, len(list))
	for _, person := range list {
		if person == nil {
			out = append(out, nil)
			continue
		}
		copy := *person
		copy.SessionID = uuid.Nil
		copy.VehicleID = uuid.Nil
		copy.UserID = nil
		copy.InvitationID = nil
		out = append(out, &copy)
	}
	return out
}

func redactVehicleForRole(v *domain.Vehicle, role domain.UserRole) *domain.Vehicle {
	if v == nil || role == domain.RoleAdmin {
		return v
	}
	copy := *v
	copy.ID = uuid.Nil
	copy.OwnerID = nil
	return &copy
}

func redactGateForRole(gate *domain.Gate, role domain.UserRole) *domain.Gate {
	if gate == nil || role == domain.RoleAdmin {
		return gate
	}
	copy := *gate
	copy.UnifiDeviceID = ""
	copy.UnifiDoorID = ""
	return &copy
}

func redactGateListForRole(list []*domain.Gate, role domain.UserRole) []*domain.Gate {
	if role == domain.RoleAdmin {
		return list
	}
	out := make([]*domain.Gate, 0, len(list))
	for _, g := range list {
		out = append(out, redactGateForRole(g, role))
	}
	return out
}

func httpStatusForError(err error) int {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, domain.ErrConflict),
		errors.Is(err, domain.ErrSessionAlreadyActive),
		errors.Is(err, domain.ErrBookingOverlap):
		return http.StatusConflict
	case errors.Is(err, domain.ErrUnauthorized):
		return http.StatusUnauthorized
	case errors.Is(err, domain.ErrForbidden):
		return http.StatusForbidden
	case errors.Is(err, domain.ErrInvitationInvalid):
		return http.StatusNotFound
	case errors.Is(err, domain.ErrInvitationExpired),
		errors.Is(err, domain.ErrInvitationRevoked):
		return http.StatusGone
	case errors.Is(err, domain.ErrInvalidInput):
		return http.StatusUnprocessableEntity
	case errors.Is(err, domain.ErrGateUnreachable):
		return http.StatusBadGateway
	default:
		return http.StatusInternalServerError
	}
}

// ── health ────────────────────────────────

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// ── auth ──────────────────────────────────

func loginHandler(auth service.AuthService) http.HandlerFunc {
	type request struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		token, user, err := auth.Login(r.Context(), req.Email, req.Password)
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"token": token, "user": user})
	}
}

func createUserHandler(auth service.AuthService) http.HandlerFunc {
	type request struct {
		Name     string          `json:"name"`
		Email    string          `json:"email"`
		Password string          `json:"password"`
		Role     domain.UserRole `json:"role"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		user, err := auth.CreateUser(r.Context(), req.Name, req.Email, req.Password, req.Role)
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, user)
	}
}

// ── sites ─────────────────────────────────

func listSitesHandler(sites service.SiteService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		list, err := sites.ListSites(r.Context(), actorID(r), actorRole(r))
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusOK, list)
	}
}

func getSiteHandler(sites service.SiteService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := parseUUID(chi.URLParam(r, "id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid id")
			return
		}
		authorized, err := sites.IsAuthorized(r.Context(), actorID(r), id, actorRole(r))
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		if !authorized {
			writeError(w, http.StatusForbidden, domain.ErrForbidden.Error())
			return
		}
		site, err := sites.GetSite(r.Context(), id)
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusOK, site)
	}
}

func createSiteHandler(sites service.SiteService) http.HandlerFunc {
	type request struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		TotalSlots  int    `json:"total_slots"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		if actorRole(r) != domain.RoleAdmin {
			writeError(w, http.StatusForbidden, domain.ErrForbidden.Error())
			return
		}

		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if req.Name == "" {
			writeError(w, http.StatusUnprocessableEntity, "name is required")
			return
		}
		site, err := sites.CreateSite(r.Context(), req.Name, req.Description, req.TotalSlots)
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, site)
	}
}

func updateSiteCapacityHandler(sites service.SiteService) http.HandlerFunc {
	type request struct {
		TotalSlots int `json:"total_slots"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		siteID, err := parseUUID(chi.URLParam(r, "id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid id")
			return
		}

		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		if actorRole(r) != domain.RoleAdmin {
			writeError(w, http.StatusForbidden, domain.ErrForbidden.Error())
			return
		}

		if err := sites.UpdateCapacity(r.Context(), siteID, req.TotalSlots); err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"site_id": siteID, "total_slots": req.TotalSlots})
	}
}

func getSiteUnifiConfigHandler(sites service.SiteService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		siteID, err := parseUUID(chi.URLParam(r, "id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid id")
			return
		}

		cfg, err := sites.GetUnifiConfig(r.Context(), actorID(r), siteID, actorRole(r))
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"site_id":                  cfg.SiteID,
			"unifi_url":                cfg.UnifiURL,
			"unifi_api_base_url":       cfg.UnifiAPIBaseURL,
			"unifi_ws_url":             cfg.UnifiWSURL,
			"unifi_unlock_url_template": cfg.UnifiUnlockURLTemplate,
			"unifi_api_token_set":      cfg.UnifiAPIToken != "",
		})
	}
}

func updateSiteUnifiConfigHandler(sites service.SiteService) http.HandlerFunc {
	type request struct {
		UnifiURL               string `json:"unifi_url"`
		UnifiAPIToken          string `json:"unifi_api_token"`
		UnifiAPIBaseURL        string `json:"unifi_api_base_url"`
		UnifiWSURL             string `json:"unifi_ws_url"`
		UnifiUnlockURLTemplate string `json:"unifi_unlock_url_template"`
	}

	return func(w http.ResponseWriter, r *http.Request) {
		siteID, err := parseUUID(chi.URLParam(r, "id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid id")
			return
		}

		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		cfg := &domain.SiteUnifiConfig{
			SiteID:                 siteID,
			UnifiURL:               strings.TrimSpace(req.UnifiURL),
			UnifiAPIToken:          strings.TrimSpace(req.UnifiAPIToken),
			UnifiAPIBaseURL:        strings.TrimSpace(req.UnifiAPIBaseURL),
			UnifiWSURL:             strings.TrimSpace(req.UnifiWSURL),
			UnifiUnlockURLTemplate: strings.TrimSpace(req.UnifiUnlockURLTemplate),
		}

		if err := sites.UpdateUnifiConfig(r.Context(), actorID(r), actorRole(r), cfg); err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{"site_id": siteID, "updated": true})
	}
}

func getSiteSlotMetricsHandler(sites service.SiteService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		siteID, err := parseUUID(chi.URLParam(r, "id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid id")
			return
		}

		now := time.Now().UTC()
		from := now
		until := now.Add(24 * time.Hour)

		if q := r.URL.Query().Get("from"); q != "" {
			if t, err := time.Parse(time.RFC3339, q); err == nil {
				from = t
			} else {
				writeError(w, http.StatusBadRequest, "invalid from; must be RFC3339")
				return
			}
		}
		if q := r.URL.Query().Get("until"); q != "" {
			if t, err := time.Parse(time.RFC3339, q); err == nil {
				until = t
			} else {
				writeError(w, http.StatusBadRequest, "invalid until; must be RFC3339")
				return
			}
		}

		metrics, err := sites.GetSlotMetrics(r.Context(), service.SlotMetricsRequest{
			SiteID:    siteID,
			From:      from,
			Until:     until,
			ActorID:   actorID(r),
			ActorRole: actorRole(r),
		})
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusOK, metrics)
	}
}

func listSiteAuthorizationsHandler(sites service.SiteService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		siteID, err := parseUUID(chi.URLParam(r, "id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid id")
			return
		}
		ids, err := sites.ListAuthorizedUserIDs(r.Context(), actorID(r), siteID, actorRole(r))
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"site_id": siteID, "user_ids": ids})
	}
}

func grantSiteAuthorizationHandler(sites service.SiteService) http.HandlerFunc {
	type request struct {
		UserID uuid.UUID `json:"user_id"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		siteID, err := parseUUID(chi.URLParam(r, "id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid id")
			return
		}
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if err := sites.GrantAccess(r.Context(), actorID(r), req.UserID, siteID, actorRole(r)); err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"site_id": siteID, "user_id": req.UserID})
	}
}

func revokeSiteAuthorizationHandler(sites service.SiteService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		siteID, err := parseUUID(chi.URLParam(r, "id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid site id")
			return
		}
		userID, err := parseUUID(chi.URLParam(r, "user_id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid user id")
			return
		}
		if err := sites.RevokeAccess(r.Context(), actorID(r), userID, siteID, actorRole(r)); err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// ── sessions ──────────────────────────────

func listSessionsHandler(sessions service.SessionService, sites service.SiteService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		filter := repository.SessionFilter{Limit: 50}
		if actorRole(r) == domain.RoleUser {
			aID := actorID(r)
			filter.OwnerID = &aID
		}
		list, err := sessions.ListSessions(r.Context(), filter)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		siteSet, err := authorizedSiteSet(r.Context(), sites, actorID(r), actorRole(r))
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		filtered := make([]*domain.ParkingSession, 0, len(list))
		for _, sess := range list {
			if _, ok := siteSet[sess.SiteID]; ok {
				filtered = append(filtered, sess)
			}
		}

		list = filtered
		writeJSON(w, http.StatusOK, list)
	}
}

func startSessionHandler(sessions service.SessionService) http.HandlerFunc {
	type request struct {
		LicensePlate string    `json:"license_plate"`
		EntryGateID  uuid.UUID `json:"entry_gate_id"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		sess, err := sessions.StartSession(r.Context(), service.StartSessionRequest{
			LicensePlate: req.LicensePlate,
			EntryGateID:  req.EntryGateID,
			Source:       domain.SourceManual,
			ActorID:      actorID(r),
		})
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, sess)
	}
}

func getSessionHandler(sessions service.SessionService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := parseUUID(chi.URLParam(r, "id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid id")
			return
		}
		sess, err := sessions.GetSession(r.Context(), id)
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusOK, sess)
	}
}

func endSessionHandler(sessions service.SessionService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := parseUUID(chi.URLParam(r, "id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid id")
			return
		}
		sess, err := sessions.EndSession(r.Context(), id, actorID(r))
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusOK, sess)
	}
}

func listPeopleHandler(people service.PeopleService, sites service.SiteService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if people == nil {
			writeError(w, http.StatusNotFound, "people endpoint is not configured")
			return
		}
		role := actorRole(r)
		if role != domain.RoleAdmin && role != domain.RoleSiteManager {
			writeError(w, http.StatusForbidden, domain.ErrForbidden.Error())
			return
		}

		authorizedSet, err := authorizedSiteSet(r.Context(), sites, actorID(r), role)
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}

		var siteID *uuid.UUID
		if q := strings.TrimSpace(r.URL.Query().Get("site_id")); q != "" {
			parsed, parseErr := parseUUID(q)
			if parseErr != nil {
				writeError(w, http.StatusBadRequest, "invalid site_id")
				return
			}
			siteID = &parsed
		}

		var status *domain.SessionStatus
		if q := strings.TrimSpace(r.URL.Query().Get("status")); q != "" {
			s := domain.SessionStatus(q)
			if s != domain.SessionActive && s != domain.SessionCompleted {
				writeError(w, http.StatusBadRequest, "invalid status")
				return
			}
			status = &s
		}

		var from *time.Time
		if q := strings.TrimSpace(r.URL.Query().Get("from")); q != "" {
			t, parseErr := time.Parse(time.RFC3339, q)
			if parseErr != nil {
				writeError(w, http.StatusBadRequest, "invalid from; must be RFC3339")
				return
			}
			from = &t
		}

		var until *time.Time
		if q := strings.TrimSpace(r.URL.Query().Get("until")); q != "" {
			t, parseErr := time.Parse(time.RFC3339, q)
			if parseErr != nil {
				writeError(w, http.StatusBadRequest, "invalid until; must be RFC3339")
				return
			}
			until = &t
		}

		list, err := people.ListPeople(r.Context(), service.PeopleFilter{
			ActorRole:     role,
			AuthorizedSet: authorizedSet,
			SiteID:        siteID,
			Name:          strings.TrimSpace(r.URL.Query().Get("name")),
			LicensePlate:  strings.TrimSpace(r.URL.Query().Get("license_plate")),
			Status:        status,
			From:          from,
			Until:         until,
			Limit:         200,
		})
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}

		writeJSON(w, http.StatusOK, list)
	}
}

func updateUserVehiclePlateHandler(people service.PeopleService) http.HandlerFunc {
	type request struct {
		LicensePlate string `json:"license_plate"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		if people == nil {
			writeError(w, http.StatusNotFound, "people endpoint is not configured")
			return
		}
		role := actorRole(r)
		if role != domain.RoleAdmin && role != domain.RoleSiteManager && role != domain.RoleUser {
			writeError(w, http.StatusForbidden, domain.ErrForbidden.Error())
			return
		}

		vehicleID, err := parseUUID(chi.URLParam(r, "vehicle_id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid vehicle id")
			return
		}

		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		vehicle, err := people.UpdateUserVehiclePlate(r.Context(), service.UpdateUserVehiclePlateRequest{
			VehicleID:    vehicleID,
			LicensePlate: req.LicensePlate,
			ActorID:      actorID(r),
			ActorRole:    role,
		})
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}

		writeJSON(w, http.StatusOK, redactVehicleForRole(vehicle, role))
	}
}

func createUserVehicleHandler(people service.PeopleService) http.HandlerFunc {
	type request struct {
		LicensePlate string `json:"license_plate"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		if people == nil {
			writeError(w, http.StatusNotFound, "people endpoint is not configured")
			return
		}

		role := actorRole(r)
		if role != domain.RoleAdmin && role != domain.RoleSiteManager && role != domain.RoleUser {
			writeError(w, http.StatusForbidden, domain.ErrForbidden.Error())
			return
		}

		userID, err := parseUUID(chi.URLParam(r, "user_id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid user id")
			return
		}

		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		vehicle, err := people.CreateUserVehicle(r.Context(), service.CreateUserVehicleRequest{
			UserID:       userID,
			LicensePlate: req.LicensePlate,
			ActorID:      actorID(r),
			ActorRole:    role,
		})
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}

		writeJSON(w, http.StatusCreated, redactVehicleForRole(vehicle, role))
	}
}

// ── bookings ──────────────────────────────

func listBookingsHandler(bookings service.BookingService, sites service.SiteService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		filter := repository.BookingFilter{Limit: 50}
		if actorRole(r) == domain.RoleUser {
			aID := actorID(r)
			filter.OwnerID = &aID
		}
		list, err := bookings.ListBookings(r.Context(), filter)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}

		siteSet, err := authorizedSiteSet(r.Context(), sites, actorID(r), actorRole(r))
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		filtered := make([]*domain.Booking, 0, len(list))
		for _, b := range list {
			if _, ok := siteSet[b.SiteID]; ok {
				filtered = append(filtered, b)
			}
		}

		list = filtered
		writeJSON(w, http.StatusOK, list)
	}
}

func createBookingHandler(bookings service.BookingService) http.HandlerFunc {
	type request struct {
		VehicleID uuid.UUID `json:"vehicle_id"`
		LicensePlate string `json:"license_plate"`
		SiteID    uuid.UUID `json:"site_id"`
		SpotLabel string    `json:"spot_label"`
		StartAt   time.Time `json:"start_at"`
		EndAt     time.Time `json:"end_at"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		b, err := bookings.CreateBooking(r.Context(), service.CreateBookingRequest{
			VehicleID:    req.VehicleID,
			LicensePlate: req.LicensePlate,
			SiteID:       req.SiteID,
			SpotLabel:    req.SpotLabel,
			StartAt:      req.StartAt,
			EndAt:        req.EndAt,
			ActorID:      actorID(r),
			ActorRole:    actorRole(r),
		})
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, b)
	}
}

func getBookingHandler(bookings service.BookingService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := parseUUID(chi.URLParam(r, "id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid id")
			return
		}
		b, err := bookings.GetBooking(r.Context(), id)
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusOK, b)
	}
}

func cancelBookingHandler(bookings service.BookingService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := parseUUID(chi.URLParam(r, "id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid id")
			return
		}
		if err := bookings.CancelBooking(r.Context(), id, actorID(r)); err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// ── invitations ───────────────────────────

func listInvitationsHandler(invitations service.InvitationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		filter := repository.InvitationFilter{Limit: 50}
		switch actorRole(r) {
		case domain.RoleVisitor:
			email := actorEmail(r)
			if email == "" {
				writeError(w, http.StatusForbidden, domain.ErrForbidden.Error())
				return
			}
			filter.VisitorEmail = &email
		case domain.RoleUser:
			aID := actorID(r)
			email := actorEmail(r)
			if email == "" {
				writeError(w, http.StatusForbidden, domain.ErrForbidden.Error())
				return
			}
			filter.InviterID = &aID
			filter.VisitorEmail = &email
			filter.OwnedByActor = true
		}

		list, err := invitations.ListInvitations(r.Context(), filter)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, redactInvitationListForRole(list, actorRole(r)))
	}
}

func createInvitationHandler(invitations service.InvitationService) http.HandlerFunc {
	type request struct {
		LicensePlate string    `json:"license_plate"`
		SiteID       uuid.UUID `json:"site_id"`
		ValidFrom    time.Time `json:"valid_from"`
		ValidUntil   time.Time `json:"valid_until"`
		VisitorName  string    `json:"visitor_name"`
		VisitorEmail string    `json:"visitor_email"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		inv, err := invitations.CreateInvitation(r.Context(), service.CreateInvitationRequest{
			LicensePlate: req.LicensePlate,
			SiteID:       req.SiteID,
			ValidFrom:    req.ValidFrom,
			ValidUntil:   req.ValidUntil,
			VisitorName:  req.VisitorName,
			VisitorEmail: req.VisitorEmail,
			ActorID:      actorID(r),
			ActorRole:    actorRole(r),
		})
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, redactInvitationForRole(inv, actorRole(r)))
	}
}

func getInvitationHandler(invitations service.InvitationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := parseUUID(chi.URLParam(r, "id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid id")
			return
		}
		inv, err := invitations.GetInvitation(r.Context(), id)
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusOK, redactInvitationForRole(inv, actorRole(r)))
	}
}

func revokeInvitationHandler(invitations service.InvitationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := parseUUID(chi.URLParam(r, "id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid id")
			return
		}
		if err := invitations.RevokeInvitation(r.Context(), id, actorID(r)); err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func acceptInvitationHandler(invitations service.InvitationService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := chi.URLParam(r, "token")
		inv, err := invitations.AcceptInvitation(r.Context(), token)
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusOK, redactInvitationForRole(inv, domain.RoleVisitor))
	}
}

// ── gates ─────────────────────────────────

func createGateHandler(gates service.GateService, sites service.SiteService) http.HandlerFunc {
	type request struct {
		SiteID        uuid.UUID            `json:"site_id"`
		Name          string               `json:"name"`
		UnifiDeviceID string               `json:"unifi_device_id"`
		UnifiDoorID   string               `json:"unifi_door_id"`
		Direction     domain.GateDirection `json:"direction"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		if actorRole(r) != domain.RoleSiteManager && actorRole(r) != domain.RoleAdmin {
			writeError(w, http.StatusForbidden, domain.ErrForbidden.Error())
			return
		}

		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if req.Name == "" || req.UnifiDoorID == "" || req.SiteID == uuid.Nil {
			writeError(w, http.StatusUnprocessableEntity, "site_id, name and unifi_door_id are required")
			return
		}
		if req.Direction == "" {
			req.Direction = domain.DirectionBoth
		}

		authorized, err := sites.IsAuthorized(r.Context(), actorID(r), req.SiteID, actorRole(r))
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		if !authorized {
			writeError(w, http.StatusForbidden, domain.ErrForbidden.Error())
			return
		}

		gate, err := gates.CreateGate(r.Context(), req.SiteID, req.Name, req.UnifiDeviceID, req.UnifiDoorID, req.Direction)
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, redactGateForRole(gate, actorRole(r)))
	}
}

func listGatesHandler(gates service.GateService, sites service.SiteService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		siteIDStr := r.URL.Query().Get("site_id")
		siteID, err := parseUUID(siteIDStr)
		if err != nil {
			writeError(w, http.StatusBadRequest, "site_id query param required")
			return
		}
		authorized, err := sites.IsAuthorized(r.Context(), actorID(r), siteID, actorRole(r))
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		if !authorized {
			writeError(w, http.StatusForbidden, domain.ErrForbidden.Error())
			return
		}
		list, err := gates.ListGates(r.Context(), siteID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, redactGateListForRole(list, actorRole(r)))
	}
}

func getGateHandler(gates service.GateService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := parseUUID(chi.URLParam(r, "id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid id")
			return
		}
		gate, err := gates.GetGate(r.Context(), id)
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusOK, redactGateForRole(gate, actorRole(r)))
	}
}

func unlockGateHandler(gates service.GateService) http.HandlerFunc {
	type request struct {
		Reason string `json:"reason"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		// Operators only
		if actorRole(r) != domain.RoleOperator && actorRole(r) != domain.RoleAdmin {
			writeError(w, http.StatusForbidden, domain.ErrForbidden.Error())
			return
		}

		id, err := parseUUID(chi.URLParam(r, "id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid id")
			return
		}
		var req request
		_ = json.NewDecoder(r.Body).Decode(&req)
		action, err := gates.UnlockGate(r.Context(), id, actorID(r), req.Reason)
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusOK, action)
	}
}

// ── audit ─────────────────────────────────

func listAuditHandler(audit service.AuditService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if actorRole(r) != domain.RoleAdmin {
			writeError(w, http.StatusForbidden, domain.ErrForbidden.Error())
			return
		}

		list, err := audit.List(r.Context(), repository.AuditFilter{Limit: 100})
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, list)
	}
}

func exportUnifiSyncHandler(sync service.UnifiSyncService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if actorRole(r) != domain.RoleAdmin {
			writeError(w, http.StatusForbidden, domain.ErrForbidden.Error())
			return
		}

		var from *time.Time
		var to *time.Time
		if q := r.URL.Query().Get("from"); q != "" {
			t, err := time.Parse(time.RFC3339, q)
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid from; must be RFC3339")
				return
			}
			from = &t
		}
		if q := r.URL.Query().Get("to"); q != "" {
			t, err := time.Parse(time.RFC3339, q)
			if err != nil {
				writeError(w, http.StatusBadRequest, "invalid to; must be RFC3339")
				return
			}
			to = &t
		}

		snapshot, err := sync.ExportSnapshot(r.Context(), service.UnifiExportRequest{From: from, To: to})
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusOK, snapshot)
	}
}

func importUnifiSyncHandler(sync service.UnifiSyncService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if actorRole(r) != domain.RoleAdmin {
			writeError(w, http.StatusForbidden, domain.ErrForbidden.Error())
			return
		}

		var snapshot service.UnifiSnapshot
		if err := json.NewDecoder(r.Body).Decode(&snapshot); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		res, err := sync.ImportSnapshot(r.Context(), snapshot)
		if err != nil {
			writeError(w, httpStatusForError(err), err.Error())
			return
		}
		writeJSON(w, http.StatusOK, res)
	}
}

// ── dev simulation ────────────────────────

// simulateLPRHandler injects a fake LPR event through the noop adapter,
// causing the full session pipeline (vehicle upsert → active-session check →
// booking linkage → session create/close) to execute as if a real camera fired.
//
// POST /api/v1/dev/simulate/lpr
//
//	{
//	  "license_plate": "ABC-123",
//	  "direction":     "entry",        // "entry" | "exit"
//	  "unifi_door_id": "<uuid or any>" // must match a gate.unifi_door_id row in DB
//	}
func simulateLPRHandler(sim LPRSimulator) http.HandlerFunc {
	type request struct {
		LicensePlate string `json:"license_plate"`
		Direction    string `json:"direction"`
		UnifiDoorID  string `json:"unifi_door_id"`
	}
	return func(w http.ResponseWriter, r *http.Request) {
		role := actorRole(r)
		if role != domain.RoleAdmin && role != domain.RoleOperator {
			writeError(w, http.StatusForbidden, domain.ErrForbidden.Error())
			return
		}
		var req request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}
		if req.LicensePlate == "" {
			writeError(w, http.StatusUnprocessableEntity, "license_plate is required")
			return
		}
		if req.Direction != "entry" && req.Direction != "exit" {
			writeError(w, http.StatusUnprocessableEntity, `direction must be "entry" or "exit"`)
			return
		}
		if req.UnifiDoorID == "" {
			writeError(w, http.StatusUnprocessableEntity, "unifi_door_id is required")
			return
		}

		sim.SendLPR(req.LicensePlate, req.Direction, req.UnifiDoorID)
		writeJSON(w, http.StatusAccepted, map[string]string{
			"status":        "queued",
			"license_plate": req.LicensePlate,
			"direction":     req.Direction,
			"unifi_door_id": req.UnifiDoorID,
		})
	}
}
