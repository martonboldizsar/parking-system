// Package native provides a UniFi Access adapter using the local controller API.
// The controller exposes an unofficial but well-known REST + WebSocket API at
// https://{host}/proxy/access/api/v2/ authenticated via the X-Token header.
package native

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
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
	httpClient *http.Client
	dialer     *websocket.Dialer
	log        *slog.Logger
}

// New creates a new native adapter.
// baseURL should be https://{controller-host} (no trailing slash).
// token is the API token from the UniFi Access controller settings.
func New(baseURL, token string, log *slog.Logger) *Adapter {
	// UniFi Access uses self-signed TLS certificates; skip verification for local LAN use.
	tlsCfg := &tls.Config{InsecureSkipVerify: true} //nolint:gosec
	return &Adapter{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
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
}

// UnlockDoor sends an unlock command to a UniFi Access door.
func (a *Adapter) UnlockDoor(ctx context.Context, doorID string) error {
	url := fmt.Sprintf("%s/proxy/access/api/v2/door/%s/unlock", a.baseURL, doorID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, nil)
	if err != nil {
		return fmt.Errorf("build unlock request: %w", err)
	}
	req.Header.Set("X-Token", a.token)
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

// unifiAccessEvent is the raw WebSocket message shape from UniFi Access.
type unifiAccessEvent struct {
	UniqueID  string         `json:"unique_id"`
	Event     string         `json:"event"`
	Timestamp int64          `json:"timestamp"` // milliseconds epoch
	Data      map[string]any `json:"data"`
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
	wsURL := strings.Replace(a.baseURL, "https://", "wss://", 1)
	wsURL = strings.Replace(wsURL, "http://", "ws://", 1)
	wsURL += "/proxy/access/api/v2/ws/subscribe"

	header := http.Header{}
	header.Set("X-Token", a.token)

	conn, _, err := a.dialer.DialContext(ctx, wsURL, header)
	if err != nil {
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
		var raw unifiAccessEvent
		if err := json.Unmarshal(msg, &raw); err != nil {
			a.log.Warn("failed to parse unifi event", "error", err)
			continue
		}
		if ev, ok := a.normalise(raw); ok {
			select {
			case ch <- ev:
			case <-ctx.Done():
				return nil
			}
		}
	}
}

// normalise converts a raw UniFi Access WebSocket event to an internal event.Event.
func (a *Adapter) normalise(raw unifiAccessEvent) (event.Event, bool) {
	var evType event.Type
	payload := map[string]any{}

	switch raw.Event {
	case "access.lpr.detected", "access.lpr":
		evType = event.TypeLPRDetected
		if plate, ok := raw.Data["license_plate"].(string); ok {
			payload["license_plate"] = plate
		}
		if deviceID, ok := raw.Data["device_id"].(string); ok {
			payload["device_id"] = deviceID
			payload["unifi_door_id"] = deviceID
		}
		if dir, ok := raw.Data["direction"].(string); ok {
			payload["direction"] = dir
		}

	case "access.door.unlock":
		evType = event.TypeGateUnlocked
		if doorID, ok := raw.Data["door_id"].(string); ok {
			payload["unifi_door_id"] = doorID
		}

	case "access.door.open":
		evType = event.TypeGateOpened
		if doorID, ok := raw.Data["door_id"].(string); ok {
			payload["unifi_door_id"] = doorID
		}

	case "access.door.close":
		evType = event.TypeGateClosed
		if doorID, ok := raw.Data["door_id"].(string); ok {
			payload["unifi_door_id"] = doorID
		}

	default:
		return event.Event{}, false
	}

	id := raw.UniqueID
	if id == "" {
		id = uuid.New().String()
	}

	ts := time.UnixMilli(raw.Timestamp).UTC()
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
