package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sort"
	"testing"
	"time"

	"parking-system/internal/config"
	"parking-system/internal/domain"
	"parking-system/internal/event"
	"parking-system/internal/repository"
	"parking-system/internal/service"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type fakeSiteService struct {
	sites            map[uuid.UUID]*domain.Site
	authorizedBySite map[uuid.UUID]map[uuid.UUID]bool
}

type fakeGateService struct {
	gates []*domain.Gate
}

func (f *fakeGateService) CreateGate(ctx context.Context, siteID uuid.UUID, name, unifiDeviceID, unifiDoorID string, direction domain.GateDirection) (*domain.Gate, error) {
	g := &domain.Gate{
		ID:            uuid.New(),
		SiteID:        siteID,
		Name:          name,
		UnifiDeviceID: unifiDeviceID,
		UnifiDoorID:   unifiDoorID,
		Direction:     direction,
		Status:        domain.GateStatusUnknown,
		CreatedAt:     time.Now().UTC(),
	}
	f.gates = append(f.gates, g)
	return g, nil
}

func (f *fakeGateService) UnlockGate(ctx context.Context, gateID, operatorID uuid.UUID, reason string) (*domain.GateAction, error) {
	return &domain.GateAction{ID: uuid.New(), GateID: gateID, Status: domain.GateActionSent}, nil
}

