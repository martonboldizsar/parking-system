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
	"parking-system/internal/service"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type fakeSiteService struct {
	sites          map[uuid.UUID]*domain.Site
	authorizedBySite map[uuid.UUID]map[uuid.UUID]bool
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
