package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/ha"
)

func TestGuardFromEnv(t *testing.T) {
	long := strings.Repeat("s", 32)
	for name, c := range map[string]struct {
		env map[string]string
		ok  bool
	}{
		"app in Home Assistant": {nil, true},
		"Docker":                {map[string]string{"FITNESS_SECRET": long, "FITNESS_HA_URL": "http://ha/api/", "FITNESS_HA_TOKEN": "t"}, true},
		"empty secret":          {map[string]string{"FITNESS_SECRET": "", "FITNESS_HA_URL": "http://ha/api/", "FITNESS_HA_TOKEN": "t"}, false},
		"short secret":          {map[string]string{"FITNESS_SECRET": "short", "FITNESS_HA_URL": "http://ha/api/", "FITNESS_HA_TOKEN": "t"}, false},
		"no token":              {map[string]string{"FITNESS_SECRET": long, "FITNESS_HA_URL": "http://ha/api/"}, false},
	} {
		t.Run(name, func(t *testing.T) {
			for k, v := range c.env {
				t.Setenv(k, v)
			}
			if _, err := guardFromEnv(); (err == nil) != c.ok {
				t.Errorf("got error %v", err)
			}
		})
	}
}

// After a restart of the computer the app in Docker is often ready before Home Assistant.
func TestWaitForZone(t *testing.T) {
	before := day.Location().String()
	t.Cleanup(func() { _ = day.Use(before) })
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls++; calls < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(`{"time_zone":"America/Los_Angeles"}`))
	}))
	defer server.Close()
	client := ha.New(server.URL+"/api/", "token")
	if err := waitForZone(t.Context(), client, time.Millisecond); err != nil {
		t.Fatal(err)
	}
	if got := day.Location().String(); got != "America/Los_Angeles" || calls != 3 {
		t.Errorf("zone %s after %d calls", got, calls)
	}

	stopped, stop := context.WithCancel(t.Context())
	stop()
	if err := waitForZone(stopped, client, time.Hour); err == nil {
		t.Error("a stopped app did not stop waiting")
	}
}