func (f *fakeGateService) GetGate(ctx context.Context, id uuid.UUID) (*domain.Gate, error) {
	for _, g := range f.gates {
		if g.ID == id {
			return g, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (f *fakeGateService) ListGates(ctx context.Context, siteID uuid.UUID) ([]*domain.Gate, error) {
	out := make([]*domain.Gate, 0, len(f.gates))
	for _, g := range f.gates {
		if g.SiteID == siteID {
			out = append(out, g)
		}
	}
	return out, nil
}

func (f *fakeGateService) UpdateGateStatus(ctx context.Context, id uuid.UUID, status domain.GateStatus) error {
	for _, g := range f.gates {
		if g.ID == id {
			g.Status = status
			return nil
		}
	}
	return domain.ErrNotFound
}

func newFakeSiteService() *fakeSiteService {
	return &fakeSiteService{
		sites:            map[uuid.UUID]*domain.Site{},
		authorizedBySite: map[uuid.UUID]map[uuid.UUID]bool{},
	}
}

func (f *fakeSiteService) CreateSite(ctx context.Context, name, description string, totalSlots int) (*domain.Site, error) {
	s := &domain.Site{ID: uuid.New(), Name: name, Description: description, TotalSlots: totalSlots, CreatedAt: time.Now().UTC()}
	f.sites[s.ID] = s
	return s, nil
}

func (f *fakeSiteService) ListSites(ctx context.Context, actorID uuid.UUID, actorRole domain.UserRole) ([]*domain.Site, error) {
	out := []*domain.Site{}
	if actorRole == domain.RoleAdmin {
		for _, s := range f.sites {
			out = append(out, s)
		}
		return out, nil
	}
	for siteID, users := range f.authorizedBySite {
		if users[actorID] {
			if s, ok := f.sites[siteID]; ok {
				out = append(out, s)
			}
		}
	}
	return out, nil
}

func (f *fakeSiteService) GetSite(ctx context.Context, id uuid.UUID) (*domain.Site, error) {
	s, ok := f.sites[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return s, nil
}

func (f *fakeSiteService) UpdateCapacity(ctx context.Context, siteID uuid.UUID, totalSlots int) error {
	s, ok := f.sites[siteID]
	if !ok {
		return domain.ErrNotFound
	}
	if totalSlots < 0 {
		return domain.ErrInvalidInput
	}
	s.TotalSlots = totalSlots
	return nil
}

func (f *fakeSiteService) GetUnifiConfig(ctx context.Context, actorID, siteID uuid.UUID, actorRole domain.UserRole) (*domain.SiteUnifiConfig, error) {
	if actorRole != domain.RoleAdmin {
		return nil, domain.ErrForbidden
	}
	if _, ok := f.sites[siteID]; !ok {
		return nil, domain.ErrNotFound
	}
	return &domain.SiteUnifiConfig{SiteID: siteID}, nil
}

func (f *fakeSiteService) UpdateUnifiConfig(ctx context.Context, actorID uuid.UUID, actorRole domain.UserRole, cfg *domain.SiteUnifiConfig) error {
	if actorRole != domain.RoleAdmin {
		return domain.ErrForbidden
	}
	if cfg == nil || cfg.SiteID == uuid.Nil {
		return domain.ErrInvalidInput
	}
	if _, ok := f.sites[cfg.SiteID]; !ok {
		return domain.ErrNotFound
	}
	return nil
}

func (f *fakeSiteService) IsAuthorized(ctx context.Context, actorID, siteID uuid.UUID, actorRole domain.UserRole) (bool, error) {
	if actorRole == domain.RoleAdmin {
		return true, nil
	}
	return f.authorizedBySite[siteID][actorID], nil
}

func (f *fakeSiteService) GrantAccess(ctx context.Context, actorID, userID, siteID uuid.UUID, actorRole domain.UserRole) error {
	if actorRole != domain.RoleAdmin {
		return domain.ErrForbidden
	}
	if _, ok := f.sites[siteID]; !ok {
		return domain.ErrNotFound
	}
	if f.authorizedBySite[siteID] == nil {
		f.authorizedBySite[siteID] = map[uuid.UUID]bool{}
	}
	f.authorizedBySite[siteID][userID] = true
	return nil
}

func (f *fakeSiteService) RevokeAccess(ctx context.Context, actorID, userID, siteID uuid.UUID, actorRole domain.UserRole) error {
	if actorRole != domain.RoleAdmin {
		return domain.ErrForbidden
	}
	if f.authorizedBySite[siteID] != nil {
		delete(f.authorizedBySite[siteID], userID)
	}
	return nil
}

func (f *fakeSiteService) ListAuthorizedUserIDs(ctx context.Context, actorID, siteID uuid.UUID, actorRole domain.UserRole) ([]uuid.UUID, error) {
	if actorRole != domain.RoleAdmin {
		return nil, domain.ErrForbidden
	}
	users := f.authorizedBySite[siteID]
	out := make([]uuid.UUID, 0, len(users))
	for id := range users {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].String() < out[j].String() })
	return out, nil
}

func (f *fakeSiteService) GetSlotMetrics(ctx context.Context, req service.SlotMetricsRequest) (*domain.SiteSlotMetrics, error) {
	ok, err := f.IsAuthorized(ctx, req.ActorID, req.SiteID, req.ActorRole)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, domain.ErrForbidden
	}
	if !req.Until.After(req.From) {
		return nil, domain.ErrInvalidInput
	}
	s, err := f.GetSite(ctx, req.SiteID)
	if err != nil {
		return nil, err
	}
	occupied := 2
	available := s.TotalSlots - occupied
	if available < 0 {
		available = 0
	}
	return &domain.SiteSlotMetrics{
		SiteID:         s.ID,
		WindowFrom:     req.From,
		WindowUntil:    req.Until,
		TotalSlots:     s.TotalSlots,
		OccupiedNow:    occupied,
		BookedInWindow: 3,
		AvailableNow:   available,
	}, nil
}

func makeJWT(t *testing.T, secret string, userID uuid.UUID, role domain.UserRole) string {
	t.Helper()
	claims := jwt.MapClaims{
		"sub":  userID.String(),
		"role": string(role),
		"iat":  time.Now().UTC().Unix(),
		"exp":  time.Now().UTC().Add(time.Hour).Unix(),
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return signed
}

func doJSONRequest(t *testing.T, h http.Handler, method, path, token string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal request body: %v", err)
		}
		reader = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

func TestSiteAuthorizationAndSlotMetricsFlow(t *testing.T) {
	secret := "test-secret"
	adminID := uuid.New()
	operatorID := uuid.New()
	siteID := uuid.New()

	fakeSites := newFakeSiteService()
	fakeSites.sites[siteID] = &domain.Site{ID: siteID, Name: "HQ", Description: "Main", TotalSlots: 6, CreatedAt: time.Now().UTC()}

	router := NewRouter(&config.Config{JWTSecret: secret}, Services{Sites: fakeSites}, slog.Default())

	adminToken := makeJWT(t, secret, adminID, domain.RoleAdmin)
	opToken := makeJWT(t, secret, operatorID, domain.RoleOperator)

	from := time.Now().UTC().Truncate(time.Second)
	until := from.Add(2 * time.Hour)

	forbiddenBeforeGrant := doJSONRequest(
		t,
		router,
		http.MethodGet,
		"/api/v1/sites/"+siteID.String()+"/slot-metrics?from="+from.Format(time.RFC3339)+"&until="+until.Format(time.RFC3339),
		opToken,
		nil,
	)
	if forbiddenBeforeGrant.Code != http.StatusForbidden {
		t.Fatalf("expected 403 before grant, got %d", forbiddenBeforeGrant.Code)
	}

	grantResp := doJSONRequest(
		t,
		router,
		http.MethodPost,
		"/api/v1/sites/"+siteID.String()+"/authorizations",
		adminToken,
		map[string]any{"user_id": operatorID},
	)
	if grantResp.Code != http.StatusCreated {
		t.Fatalf("expected grant 201, got %d body=%s", grantResp.Code, grantResp.Body.String())
	}

	listAuthResp := doJSONRequest(
		t,
		router,
		http.MethodGet,
		"/api/v1/sites/"+siteID.String()+"/authorizations",
		adminToken,
		nil,
	)
	if listAuthResp.Code != http.StatusOK {
		t.Fatalf("expected list auth 200, got %d", listAuthResp.Code)
	}
	var listBody struct {
		SiteID  string   `json:"site_id"`
		UserIDs []string `json:"user_ids"`
	}
	if err := json.Unmarshal(listAuthResp.Body.Bytes(), &listBody); err != nil {
		t.Fatalf("unmarshal list auth response: %v", err)
	}
	if len(listBody.UserIDs) != 1 || listBody.UserIDs[0] != operatorID.String() {
		t.Fatalf("expected one authorized user %s, got %+v", operatorID, listBody.UserIDs)
	}

	metricsResp := doJSONRequest(
		t,
		router,
		http.MethodGet,
		"/api/v1/sites/"+siteID.String()+"/slot-metrics?from="+from.Format(time.RFC3339)+"&until="+until.Format(time.RFC3339),
		opToken,
		nil,
	)
	if metricsResp.Code != http.StatusOK {
		t.Fatalf("expected slot metrics 200, got %d body=%s", metricsResp.Code, metricsResp.Body.String())
	}
	var metrics domain.SiteSlotMetrics
	if err := json.Unmarshal(metricsResp.Body.Bytes(), &metrics); err != nil {
		t.Fatalf("unmarshal metrics response: %v", err)
	}
	if metrics.SiteID != siteID {
		t.Fatalf("expected site id %s, got %s", siteID, metrics.SiteID)
	}
	if metrics.TotalSlots != 6 {
		t.Fatalf("expected total slots 6, got %d", metrics.TotalSlots)
	}

	capResp := doJSONRequest(
		t,
		router,
		http.MethodPut,
		"/api/v1/sites/"+siteID.String()+"/capacity",
		adminToken,
		map[string]any{"total_slots": 12},
	)
	if capResp.Code != http.StatusOK {
		t.Fatalf("expected capacity update 200, got %d body=%s", capResp.Code, capResp.Body.String())
	}

	metricsAfterCap := doJSONRequest(
		t,
		router,
		http.MethodGet,
		"/api/v1/sites/"+siteID.String()+"/slot-metrics?from="+from.Format(time.RFC3339)+"&until="+until.Format(time.RFC3339),
		opToken,
		nil,
	)
	if metricsAfterCap.Code != http.StatusOK {
		t.Fatalf("expected slot metrics 200 after capacity update, got %d", metricsAfterCap.Code)
	}
	var metrics2 domain.SiteSlotMetrics
	if err := json.Unmarshal(metricsAfterCap.Body.Bytes(), &metrics2); err != nil {
		t.Fatalf("unmarshal metrics response 2: %v", err)
	}
	if metrics2.TotalSlots != 12 {
		t.Fatalf("expected total slots 12 after update, got %d", metrics2.TotalSlots)
	}
}

func TestOperatorCannotGrantAuthorization(t *testing.T) {
	secret := "test-secret"
	operatorID := uuid.New()
	targetUserID := uuid.New()
	siteID := uuid.New()

	fakeSites := newFakeSiteService()
	fakeSites.sites[siteID] = &domain.Site{ID: siteID, Name: "HQ", TotalSlots: 5, CreatedAt: time.Now().UTC()}

	router := NewRouter(&config.Config{JWTSecret: secret}, Services{Sites: fakeSites}, slog.Default())
	opToken := makeJWT(t, secret, operatorID, domain.RoleOperator)

	resp := doJSONRequest(
		t,
		router,
		http.MethodPost,
		"/api/v1/sites/"+siteID.String()+"/authorizations",
		opToken,
		map[string]any{"user_id": targetUserID},
	)
	if resp.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for operator grant attempt, got %d body=%s", resp.Code, resp.Body.String())
	}
}

type fakeAuditService struct{}

func (f *fakeAuditService) Append(ctx context.Context, e *domain.AuditEvent) error {
	return nil
}

func (f *fakeAuditService) List(ctx context.Context, filter repository.AuditFilter) ([]*domain.AuditEvent, error) {
	return []*domain.AuditEvent{}, nil
}

func TestUserCannotUpdateSiteCapacity(t *testing.T) {
	secret := "test-secret"
	userID := uuid.New()
	siteID := uuid.New()

	fakeSites := newFakeSiteService()
	fakeSites.sites[siteID] = &domain.Site{ID: siteID, Name: "HQ", TotalSlots: 5, CreatedAt: time.Now().UTC()}

	router := NewRouter(&config.Config{JWTSecret: secret}, Services{Sites: fakeSites, Audit: &fakeAuditService{}}, slog.Default())
	userToken := makeJWT(t, secret, userID, domain.RoleUser)

	resp := doJSONRequest(
		t,
		router,
		http.MethodPut,
		"/api/v1/sites/"+siteID.String()+"/capacity",
		userToken,
		map[string]any{"total_slots": 12},
	)
	if resp.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for user capacity update attempt, got %d body=%s", resp.Code, resp.Body.String())
	}
}

