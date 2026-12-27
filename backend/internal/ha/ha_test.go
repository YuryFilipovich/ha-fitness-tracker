package ha

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func TestClient(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret" {
			w.WriteHeader(401)
			return
		}
		switch r.Method + " " + r.URL.Path {
		case "GET /core/api/states":
			io.WriteString(w, `[{"entity_id":"sensor.a","state":"12","attributes":{"unit_of_measurement":"steps"}},{"entity_id":"light.b","state":"on"}]`)
		case "POST /core/api/template":
			body, _ := io.ReadAll(r.Body)
			w.Write(body)
		default:
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	ctx := context.Background()
	c := New(srv.URL+"/core/api/", "secret")

	list, err := c.Sensors(ctx)
	if err != nil || len(list) != 1 || list[0].State != "12" || list[0].Attributes.Unit != "steps" {
		t.Fatalf("Sensors = %v, %v", list, err)
	}
	if out, err := c.Template(ctx, `{{ "x" }}`); err != nil || out != `{"template":"{{ \"x\" }}"}` {
		t.Fatalf("Template sent %s, %v", out, err)
	}
	if _, err := New(srv.URL+"/core/api/", "wrong").Sensors(ctx); err == nil {
		t.Fatal("a refused token gave no error")
	}
}

// home is a small Home Assistant that writes down what it is told.
func home(t *testing.T, answers map[string]string) (*Client, *[]string) {
	t.Helper()
	told := &[]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		*told = append(*told, strings.TrimSpace(r.Method+" "+r.URL.Path+" "+string(body)))
		answer, ok := answers[r.Method+" "+r.URL.Path]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if answer == "500" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		io.WriteString(w, answer)
	}))
	t.Cleanup(srv.Close)
	return New(srv.URL+"/core/api/", "secret"), told
}

func TestOwnSensors(t *testing.T) {
	c, told := home(t, map[string]string{"POST /core/api/states/sensor.a": "{}", "DELETE /core/api/states/sensor.a": "{}", "DELETE /core/api/states/sensor.broken": "500"})
	ctx := context.Background()
	if err := c.SetState(ctx, "sensor.a", "12", map[string]any{"friendly_name": "Łucja"}); err != nil {
		t.Error(err)
	}
	if err := c.RemoveState(ctx, "sensor.a"); err != nil {
		t.Error(err)
	}
	if err := c.RemoveState(ctx, "sensor.gone"); err != nil {
		t.Errorf("one that is not there: %v", err)
	}
	if err := c.RemoveState(ctx, "sensor.broken"); err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("a failure: %v", err)
	}
	if want := `POST /core/api/states/sensor.a {"attributes":{"friendly_name":"Łucja"},"state":"12"}`; (*told)[0] != want {
		t.Errorf("sent %s", (*told)[0])
	}
}

func TestPhones(t *testing.T) {
	c, told := home(t, map[string]string{
		"GET /core/api/services": `[{"domain":"light","services":{"mobile_app_lamp":{}}},
			{"domain":"notify","services":{"notify":{},"mobile_app_b":{"fields":{}},"mobile_app_a":{}}}]`,
		"POST /core/api/services/notify/mobile_app_a": "[]",
		"GET /addons/self/info":                       `{"data":{"slug":"abc_fitness","ingress_panel":true}}`,
	})
	ctx := context.Background()
	if got, err := c.Phones(ctx); err != nil || !slices.Equal(got, []string{"mobile_app_a", "mobile_app_b"}) {
		t.Errorf("%v, %v", got, err)
	}
	if err := c.Notify(ctx, "mobile_app_a", Notification{"Title", "Text", "tag"}); err != nil {
		t.Error(err)
	}
	sent := (*told)[len(*told)-1]
	for _, want := range []string{`"title":"Title"`, `"message":"Text"`, `"tag":"tag"`, `"url":"/`, `"clickAction":"/`, "abc_fitness"} {
		if !strings.Contains(sent, want) {
			t.Errorf("%s is missing in %s", want, sent)
		}
	}
	if err := c.Clear(ctx, "mobile_app_a", "tag"); err != nil {
		t.Error(err)
	}
	if sent := (*told)[len(*told)-1]; !strings.Contains(sent, `"message":"clear_notification"`) || !strings.Contains(sent, `"tag":"tag"`) {
		t.Errorf("sent %s", sent)
	}
	if err := c.Notify(ctx, "mobile_app_gone", Notification{"Title", "Text", "tag"}); err == nil {
		t.Error("a phone that is gone gave no error")
	}
}

// Without its own address the notification still has to arrive.
func TestNotifyWithoutAPage(t *testing.T) {
	c, told := home(t, map[string]string{"POST /core/api/services/notify/mobile_app_a": "[]", "GET /addons/self/info": "500"})
	if err := c.Notify(context.Background(), "mobile_app_a", Notification{"Title", "Text", "tag"}); err != nil {
		t.Error(err)
	}
	if sent := (*told)[len(*told)-1]; strings.Contains(sent, "clickAction") {
		t.Errorf("sent %s", sent)
	}
}

// Home Assistant in Docker has no Supervisor to ask, so the page is a setting.
func TestNotifyWithAPageFromTheSettings(t *testing.T) {
	c, told := home(t, map[string]string{"POST /core/api/services/notify/mobile_app_a": "[]"})
	c.Page = "/fitness"
	if err := c.Notify(context.Background(), "mobile_app_a", Notification{"Title", "Text", "tag"}); err != nil {
		t.Error(err)
	}
	if len(*told) != 1 || !strings.Contains((*told)[0], `"clickAction":"/fitness"`) {
		t.Errorf("sent %s", *told)
	}
}

// An answer that was cut off may not look like a home with fewer sensors.
func TestCutOffAnswers(t *testing.T) {
	for _, answer := range []string{"", "[", `[{"entity_id":"sensor.a","state":"1"}`, `[{"entity_id":"sensor.a"`, "<html>", "null"} {
		c, _ := home(t, map[string]string{"GET /core/api/states": answer, "GET /core/api/services": answer})
		if got, err := c.Sensors(context.Background()); err == nil && len(got) > 0 || err == nil && answer != "null" {
			t.Errorf("sensors from %q: %v, %v", answer, got, err)
		}
		if got, err := c.Phones(context.Background()); err == nil && answer != "null" {
			t.Errorf("phones from %q: %v", answer, got)
		}
	}
}
