// Package native provides a UniFi Access adapter using local controller APIs.
// It supports both the legacy proxy endpoint family and the newer developer
// API family (including dedicated-port deployments).
package native

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"

	"parking-system/internal/event"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

// Adapter communicates with a UniFi Access controller over its local API.
type Adapter struct {
	baseURL    string
	token      string
	options    Options
	httpClient *http.Client
	dialer     *websocket.Dialer
	log        *slog.Logger
}

// Options allows the runtime to override specific UniFi API URLs when the
// controller firmware documents a different endpoint family than the legacy
// /proxy/access/api/v2 routes.
type Options struct {
	APIBaseURL        string
	WebsocketURL      string
	UnlockURLTemplate string
}

// New creates a new native adapter.
// baseURL should be https://{controller-host} (no trailing slash).
// token is the API token from the UniFi Access controller settings.
func New(baseURL, token string, options Options, log *slog.Logger) *Adapter {
	// UniFi Access uses self-signed TLS certificates; skip verification for local LAN use.
	tlsCfg := &tls.Config{InsecureSkipVerify: true} //nolint:gosec
	adapter := &Adapter{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		options: options,
		log:     log,
		httpClient: &http.Client{
			Timeout:   10 * time.Second,
			Transport: &http.Transport{TLSClientConfig: tlsCfg},
		},
		dialer: &websocket.Dialer{
			HandshakeTimeout: 10 * time.Second,
			TLSClientConfig:  tlsCfg,
		},
	}

	if adapter.log != nil {
		adapter.log.Info("unifi native adapter configured",
			"api_base_url", adapter.apiBaseURL(),
			"websocket_url", adapter.websocketURL(),
			"unlock_method", adapter.unlockMethod(),
			"unlock_route", adapter.unlockRoutePattern(),
		)
	}

	return adapter
}

func (a *Adapter) originURL() string {
	parsed, err := url.Parse(a.baseURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return strings.TrimRight(a.baseURL, "/")
	}
	parsed.Path = ""
	parsed.RawPath = ""
	parsed.RawQuery = ""
	parsed.Fragment = ""
	return strings.TrimRight(parsed.String(), "/")
}

func (a *Adapter) resolveURL(value string) string {
	if value == "" {
		return ""
	}
	if strings.HasPrefix(value, "http://") || strings.HasPrefix(value, "https://") || strings.HasPrefix(value, "ws://") || strings.HasPrefix(value, "wss://") {
		return strings.TrimRight(value, "/")
	}
	return strings.TrimRight(a.originURL(), "/") + "/" + strings.TrimLeft(value, "/")
}

func (a *Adapter) apiBaseURL() string {
	if a.options.APIBaseURL != "" {
		return a.resolveURL(a.options.APIBaseURL)
	}

	parsed, err := url.Parse(a.baseURL)
	if err != nil {
		return strings.TrimRight(a.baseURL, "/") + "/proxy/access/api/v2"
	}

	// If UNIFI_URL already includes a path, treat it as the explicit API base.
	if parsed.Path != "" && parsed.Path != "/" {
		return strings.TrimRight(a.baseURL, "/")
	}

	// The newer developer API documented by UniFi Access uses a dedicated port.
	// In that case, use the documented developer base path.
	if parsed.Port() == "12445" {
		return strings.TrimRight(a.baseURL, "/") + "/api/v1/developer"
	}

	return strings.TrimRight(a.baseURL, "/") + "/proxy/access/api/v2"
}

func (a *Adapter) websocketURL() string {
	if a.options.WebsocketURL != "" {
		wsURL := a.resolveURL(a.options.WebsocketURL)
		wsURL = strings.Replace(wsURL, "https://", "wss://", 1)
		wsURL = strings.Replace(wsURL, "http://", "ws://", 1)
		return wsURL
	}

	wsBase := a.apiBaseURL()
	wsBase = strings.Replace(wsBase, "https://", "wss://", 1)
	wsBase = strings.Replace(wsBase, "http://", "ws://", 1)
	wsBase = strings.TrimRight(wsBase, "/")
	if strings.Contains(a.apiBaseURL(), "/api/v1/developer") {
		return wsBase + "/devices/notifications"
	}
	return wsBase + "/ws/subscribe"
}

func (a *Adapter) unlockURL(doorID string) string {
	if a.options.UnlockURLTemplate != "" {
		template := a.resolveURL(a.options.UnlockURLTemplate)
		if strings.Contains(template, "%s") {
			return fmt.Sprintf(template, doorID)
		}
		return strings.TrimRight(template, "/") + "/" + doorID
	}

	if strings.Contains(a.apiBaseURL(), "/api/v1/developer") {
		return fmt.Sprintf("%s/doors/%s/unlock", a.apiBaseURL(), doorID)
	}

	return fmt.Sprintf("%s/door/%s/unlock", a.apiBaseURL(), doorID)
}

func (a *Adapter) unlockMethod() string {
	if strings.Contains(a.apiBaseURL(), "/api/v1/developer") {
		return http.MethodPut
	}
	return http.MethodPost
}