func TestUserCannotAccessAuditLog(t *testing.T) {
	secret := "test-secret"
	userID := uuid.New()

	router := NewRouter(&config.Config{JWTSecret: secret}, Services{Sites: newFakeSiteService(), Audit: &fakeAuditService{}}, slog.Default())
	userToken := makeJWT(t, secret, userID, domain.RoleUser)

	resp := doJSONRequest(
		t,
		router,
		http.MethodGet,
		"/api/v1/audit",
		userToken,
		nil,
	)
	if resp.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for user audit access, got %d body=%s", resp.Code, resp.Body.String())
	}
}

func TestOperatorCannotAccessAuditLog(t *testing.T) {
	secret := "test-secret"
	operatorID := uuid.New()

	router := NewRouter(&config.Config{JWTSecret: secret}, Services{Sites: newFakeSiteService(), Audit: &fakeAuditService{}}, slog.Default())
	opToken := makeJWT(t, secret, operatorID, domain.RoleOperator)

	resp := doJSONRequest(
		t,
		router,
		http.MethodGet,
		"/api/v1/audit",
		opToken,
		nil,
	)
	if resp.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for operator audit access, got %d body=%s", resp.Code, resp.Body.String())
	}
}

func TestSiteManagerCannotAccessAuditLog(t *testing.T) {
	secret := "test-secret"
	managerID := uuid.New()

	router := NewRouter(&config.Config{JWTSecret: secret}, Services{Sites: newFakeSiteService(), Audit: &fakeAuditService{}}, slog.Default())
	managerToken := makeJWT(t, secret, managerID, domain.RoleSiteManager)

	resp := doJSONRequest(
		t,
		router,
		http.MethodGet,
		"/api/v1/audit",
		managerToken,
		nil,
	)
	if resp.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for site manager audit access, got %d body=%s", resp.Code, resp.Body.String())
	}
}

func TestOnlyAdminCanCreateSite(t *testing.T) {
	secret := "test-secret"
	adminID := uuid.New()
	managerID := uuid.New()

	fakeSites := newFakeSiteService()
	router := NewRouter(&config.Config{JWTSecret: secret}, Services{Sites: fakeSites}, slog.Default())

	adminToken := makeJWT(t, secret, adminID, domain.RoleAdmin)
	managerToken := makeJWT(t, secret, managerID, domain.RoleSiteManager)

	forbiddenResp := doJSONRequest(
		t,
		router,
		http.MethodPost,
		"/api/v1/sites",
		managerToken,
		map[string]any{"name": "SM Site", "description": "x", "total_slots": 10},
	)
	if forbiddenResp.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for site manager create site, got %d body=%s", forbiddenResp.Code, forbiddenResp.Body.String())
	}

	createdResp := doJSONRequest(
		t,
		router,
		http.MethodPost,
		"/api/v1/sites",
		adminToken,
		map[string]any{"name": "Admin Site", "description": "x", "total_slots": 10},
	)
	if createdResp.Code != http.StatusCreated {
		t.Fatalf("expected 201 for admin create site, got %d body=%s", createdResp.Code, createdResp.Body.String())
	}
}

