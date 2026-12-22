// Package styles keeps the CSS with which a person changes the look of the app
// for themselves.
//
// The page protects itself from what the CSS says: its Content-Security-Policy
// (frontend/index.html) stops anything loaded from another server, and
// frontend/src/lib/customcss leaves out CSS that hides the way back.
package styles

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/ingress"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/people"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/web"
)

const maxCSS = 100_000 // bytes

type handler struct {
	db      *sql.DB
	allowed bool
}

type style struct {
	// Allowed is false when own CSS is switched off for everyone in the app's
	// configuration in Home Assistant. What was saved is kept.
	Allowed bool   `json:"allowed"`
	CSS     string `json:"css"` // empty means the app's own look
}

// Register adds the routes. allowed is the custom_css option.
func Register(mux *http.ServeMux, db *sql.DB, allowed bool) {
	h := handler{db, allowed}
	mux.HandleFunc("GET /api/people/{person}/css", h.get)
	mux.HandleFunc("PUT /api/people/{person}/css", h.put)
}

// Allowed reads the custom_css option from the file in which Home Assistant
// passes the app's configuration. Without the file or the option it is on.
func Allowed(path string) bool {
	options := struct {
		CustomCSS bool `json:"custom_css"`
	}{true}
	body, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return true
	}
	if err == nil {
		err = json.Unmarshal(body, &options)
	}
	if err != nil {
		log.Printf("read options: %v", err)
		return true
	}
	return options.CustomCSS
}

func (h handler) get(w http.ResponseWriter, r *http.Request) {
	person, ok := people.FromPath(w, r, h.db)
	if !ok {
		return
	}
	s := style{Allowed: h.allowed}
	err := h.db.QueryRowContext(r.Context(), `SELECT css FROM own_css WHERE person_id = ?`, person).Scan(&s.CSS)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		web.ServerError(w, err)
		return
	}
	web.JSON(w, http.StatusOK, s)
}

func (h handler) put(w http.ResponseWriter, r *http.Request) {
	person, ok := people.FromPath(w, r, h.db)
	if !ok {
		return
	}
	var in struct {
		CSS string `json:"css"`
	}
	if !web.Decode(w, r, &in) {
		return
	}
	if strings.TrimSpace(in.CSS) == "" {
		in.CSS = ""
	}
	if len(in.CSS) > maxCSS {
		web.Error(w, http.StatusBadRequest, "The CSS is too long. Up to 100 KB can be saved.")
		return
	}

	// Nobody else may change how the app looks for a person with a login.
	var owner sql.NullString
	if err := h.db.QueryRowContext(r.Context(), `SELECT ha_user_id FROM people WHERE id = ?`, person).Scan(&owner); err != nil {
		web.ServerError(w, err)
		return
	}
	if user, _ := ingress.UserFrom(r.Context()); owner.Valid && owner.String != user.ID {
		web.Error(w, http.StatusForbidden, "This profile belongs to another login.")
		return
	}

	var err error
	if in.CSS == "" {
		_, err = h.db.ExecContext(r.Context(), `DELETE FROM own_css WHERE person_id = ?`, person)
	} else {
		_, err = h.db.ExecContext(r.Context(), `INSERT INTO own_css (person_id, css) VALUES (?, ?)
			ON CONFLICT (person_id) DO UPDATE SET css = excluded.css`, person, in.CSS)
	}
	if err != nil {
		web.ServerError(w, err)
		return
	}
	web.JSON(w, http.StatusOK, style{h.allowed, in.CSS})
}
