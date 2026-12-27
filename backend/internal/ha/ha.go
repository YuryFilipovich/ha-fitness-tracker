// Package ha talks to Home Assistant through the Supervisor.
package ha

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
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
	// Page is the address of this app inside Home Assistant. Empty means ask the Supervisor.
	Page string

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

// TimeZone returns the name of the time zone that is set in Home Assistant.
func (c *Client) TimeZone(ctx context.Context) (string, error) {
	body, err := c.call(ctx, http.MethodGet, "config", nil)
	if err != nil {
		return "", err
	}
	defer body.Close()
	var config struct {
		TimeZone string `json:"time_zone"`
	}
	if err := json.NewDecoder(body).Decode(&config); err != nil {
		return "", err
	}
	if config.TimeZone == "" {
		return "", errors.New("Home Assistant did not tell its time zone")
	}
	return config.TimeZone, nil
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
	address, err := url.JoinPath(c.base, path)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, method, address, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK && res.StatusCode != http.StatusCreated {
		res.Body.Close()
		return nil, statusError(res.StatusCode)
	}
	return res.Body, nil
}

type statusError int

func (e statusError) Error() string {
	return fmt.Sprintf("Home Assistant answered %d %s", int(e), http.StatusText(int(e)))
}

// SetState creates or updates an entity. Home Assistant forgets it when it restarts.
func (c *Client) SetState(ctx context.Context, entityID, state string, attributes map[string]any) error {
	return c.send(ctx, http.MethodPost, "states/"+entityID, map[string]any{"state": state, "attributes": attributes})
}

// RemoveState removes an entity made by SetState. One that does not exist is no error.
func (c *Client) RemoveState(ctx context.Context, entityID string) error {
	err := c.send(ctx, http.MethodDelete, "states/"+entityID, nil)
	if errors.Is(err, statusError(http.StatusNotFound)) {
		return nil
	}
	return err
}

// phonePrefix starts the notify action of every phone with the Home Assistant app.
const phonePrefix = "mobile_app_"

// Phones lists the notify actions of the phones and tablets that can be reached, sorted.
func (c *Client) Phones(ctx context.Context) ([]string, error) {
	body, err := c.call(ctx, http.MethodGet, "services", nil)
	if err != nil {
		return nil, err
	}
	defer body.Close()
	var domains []struct {
		Domain   string              `json:"domain"`
		Services map[string]struct{} `json:"services"`
	}
	if err := json.NewDecoder(body).Decode(&domains); err != nil {
		return nil, err
	}
	phones := []string{}
	for _, d := range domains {
		if d.Domain != "notify" {
			continue
		}
		for name := range d.Services {
			if strings.HasPrefix(name, phonePrefix) {
				phones = append(phones, name)
			}
		}
	}
	slices.Sort(phones)
	return phones, nil
}

// Notification is a message for a phone. A later one with the same tag replaces it.
type Notification struct {
	Title, Message, Tag string
}

// Notify sends a notification to one of Phones. Tapping it opens the app.
func (c *Client) Notify(ctx context.Context, phone string, n Notification) error {
	data := map[string]any{"tag": n.Tag, "group": "fitness-tracker", "channel": "Fitness Tracker"}
	if page := c.page(ctx); page != "" {
		data["url"], data["clickAction"] = page, page // iPhone, Android
	}
	return c.send(ctx, http.MethodPost, "services/notify/"+phone,
		map[string]any{"title": n.Title, "message": n.Message, "data": data})
}

// Clear takes a notification off the phone again.
func (c *Client) Clear(ctx context.Context, phone, tag string) error {
	return c.send(ctx, http.MethodPost, "services/notify/"+phone,
		map[string]any{"message": "clear_notification", "data": map[string]any{"tag": tag}})
}

// page is the address of this app inside Home Assistant, or "" if the Supervisor does
// not tell. An app that is shown in the sidebar has its own page there.
func (c *Client) page(ctx context.Context) string {
	if c.Page != "" {
		return c.Page
	}
	body, err := c.call(ctx, http.MethodGet, "../../addons/self/info", nil)
	if err != nil {
		return ""
	}
	defer body.Close()
	var answer struct {
		Data struct {
			Slug  string `json:"slug"`
			Panel bool   `json:"ingress_panel"`
		} `json:"data"`
	}
	if json.NewDecoder(body).Decode(&answer) != nil || answer.Data.Slug == "" {
		return ""
	}
	if !answer.Data.Panel {
		return "/app/" + answer.Data.Slug
	}
	return "/" + answer.Data.Slug
}

func (c *Client) send(ctx context.Context, method, path string, in any) error {
	var body []byte
	if in != nil {
		var err error
		if body, err = json.Marshal(in); err != nil {
			return err
		}
	}
	out, err := c.call(ctx, method, path, body)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(io.Discard, out)
	return err
}