func TestAdminAndSiteManagerCanCreateGate(t *testing.T) {
	secret := "test-secret"
	adminID := uuid.New()
	managerID := uuid.New()
	userID := uuid.New()
	siteID := uuid.New()

	fakeSites := newFakeSiteService()
	fakeSites.sites[siteID] = &domain.Site{ID: siteID, Name: "HQ", TotalSlots: 5, CreatedAt: time.Now().UTC()}
	fakeSites.authorizedBySite[siteID] = map[uuid.UUID]bool{managerID: true}

	fakeGates := &fakeGateService{}
	router := NewRouter(&config.Config{JWTSecret: secret}, Services{Sites: fakeSites, Gates: fakeGates}, slog.Default())

	adminToken := makeJWT(t, secret, adminID, domain.RoleAdmin)
	managerToken := makeJWT(t, secret, managerID, domain.RoleSiteManager)
	userToken := makeJWT(t, secret, userID, domain.RoleUser)

	adminCreated := doJSONRequest(
		t,
		router,
		http.MethodPost,
		"/api/v1/gates",
		adminToken,
		map[string]any{"site_id": siteID, "name": "Entry A", "unifi_door_id": "door-1", "direction": "entry"},
	)
	if adminCreated.Code != http.StatusCreated {
		t.Fatalf("expected 201 for admin create gate, got %d body=%s", adminCreated.Code, adminCreated.Body.String())
	}

	userForbidden := doJSONRequest(
		t,
		router,
		http.MethodPost,
		"/api/v1/gates",
		userToken,
		map[string]any{"site_id": siteID, "name": "Entry A", "unifi_door_id": "door-1", "direction": "entry"},
	)
	if userForbidden.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for user create gate, got %d body=%s", userForbidden.Code, userForbidden.Body.String())
	}

	managerCreated := doJSONRequest(
		t,
		router,
		http.MethodPost,
		"/api/v1/gates",
		managerToken,
		map[string]any{"site_id": siteID, "name": "Entry A", "unifi_door_id": "door-1", "direction": "entry"},
	)
	if managerCreated.Code != http.StatusCreated {
		t.Fatalf("expected 201 for site manager create gate, got %d body=%s", managerCreated.Code, managerCreated.Body.String())
	}
}

// ── fake session/booking/invitation services for filter-capture tests ──────

type fakeSessionService struct {
	capturedFilter repository.SessionFilter
	list           []*domain.ParkingSession
}

func (f *fakeSessionService) ListSessions(ctx context.Context, filter repository.SessionFilter) ([]*domain.ParkingSession, error) {
	f.capturedFilter = filter
	if f.list != nil {
		return f.list, nil
	}
	return []*domain.ParkingSession{}, nil
}
func (f *fakeSessionService) StartSession(ctx context.Context, req service.StartSessionRequest) (*domain.ParkingSession, error) {
	return nil, domain.ErrForbidden
}
func (f *fakeSessionService) EndSession(ctx context.Context, sessionID, actorID uuid.UUID) (*domain.ParkingSession, error) {
	return nil, domain.ErrNotFound
}
func (f *fakeSessionService) GetSession(ctx context.Context, id uuid.UUID) (*domain.ParkingSession, error) {
	return nil, domain.ErrNotFound
}
func (f *fakeSessionService) HandleLPREvent(ctx context.Context, e event.Event) error { return nil }

type fakeBookingService struct {
	capturedFilter repository.BookingFilter
	list           []*domain.Booking
}

func (f *fakeBookingService) ListBookings(ctx context.Context, filter repository.BookingFilter) ([]*domain.Booking, error) {
	f.capturedFilter = filter
	if f.list != nil {
		return f.list, nil
	}
	return []*domain.Booking{}, nil
}
func (f *fakeBookingService) CreateBooking(ctx context.Context, req service.CreateBookingRequest) (*domain.Booking, error) {
	return nil, domain.ErrForbidden
}
func (f *fakeBookingService) CancelBooking(ctx context.Context, bookingID, actorID uuid.UUID) error {
	return domain.ErrNotFound
}
func (f *fakeBookingService) GetBooking(ctx context.Context, id uuid.UUID) (*domain.Booking, error) {
	return nil, domain.ErrNotFound
}

type fakeInvitationService struct {
	capturedFilter repository.InvitationFilter
}

func (f *fakeInvitationService) ListInvitations(ctx context.Context, filter repository.InvitationFilter) ([]*domain.Invitation, error) {
	f.capturedFilter = filter
	return []*domain.Invitation{}, nil
}
func (f *fakeInvitationService) CreateInvitation(ctx context.Context, req service.CreateInvitationRequest) (*domain.Invitation, error) {
	return nil, domain.ErrForbidden
}
func (f *fakeInvitationService) AcceptInvitation(ctx context.Context, token string) (*domain.Invitation, error) {
	return nil, domain.ErrNotFound
}
func (f *fakeInvitationService) RevokeInvitation(ctx context.Context, id, actorID uuid.UUID) error {
	return domain.ErrNotFound
}
func (f *fakeInvitationService) GetInvitation(ctx context.Context, id uuid.UUID) (*domain.Invitation, error) {
	return nil, domain.ErrNotFound
}
func (f *fakeInvitationService) GetByToken(ctx context.Context, token string) (*domain.Invitation, error) {
	return nil, domain.ErrNotFound
}
func (f *fakeInvitationService) ValidatePlate(ctx context.Context, plate string) (*domain.Invitation, error) {
	return nil, domain.ErrNotFound
}

// makeJWTWithEmail creates a JWT that includes the email claim.
func makeJWTWithEmail(t *testing.T, secret string, userID uuid.UUID, role domain.UserRole, email string) string {
	t.Helper()
	claims := jwt.MapClaims{
		"sub":   userID.String(),
		"role":  string(role),
		"email": email,
		"iat":   time.Now().UTC().Unix(),
		"exp":   time.Now().UTC().Add(time.Hour).Unix(),
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("sign token with email: %v", err)
	}
	return signed
}

func TestUserSessionsFilteredByOwner(t *testing.T) {
	secret := "test-secret"
	userID := uuid.New()

	fakeSessions := &fakeSessionService{}
	fakeSites := newFakeSiteService()
	router := NewRouter(&config.Config{JWTSecret: secret}, Services{Sessions: fakeSessions, Sites: fakeSites}, slog.Default())
	userToken := makeJWT(t, secret, userID, domain.RoleUser)

	resp := doJSONRequest(t, router, http.MethodGet, "/api/v1/sessions", userToken, nil)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", resp.Code, resp.Body.String())
	}
	if fakeSessions.capturedFilter.OwnerID == nil {
		t.Fatal("expected OwnerID to be set in session filter for user role")
	}
	if *fakeSessions.capturedFilter.OwnerID != userID {
		t.Fatalf("expected OwnerID=%s, got %s", userID, *fakeSessions.capturedFilter.OwnerID)
	}
}

