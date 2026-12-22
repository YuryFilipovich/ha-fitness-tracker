package ha

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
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
	if err != nil || len(list) != 1 || list[0].State != "12" || list[0].Attributes["unit_of_measurement"] != "steps" {
		t.Fatalf("Sensors = %v, %v", list, err)
	}
	if out, err := c.Template(ctx, `{{ "x" }}`); err != nil || out != `{"template":"{{ \"x\" }}"}` {
		t.Fatalf("Template sent %s, %v", out, err)
	}
	if _, err := New(srv.URL+"/core/api/", "wrong").Sensors(ctx); err == nil {
		t.Fatal("a refused token gave no error")
	}
}
