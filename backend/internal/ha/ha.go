// Package ha reads sensors from Home Assistant through the Supervisor.
package ha

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// DefaultURL is the Core API address inside a Home Assistant app.
const DefaultURL = "http://supervisor/core/api/"

// State is one entity and its current value.
type State struct {
	EntityID   string         `json:"entity_id"`
	State      string         `json:"state"`
	Attributes map[string]any `json:"attributes"`
}

// Client calls the Home Assistant REST API.
type Client struct {
	base  string
	token string
	http  *http.Client
}

// New returns a client. base must end with a slash.
func New(base, token string) *Client {
	return &Client{base: base, token: token, http: &http.Client{Timeout: 15 * time.Second}}
}

// Sensors reads every entity whose ID starts with "sensor.".
func (c *Client) Sensors(ctx context.Context) ([]State, error) {
	body, err := c.call(ctx, http.MethodGet, "states", nil)
	if err != nil {
		return nil, err
	}
	var all, sensors []State
	if err := json.Unmarshal(body, &all); err != nil {
		return nil, err
	}
	for _, s := range all {
		if strings.HasPrefix(s.EntityID, "sensor.") {
			sensors = append(sensors, s)
		}
	}
	return sensors, nil
}

// Template renders a Home Assistant template and returns the text.
func (c *Client) Template(ctx context.Context, template string) (string, error) {
	in, err := json.Marshal(map[string]string{"template": template})
	if err != nil {
		return "", err
	}
	out, err := c.call(ctx, http.MethodPost, "template", in)
	return string(out), err
}

func (c *Client) call(ctx context.Context, method, path string, body []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Home Assistant answered %s", res.Status)
	}
	return io.ReadAll(io.LimitReader(res.Body, 64<<20))
}