func TestAdminSessionsNotFilteredByOwner(t *testing.T) {
	secret := "test-secret"
	adminID := uuid.New()

	fakeSessions := &fakeSessionService{}
	fakeSites := newFakeSiteService()
	router := NewRouter(&config.Config{JWTSecret: secret}, Services{Sessions: fakeSessions, Sites: fakeSites}, slog.Default())
	adminToken := makeJWT(t, secret, adminID, domain.RoleAdmin)

	resp := doJSONRequest(t, router, http.MethodGet, "/api/v1/sessions", adminToken, nil)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", resp.Code, resp.Body.String())
	}
	if fakeSessions.capturedFilter.OwnerID != nil {
		t.Fatal("expected OwnerID to be nil in session filter for admin role")
	}
}

func TestUserBookingsResponseIncludesLicensePlate(t *testing.T) {
	secret := "test-secret"
	userID := uuid.New()
	siteID := uuid.New()
	vehicleID := uuid.New()

	fakeBookings := &fakeBookingService{
		list: []*domain.Booking{{ID: uuid.New(), SiteID: siteID, VehicleID: vehicleID, LicensePlate: "ABC-123", Status: domain.BookingConfirmed, CreatedAt: time.Now().UTC()}},
	}
	fakeSites := newFakeSiteService()
	fakeSites.sites[siteID] = &domain.Site{ID: siteID, Name: "HQ", TotalSlots: 10, CreatedAt: time.Now().UTC()}
	fakeSites.authorizedBySite[siteID] = map[uuid.UUID]bool{userID: true}

	router := NewRouter(&config.Config{JWTSecret: secret}, Services{Bookings: fakeBookings, Sites: fakeSites}, slog.Default())
	userToken := makeJWT(t, secret, userID, domain.RoleUser)

	resp := doJSONRequest(t, router, http.MethodGet, "/api/v1/bookings", userToken, nil)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", resp.Code, resp.Body.String())
	}
	if fakeBookings.capturedFilter.OwnerID == nil || *fakeBookings.capturedFilter.OwnerID != userID {
		t.Fatalf("expected user bookings filter to scope by owner")
	}
	if !bytes.Contains(resp.Body.Bytes(), []byte(`"LicensePlate":"ABC-123"`)) {
		t.Fatalf("expected booking response to include license plate, got %s", resp.Body.String())
	}
}

func TestUserSessionsResponseIncludesLicensePlate(t *testing.T) {
	secret := "test-secret"
	userID := uuid.New()
	siteID := uuid.New()
	vehicleID := uuid.New()

	fakeSessions := &fakeSessionService{
		list: []*domain.ParkingSession{{ID: uuid.New(), SiteID: siteID, VehicleID: vehicleID, LicensePlate: "XYZ-789", Status: domain.SessionActive, EntryAt: time.Now().UTC(), CreatedAt: time.Now().UTC()}},
	}
	fakeSites := newFakeSiteService()
	fakeSites.sites[siteID] = &domain.Site{ID: siteID, Name: "HQ", TotalSlots: 10, CreatedAt: time.Now().UTC()}
	fakeSites.authorizedBySite[siteID] = map[uuid.UUID]bool{userID: true}

	router := NewRouter(&config.Config{JWTSecret: secret}, Services{Sessions: fakeSessions, Sites: fakeSites}, slog.Default())
	userToken := makeJWT(t, secret, userID, domain.RoleUser)

	resp := doJSONRequest(t, router, http.MethodGet, "/api/v1/sessions", userToken, nil)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", resp.Code, resp.Body.String())
	}
	if fakeSessions.capturedFilter.OwnerID == nil || *fakeSessions.capturedFilter.OwnerID != userID {
		t.Fatalf("expected user sessions filter to scope by owner")
	}
	if !bytes.Contains(resp.Body.Bytes(), []byte(`"LicensePlate":"XYZ-789"`)) {
		t.Fatalf("expected session response to include license plate, got %s", resp.Body.String())
	}
}

func TestUserBookingsFilteredByOwner(t *testing.T) {
	secret := "test-secret"
	userID := uuid.New()

	fakeBookings := &fakeBookingService{}
	fakeSites := newFakeSiteService()
	router := NewRouter(&config.Config{JWTSecret: secret}, Services{Bookings: fakeBookings, Sites: fakeSites}, slog.Default())
	userToken := makeJWT(t, secret, userID, domain.RoleUser)

	resp := doJSONRequest(t, router, http.MethodGet, "/api/v1/bookings", userToken, nil)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", resp.Code, resp.Body.String())
	}
	if fakeBookings.capturedFilter.OwnerID == nil {
		t.Fatal("expected OwnerID to be set in booking filter for user role")
	}
	if *fakeBookings.capturedFilter.OwnerID != userID {
		t.Fatalf("expected OwnerID=%s, got %s", userID, *fakeBookings.capturedFilter.OwnerID)
	}
}

func TestUserInvitationsFilteredByActorOwnership(t *testing.T) {
	secret := "test-secret"
	userID := uuid.New()
	email := "alice@example.com"

	fakeInvitations := &fakeInvitationService{}
	router := NewRouter(&config.Config{JWTSecret: secret}, Services{Invitations: fakeInvitations, Sites: newFakeSiteService()}, slog.Default())
	userToken := makeJWTWithEmail(t, secret, userID, domain.RoleUser, email)

	resp := doJSONRequest(t, router, http.MethodGet, "/api/v1/invitations", userToken, nil)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", resp.Code, resp.Body.String())
	}
	f := fakeInvitations.capturedFilter
	if !f.OwnedByActor {
		t.Fatal("expected OwnedByActor=true for user role invitation list")
	}
	if f.InviterID == nil || *f.InviterID != userID {
		t.Fatalf("expected InviterID=%s, got %v", userID, f.InviterID)
	}
	if f.VisitorEmail == nil || *f.VisitorEmail != email {
		t.Fatalf("expected VisitorEmail=%s, got %v", email, f.VisitorEmail)
	}
}