func (a *Adapter) unlockRoutePattern() string {
	if a.options.UnlockURLTemplate != "" {
		template := a.resolveURL(a.options.UnlockURLTemplate)
		if strings.Contains(template, "%s") {
			return strings.ReplaceAll(template, "%s", "{door_id}")
		}
		return strings.TrimRight(template, "/") + "/{door_id}"
	}

	if strings.Contains(a.apiBaseURL(), "/api/v1/developer") {
		return a.apiBaseURL() + "/doors/{door_id}/unlock"
	}

	return a.apiBaseURL() + "/door/{door_id}/unlock"
}

// UnlockDoor sends an unlock command to a UniFi Access door.
func (a *Adapter) UnlockDoor(ctx context.Context, doorID string) error {
	url := a.unlockURL(doorID)
	req, err := http.NewRequestWithContext(ctx, a.unlockMethod(), url, nil)
	if err != nil {
		return fmt.Errorf("build unlock request: %w", err)
	}
	req.Header.Set("X-Token", a.token)
	req.Header.Set("Authorization", "Bearer "+a.token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := a.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("unlock door %s: %w", doorID, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return fmt.Errorf("unlock door %s: controller returned %d", doorID, resp.StatusCode)
	}
	return nil
}

// StreamEvents connects to the UniFi Access WebSocket event stream and returns
// a channel of normalised internal events. The channel is closed on ctx cancel.
func (a *Adapter) StreamEvents(ctx context.Context) (<-chan event.Event, error) {
	ch := make(chan event.Event, 64)
	go func() {
		defer close(ch)
		a.streamLoop(ctx, ch)
	}()
	return ch, nil
}

// streamLoop runs the WebSocket reconnect loop, restarting on error until ctx is done.
func (a *Adapter) streamLoop(ctx context.Context, ch chan<- event.Event) {
	backoff := time.Second
	for {
		if err := a.connectAndRead(ctx, ch); err != nil {
			if ctx.Err() != nil {
				return
			}
			a.log.Warn("unifi websocket disconnected, reconnecting",
				"error", err, "backoff", backoff)
			select {
			case <-ctx.Done():
				return
			case <-time.After(backoff):
				if backoff < 30*time.Second {
					backoff *= 2
				}
			}
		} else {
			backoff = time.Second
		}
	}
}

func (a *Adapter) connectAndRead(ctx context.Context, ch chan<- event.Event) error {
	wsURL := a.websocketURL()

	header := http.Header{}
	header.Set("X-Token", a.token)
	header.Set("Authorization", "Bearer "+a.token)

	conn, resp, err := a.dialer.DialContext(ctx, wsURL, header)
	if err != nil {
		if resp != nil {
			defer resp.Body.Close()
			body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
			return fmt.Errorf("dial unifi ws: %w (status=%d body=%q)", err, resp.StatusCode, strings.TrimSpace(string(body)))
		}
		return fmt.Errorf("dial unifi ws: %w", err)
	}
	defer conn.Close()

	a.log.Info("connected to unifi access event stream", "url", wsURL)

	for {
		if ctx.Err() != nil {
			return nil
		}
		_, msg, err := conn.ReadMessage()
		if err != nil {
			return fmt.Errorf("read ws message: %w", err)
		}
		raw, ok, err := decodeWebsocketPayload(msg)
		if err != nil {
			a.log.Warn("failed to parse unifi event", "error", err)
			continue
		}
		if !ok {
			continue
		}
		rawEvent := eventName(raw)
		if ev, ok := a.normalise(raw); ok {
			select {
			case ch <- ev:
			case <-ctx.Done():
				return nil
			}
		} else {
			a.log.Debug("ignoring unhandled unifi websocket event", "event", rawEvent)
		}
	}
}

// normalise converts a raw UniFi Access WebSocket event to an internal event.Event.
func (a *Adapter) normalise(raw map[string]any) (event.Event, bool) {
	data := asMap(raw["data"])
	rawEvent := eventName(raw)

	var evType event.Type
	payload := map[string]any{}

	switch rawEvent {
	case "access.lpr.detected", "access.lpr":
		evType = event.TypeLPRDetected
		if plate := firstNonEmpty(asString(data["license_plate"]), asString(data["plate"])); plate != "" {
			payload["license_plate"] = plate
		}
		if doorID := firstNonEmpty(asString(data["door_id"]), asString(data["doorId"])); doorID != "" {
			payload["unifi_door_id"] = doorID
		}
		if deviceID := firstNonEmpty(asString(data["device_id"]), asString(data["deviceId"])); deviceID != "" {
			payload["device_id"] = deviceID
			// Keep backwards compatibility: if door_id is absent, use device_id for gate mapping.
			if _, hasDoorID := payload["unifi_door_id"]; !hasDoorID {
				payload["unifi_door_id"] = deviceID
			}
		}
		if cameraID := firstNonEmpty(asString(data["camera_id"]), asString(data["cameraId"])); cameraID != "" {
			payload["camera_id"] = cameraID
		}
		if dir := asString(data["direction"]); dir != "" {
			payload["direction"] = dir
		}

	case "access.door.unlock":
		evType = event.TypeGateUnlocked
		if doorID := firstNonEmpty(asString(data["door_id"]), asString(data["doorId"])); doorID != "" {
			payload["unifi_door_id"] = doorID
		}

	case "access.data.device.remote_unlock":
		evType = event.TypeGateUnlocked
		if doorID := firstNonEmpty(
			asString(data["door_id"]),
			asString(data["doorId"]),
			asString(data["id"]),
			asString(data["device_id"]),
		); doorID != "" {
			payload["unifi_door_id"] = doorID
		}
		payload["trigger_source"] = "remote"
		if actorID := firstNonEmpty(asString(data["actor_id"]), asString(data["user_id"])); actorID != "" {
			payload["actor_id"] = actorID
		}

	case "access.door.open":
		evType = event.TypeGateOpened
		if doorID := firstNonEmpty(asString(data["door_id"]), asString(data["doorId"])); doorID != "" {
			payload["unifi_door_id"] = doorID
		}

	case "access.door.close":
		evType = event.TypeGateClosed
		if doorID := firstNonEmpty(asString(data["door_id"]), asString(data["doorId"])); doorID != "" {
			payload["unifi_door_id"] = doorID
		}

	case "access.remote_view":
		evType = event.TypeIntercomRing
		if doorID := firstNonEmpty(asString(data["door_id"]), asString(data["doorId"]), asString(data["id"])); doorID != "" {
			payload["unifi_door_id"] = doorID
		}

	case "access.remote_view.change":
		evType = event.TypeIntercomAnswered
		if doorID := firstNonEmpty(asString(data["door_id"]), asString(data["doorId"]), asString(data["id"])); doorID != "" {
			payload["unifi_door_id"] = doorID
		}

	default:
		return event.Event{}, false
	}

	id := firstNonEmpty(
		asString(raw["unique_id"]),
		asString(raw["id"]),
		asString(data["id"]),
	)
	if id == "" {
		id = uuid.New().String()
	}

	ts := parseTimestamp(raw["timestamp"])
	if ts.IsZero() {
		ts = parseTimestamp(data["timestamp"])
	}
	if ts.IsZero() {
		ts = time.Now().UTC()
	}

	return event.Event{
		ID:              id,
		Type:            evType,
		SourceSystem:    event.SourceUnifiAccess,
		SourceTimestamp: ts,
		ReceivedAt:      time.Now().UTC(),
		Payload:         payload,
	}, true
}

func eventName(raw map[string]any) string {
	data := asMap(raw["data"])
	return firstNonEmpty(
		asString(raw["event"]),
		asString(raw["type"]),
		asString(raw["name"]),
		asString(data["event"]),
		asString(data["type"]),
	)
}

func decodeWebsocketPayload(msg []byte) (map[string]any, bool, error) {
	var raw map[string]any
	if err := json.Unmarshal(msg, &raw); err == nil {
		return raw, true, nil
	}

	var wrapped string
	if err := json.Unmarshal(msg, &wrapped); err != nil {
		return nil, false, err
	}
	wrapped = strings.TrimSpace(wrapped)
	if wrapped == "" {
		return nil, false, fmt.Errorf("empty websocket payload")
	}
	if wrapped[0] != '{' && wrapped[0] != '[' {
		return nil, false, nil
	}

	if err := json.Unmarshal([]byte(wrapped), &raw); err != nil {
		return nil, false, fmt.Errorf("unwrapped websocket payload: %w", err)
	}
	return raw, true, nil
}

func asMap(v any) map[string]any {
	m, _ := v.(map[string]any)
	if m == nil {
		return map[string]any{}
	}
	return m
}

func asString(v any) string {
	s, _ := v.(string)
	return s
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func parseTimestamp(v any) time.Time {
	switch t := v.(type) {
	case float64:
		if t <= 0 {
			return time.Time{}
		}
		if t > 1e12 {
			return time.UnixMilli(int64(math.Round(t))).UTC()
		}
		return time.Unix(int64(math.Round(t)), 0).UTC()
	case int64:
		if t <= 0 {
			return time.Time{}
		}
		if t > 1e12 {
			return time.UnixMilli(t).UTC()
		}
		return time.Unix(t, 0).UTC()
	case int:
		return parseTimestamp(int64(t))
	case json.Number:
		f, err := t.Float64()
		if err != nil {
			return time.Time{}
		}
		return parseTimestamp(f)
	case string:
		if t == "" {
			return time.Time{}
		}
		if parsed, err := time.Parse(time.RFC3339, t); err == nil {
			return parsed.UTC()
		}
		if parsed, err := time.Parse(time.RFC3339Nano, t); err == nil {
			return parsed.UTC()
		}
	}
	return time.Time{}
}
