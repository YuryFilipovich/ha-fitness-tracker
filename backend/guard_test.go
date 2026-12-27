package main

import (
	"strings"
	"testing"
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