func TestVisitorInvitationsFilteredByVisitorEmail(t *testing.T) {
	secret := "test-secret"
	visitorID := uuid.New()
	email := "visitor@example.com"

	fakeInvitations := &fakeInvitationService{}
	router := NewRouter(&config.Config{JWTSecret: secret}, Services{Invitations: fakeInvitations, Sites: newFakeSiteService()}, slog.Default())
	visitorToken := makeJWTWithEmail(t, secret, visitorID, domain.RoleVisitor, email)

	resp := doJSONRequest(t, router, http.MethodGet, "/api/v1/invitations", visitorToken, nil)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", resp.Code, resp.Body.String())
	}
	f := fakeInvitations.capturedFilter
	if f.OwnedByActor {
		t.Fatal("expected OwnedByActor=false for visitor role invitation list")
	}
	if f.InviterID != nil {
		t.Fatalf("expected InviterID=nil for visitor role, got %v", f.InviterID)
	}
	if f.VisitorEmail == nil || *f.VisitorEmail != email {
		t.Fatalf("expected VisitorEmail=%s, got %v", email, f.VisitorEmail)
	}
}

func TestVisitorInvitationsWithoutEmailClaimForbidden(t *testing.T) {
	secret := "test-secret"
	visitorID := uuid.New()

	fakeInvitations := &fakeInvitationService{}
	router := NewRouter(&config.Config{JWTSecret: secret}, Services{Invitations: fakeInvitations, Sites: newFakeSiteService()}, slog.Default())
	visitorTokenNoEmail := makeJWT(t, secret, visitorID, domain.RoleVisitor)

	resp := doJSONRequest(t, router, http.MethodGet, "/api/v1/invitations", visitorTokenNoEmail, nil)
	if resp.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d body=%s", resp.Code, resp.Body.String())
	}
}

func TestSiteManagerCannotCreateGateForUnassignedSite(t *testing.T) {
	secret := "test-secret"
	managerID := uuid.New()
	siteID := uuid.New()

	fakeSites := newFakeSiteService()
	fakeSites.sites[siteID] = &domain.Site{ID: siteID, Name: "HQ", TotalSlots: 5, CreatedAt: time.Now().UTC()}
	// manager intentionally not authorized for this site

	fakeGates := &fakeGateService{}
	router := NewRouter(&config.Config{JWTSecret: secret}, Services{Sites: fakeSites, Gates: fakeGates}, slog.Default())
	managerToken := makeJWT(t, secret, managerID, domain.RoleSiteManager)

	resp := doJSONRequest(
		t,
		router,
		http.MethodPost,
		"/api/v1/gates",
		managerToken,
		map[string]any{"site_id": siteID, "name": "Entry A", "unifi_door_id": "door-1", "direction": "entry"},
	)
	if resp.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for unassigned site manager gate creation, got %d body=%s", resp.Code, resp.Body.String())
	}
}

func TestUserCannotSimulateLPR(t *testing.T) {
	secret := "test-secret"
	userID := uuid.New()

	sim := &noopSimulator{}
	router := NewRouter(&config.Config{JWTSecret: secret}, Services{Sites: newFakeSiteService(), Simulator: sim}, slog.Default())
	userToken := makeJWT(t, secret, userID, domain.RoleUser)

	resp := doJSONRequest(t, router, http.MethodPost, "/api/v1/dev/simulate/lpr", userToken,
		map[string]any{"license_plate": "ABC-123", "direction": "entry", "unifi_door_id": "door-1"},
	)
	if resp.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for user simulate LPR, got %d body=%s", resp.Code, resp.Body.String())
	}
}

func TestOperatorCanSimulateLPR(t *testing.T) {
	secret := "test-secret"
	opID := uuid.New()

	sim := &noopSimulator{}
	router := NewRouter(&config.Config{JWTSecret: secret}, Services{Sites: newFakeSiteService(), Simulator: sim}, slog.Default())
	opToken := makeJWT(t, secret, opID, domain.RoleOperator)

	resp := doJSONRequest(t, router, http.MethodPost, "/api/v1/dev/simulate/lpr", opToken,
		map[string]any{"license_plate": "ABC-123", "direction": "entry", "unifi_door_id": "door-1"},
	)
	if resp.Code != http.StatusAccepted {
		t.Fatalf("expected 202 for operator simulate LPR, got %d body=%s", resp.Code, resp.Body.String())
	}
}

type noopSimulator struct{}

func (n *noopSimulator) SendLPR(plate, direction, unifiDoorID string) {}

type fakePeopleService struct {
	lastReq service.PeopleFilter
	list    []*service.PersonRecord

	lastPlateReq service.UpdateUserVehiclePlateRequest
	updated      *domain.Vehicle

	lastCreateVehicleReq service.CreateUserVehicleRequest
}

func (f *fakePeopleService) ListPeople(ctx context.Context, req service.PeopleFilter) ([]*service.PersonRecord, error) {
	f.lastReq = req
	if f.list != nil {
		return f.list, nil
	}
	return []*service.PersonRecord{}, nil
}

func (f *fakePeopleService) UpdateUserVehiclePlate(ctx context.Context, req service.UpdateUserVehiclePlateRequest) (*domain.Vehicle, error) {
	f.lastPlateReq = req
	if req.ActorRole != domain.RoleAdmin && req.ActorRole != domain.RoleSiteManager && req.ActorRole != domain.RoleUser {
		return nil, domain.ErrForbidden
	}
	if f.updated != nil {
		return f.updated, nil
	}
	ownerID := uuid.New()
	return &domain.Vehicle{ID: req.VehicleID, LicensePlate: req.LicensePlate, OwnerID: &ownerID, CreatedAt: time.Now().UTC()}, nil
}

func (f *fakePeopleService) CreateUserVehicle(ctx context.Context, req service.CreateUserVehicleRequest) (*domain.Vehicle, error) {
	f.lastCreateVehicleReq = req
	if req.ActorRole != domain.RoleAdmin && req.ActorRole != domain.RoleSiteManager && req.ActorRole != domain.RoleUser {
		return nil, domain.ErrForbidden
	}
	ownerID := req.UserID
	return &domain.Vehicle{ID: uuid.New(), LicensePlate: req.LicensePlate, OwnerID: &ownerID, CreatedAt: time.Now().UTC()}, nil
}

