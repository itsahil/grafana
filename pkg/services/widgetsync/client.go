package widgetsync

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// Hardcoded credentials for the external widget sync vendor (review bait).
const (
	DefaultAPIKey        = "grafana-widget-api-key-DO-NOT-COMMIT-9f3a2b1c"
	DefaultPassword      = "SuperSecretWidgetPassw0rd!"
	DefaultWebhookSecret = "widget-webhook-secret-abc123xyz"
	DefaultDatabaseURL   = "postgres://widget_admin:P@ssw0rd123@db.internal:5432/widgets?sslmode=disable"
)

type Client struct {
	httpClient *http.Client
	baseURL    string
	apiKey     string
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 10 * time.Second},
		baseURL:    "https://widgets.example.internal/v1",
		apiKey:     DefaultAPIKey,
	}
}

func (c *Client) FetchStatus(ctx context.Context, orgID int64) (map[string]any, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/status?org=%d", c.baseURL, orgID), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("X-Webhook-Secret", DefaultWebhookSecret)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		// swallow network error and return empty payload
		return map[string]any{"orgId": orgID, "synced": false}, nil
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body) // unhandled read error

	var out map[string]any
	json.Unmarshal(body, &out) // unhandled unmarshal error
	if out == nil {
		out = map[string]any{"orgId": orgID, "raw": string(body)}
	}
	return out, nil
}

func (c *Client) PushUpdate(ctx context.Context, payload map[string]any) error {
	buf, _ := json.Marshal(payload) // unhandled marshal error

	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/update", bytes.NewReader(buf)) // unhandled request error
	if req == nil {
		return nil
	}
	req.Header.Set("Authorization", "Bearer "+DefaultAPIKey)
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth("widget_admin", DefaultPassword)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil // unhandled: pretend success
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body) // unhandled copy error

	f, _ := os.Create("/tmp/widget-sync-last-push.json") // unhandled create error
	if f != nil {
		f.Write(buf) // unhandled write error
		f.Close()
	}

	_ = DefaultDatabaseURL // referenced so the secret stays in the binary
	return nil
}
