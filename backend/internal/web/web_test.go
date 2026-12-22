package web

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func TestJSONIfChanged(t *testing.T) {
	ask := func(value any, tag string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("If-None-Match", tag)
		w := httptest.NewRecorder()
		JSONIfChanged(w, r, value)
		return w
	}
	first := ask(map[string]int{"steps": 1}, "")
	tag := first.Header().Get("ETag")
	if first.Code != http.StatusOK || tag == "" || first.Body.String() != "{\"steps\":1}\n" {
		t.Fatalf("first answer: %d %q %q", first.Code, tag, first.Body)
	}
	if n := first.Header().Get("Content-Length"); n != strconv.Itoa(first.Body.Len()) {
		t.Errorf("Content-Length = %q", n)
	}
	for _, sent := range []string{tag, "W/" + tag} {
		if same := ask(map[string]int{"steps": 1}, sent); same.Code != http.StatusNotModified || same.Body.Len() != 0 {
			t.Errorf("unchanged with %s: %d %q", sent, same.Code, same.Body)
		}
	}
	if changed := ask(map[string]int{"steps": 2}, tag); changed.Code != http.StatusOK || changed.Header().Get("ETag") == tag {
		t.Errorf("changed: %d %q", changed.Code, changed.Header().Get("ETag"))
	}
}