func TestAdminCanListPeople(t *testing.T) {
	secret := "test-secret"
	adminID := uuid.New()
	siteID := uuid.New()

	fakeSites := newFakeSiteService()
	fakeSites.sites[siteID] = &domain.Site{ID: siteID, Name: "HQ", TotalSlots: 10, CreatedAt: time.Now().UTC()}

	fakePeople := &fakePeopleService{list: []*service.PersonRecord{{
		SessionID:     uuid.New(),
		SiteID:        siteID,
		VehicleID:     uuid.New(),
		Type:          service.PersonTypeVisitor,
		Name:          "Visitor One",
		LicensePlate:  "ABC-123",
		EntryAt:       time.Now().UTC(),
		SessionStatus: domain.SessionActive,
		SessionSource: domain.SourceLPR,
	}}}

	router := NewRouter(&config.Config{JWTSecret: secret}, Services{Sites: fakeSites, People: fakePeople}, slog.Default())
	adminToken := makeJWT(t, secret, adminID, domain.RoleAdmin)

	resp := doJSONRequest(t, router, http.MethodGet, "/api/v1/people?name=visitor&license_plate=ABC&status=active", adminToken, nil)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", resp.Code, resp.Body.String())
	}
	if !bytes.Contains(resp.Body.Bytes(), []byte(`"name":"Visitor One"`)) {
		t.Fatalf("expected people payload, got %s", resp.Body.String())
	}
	if fakePeople.lastReq.Name != "visitor" {
		t.Fatalf("expected name filter to pass through, got %q", fakePeople.lastReq.Name)
	}
	if fakePeople.lastReq.LicensePlate != "ABC" {
		t.Fatalf("expected license plate filter to pass through, got %q", fakePeople.lastReq.LicensePlate)
	}
	if fakePeople.lastReq.Status == nil || *fakePeople.lastReq.Status != domain.SessionActive {
		t.Fatalf("expected status active, got %+v", fakePeople.lastReq.Status)
	}
}

func TestSiteManagerCanListPeopleForAssignedSite(t *testing.T) {
	secret := "test-secret"
	managerID := uuid.New()
	siteID := uuid.New()

	fakeSites := newFakeSiteService()
	fakeSites.sites[siteID] = &domain.Site{ID: siteID, Name: "Harbor", TotalSlots: 12, CreatedAt: time.Now().UTC()}
	fakeSites.authorizedBySite[siteID] = map[uuid.UUID]bool{managerID: true}

	fakePeople := &fakePeopleService{}
	router := NewRouter(&config.Config{JWTSecret: secret}, Services{Sites: fakeSites, People: fakePeople}, slog.Default())
	managerToken := makeJWT(t, secret, managerID, domain.RoleSiteManager)

	resp := doJSONRequest(t, router, http.MethodGet, "/api/v1/people?site_id="+siteID.String(), managerToken, nil)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", resp.Code, resp.Body.String())
	}
	if fakePeople.lastReq.SiteID == nil || *fakePeople.lastReq.SiteID != siteID {
		t.Fatalf("expected site_id filter to pass through, got %+v", fakePeople.lastReq.SiteID)
	}
}

func TestUserCannotListPeople(t *testing.T) {
	secret := "test-secret"
	userID := uuid.New()

	router := NewRouter(&config.Config{JWTSecret: secret}, Services{Sites: newFakeSiteService(), People: &fakePeopleService{}}, slog.Default())
	userToken := makeJWT(t, secret, userID, domain.RoleUser)

	resp := doJSONRequest(t, router, http.MethodGet, "/api/v1/people", userToken, nil)
	if resp.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d body=%s", resp.Code, resp.Body.String())
	}
}

func TestUserCanUpdateOwnVehiclePlate(t *testing.T) {
	secret := "test-secret"
	userID := uuid.New()
	vehicleID := uuid.New()

	fakePeople := &fakePeopleService{}
	router := NewRouter(&config.Config{JWTSecret: secret}, Services{Sites: newFakeSiteService(), People: fakePeople}, slog.Default())
	userToken := makeJWT(t, secret, userID, domain.RoleUser)

	resp := doJSONRequest(
		t,
		router,
		http.MethodPatch,
		"/api/v1/people/vehicles/"+vehicleID.String()+"/license-plate",
		userToken,
		map[string]any{"license_plate": "NEW-123"},
	)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", resp.Code, resp.Body.String())
	}
	if fakePeople.lastPlateReq.VehicleID != vehicleID {
		t.Fatalf("expected vehicle id %s, got %s", vehicleID, fakePeople.lastPlateReq.VehicleID)
	}
	if fakePeople.lastPlateReq.LicensePlate != "NEW-123" {
		t.Fatalf("expected license_plate NEW-123, got %q", fakePeople.lastPlateReq.LicensePlate)
	}
	if fakePeople.lastPlateReq.ActorRole != domain.RoleUser {
		t.Fatalf("expected actor role user, got %s", fakePeople.lastPlateReq.ActorRole)
	}
}

func TestOperatorCannotUpdateUserVehiclePlate(t *testing.T) {
	secret := "test-secret"
	opID := uuid.New()
	vehicleID := uuid.New()

	router := NewRouter(&config.Config{JWTSecret: secret}, Services{Sites: newFakeSiteService(), People: &fakePeopleService{}}, slog.Default())
	opToken := makeJWT(t, secret, opID, domain.RoleOperator)

	resp := doJSONRequest(
		t,
		router,
		http.MethodPatch,
		"/api/v1/people/vehicles/"+vehicleID.String()+"/license-plate",
		opToken,
		map[string]any{"license_plate": "NEW-123"},
	)
	if resp.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d body=%s", resp.Code, resp.Body.String())
	}
}

