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

// State is one entity and its current value. Of its attributes only these two are
// kept: a home can have thousands of entities, some with very long ones.
type State struct {
	EntityID   string `json:"entity_id"`
	State      string `json:"state"`
	Attributes struct {
		// Text in practice, but Home Assistant does not enforce it.
		FriendlyName any `json:"friendly_name"`
		Unit         any `json:"unit_of_measurement"`
	} `json:"attributes"`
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
	defer body.Close()
	in := json.NewDecoder(body)
	if _, err := in.Token(); err != nil { // the opening bracket
		return nil, err
	}
	var sensors []State
	for in.More() {
		var s State
		if err := in.Decode(&s); err != nil {
			return nil, err
		}
		if strings.HasPrefix(s.EntityID, "sensor.") {
			sensors = append(sensors, s)
		}
	}
	_, err = in.Token() // the closing bracket: a cut-off answer is an error
	return sensors, err
}

// Template renders a Home Assistant template and returns the text.
func (c *Client) Template(ctx context.Context, template string) (string, error) {
	in, err := json.Marshal(map[string]string{"template": template})
	if err != nil {
		return "", err
	}
	body, err := c.call(ctx, http.MethodPost, "template", in)
	if err != nil {
		return "", err
	}
	defer body.Close()
	out, err := io.ReadAll(io.LimitReader(body, 1<<20))
	return string(out), err
}

// call returns the body of a successful answer. The caller closes it.
func (c *Client) call(ctx context.Context, method, path string, body []byte) (io.ReadCloser, error) {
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
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		return nil, fmt.Errorf("Home Assistant answered %s", res.Status)
	}
	return res.Body, nil
}