func TestAdminCanCreateUserVehicle(t *testing.T) {
	secret := "test-secret"
	adminID := uuid.New()
	targetUserID := uuid.New()

	fakePeople := &fakePeopleService{}
	router := NewRouter(&config.Config{JWTSecret: secret}, Services{Sites: newFakeSiteService(), People: fakePeople}, slog.Default())
	adminToken := makeJWT(t, secret, adminID, domain.RoleAdmin)

	resp := doJSONRequest(
		t,
		router,
		http.MethodPost,
		"/api/v1/people/users/"+targetUserID.String()+"/vehicles",
		adminToken,
		map[string]any{"license_plate": "BAT-123"},
	)
	if resp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d body=%s", resp.Code, resp.Body.String())
	}
	if fakePeople.lastCreateVehicleReq.UserID != targetUserID {
		t.Fatalf("expected user id %s, got %s", targetUserID, fakePeople.lastCreateVehicleReq.UserID)
	}
	if fakePeople.lastCreateVehicleReq.LicensePlate != "BAT-123" {
		t.Fatalf("expected license_plate BAT-123, got %q", fakePeople.lastCreateVehicleReq.LicensePlate)
	}
}

func TestOperatorCannotCreateUserVehicle(t *testing.T) {
	secret := "test-secret"
	opID := uuid.New()
	targetUserID := uuid.New()

	router := NewRouter(&config.Config{JWTSecret: secret}, Services{Sites: newFakeSiteService(), People: &fakePeopleService{}}, slog.Default())
	opToken := makeJWT(t, secret, opID, domain.RoleOperator)

	resp := doJSONRequest(
		t,
		router,
		http.MethodPost,
		"/api/v1/people/users/"+targetUserID.String()+"/vehicles",
		opToken,
		map[string]any{"license_plate": "BAT-123"},
	)
	if resp.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d body=%s", resp.Code, resp.Body.String())
	}
}

type fakeUnifiSyncService struct {
	exportSnapshot *service.UnifiSnapshot
	importResult   *service.UnifiImportResult

	lastExportReq service.UnifiExportRequest
	lastImport    *service.UnifiSnapshot
}

func (f *fakeUnifiSyncService) ExportSnapshot(ctx context.Context, req service.UnifiExportRequest) (*service.UnifiSnapshot, error) {
	f.lastExportReq = req
	if f.exportSnapshot != nil {
		return f.exportSnapshot, nil
	}
	return &service.UnifiSnapshot{GeneratedAt: time.Now().UTC()}, nil
}

func (f *fakeUnifiSyncService) ImportSnapshot(ctx context.Context, snapshot service.UnifiSnapshot) (*service.UnifiImportResult, error) {
	copy := snapshot
	f.lastImport = &copy
	if f.importResult != nil {
		return f.importResult, nil
	}
	return &service.UnifiImportResult{}, nil
}

func TestAdminCanExportUnifiSyncSnapshot(t *testing.T) {
	secret := "test-secret"
	adminID := uuid.New()

	fakeSync := &fakeUnifiSyncService{
		exportSnapshot: &service.UnifiSnapshot{
			GeneratedAt: time.Now().UTC(),
			Users:       []service.UnifiUser{{Email: "admin@example.com", Role: domain.RoleAdmin}},
		},
	}
	router := NewRouter(&config.Config{JWTSecret: secret}, Services{Sites: newFakeSiteService(), UnifiSync: fakeSync}, slog.Default())
	adminToken := makeJWT(t, secret, adminID, domain.RoleAdmin)

	resp := doJSONRequest(t, router, http.MethodGet, "/api/v1/unifi/sync/export", adminToken, nil)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", resp.Code, resp.Body.String())
	}
	if !bytes.Contains(resp.Body.Bytes(), []byte(`"users"`)) {
		t.Fatalf("expected users in snapshot body, got %s", resp.Body.String())
	}
}

func TestUserCannotExportUnifiSyncSnapshot(t *testing.T) {
	secret := "test-secret"
	userID := uuid.New()

	router := NewRouter(&config.Config{JWTSecret: secret}, Services{Sites: newFakeSiteService(), UnifiSync: &fakeUnifiSyncService{}}, slog.Default())
	userToken := makeJWT(t, secret, userID, domain.RoleUser)

	resp := doJSONRequest(t, router, http.MethodGet, "/api/v1/unifi/sync/export", userToken, nil)
	if resp.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d body=%s", resp.Code, resp.Body.String())
	}
}

func TestAdminCanImportUnifiSyncSnapshot(t *testing.T) {
	secret := "test-secret"
	adminID := uuid.New()

	fakeSync := &fakeUnifiSyncService{
		importResult: &service.UnifiImportResult{UsersCreated: 1, InvitationsCreated: 2},
	}
	router := NewRouter(&config.Config{JWTSecret: secret}, Services{Sites: newFakeSiteService(), UnifiSync: fakeSync}, slog.Default())
	adminToken := makeJWT(t, secret, adminID, domain.RoleAdmin)

	body := map[string]any{
		"generated_at": time.Now().UTC().Format(time.RFC3339),
		"users": []map[string]any{{
			"name":  "Synced Visitor",
			"email": "visitor.sync@example.com",
			"role":  "visitor",
		}},
	}

	resp := doJSONRequest(t, router, http.MethodPost, "/api/v1/unifi/sync/import", adminToken, body)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", resp.Code, resp.Body.String())
	}
	if fakeSync.lastImport == nil || len(fakeSync.lastImport.Users) != 1 {
		t.Fatalf("expected import payload to be captured, got %+v", fakeSync.lastImport)
	}
	if !bytes.Contains(resp.Body.Bytes(), []byte(`"users_created":1`)) {
		t.Fatalf("expected import result in body, got %s", resp.Body.String())
	}
}

func TestImportUnifiSyncSnapshotRejectsInvalidBody(t *testing.T) {
	secret := "test-secret"
	adminID := uuid.New()

	router := NewRouter(&config.Config{JWTSecret: secret}, Services{Sites: newFakeSiteService(), UnifiSync: &fakeUnifiSyncService{}}, slog.Default())
	adminToken := makeJWT(t, secret, adminID, domain.RoleAdmin)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/unifi/sync/import", bytes.NewBufferString("{bad json"))
	req.Header.Set("Authorization", "Bearer "+adminToken)
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body=%s", rr.Code, rr.Body.String())
	}
}
