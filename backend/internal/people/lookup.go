package people

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/ingress"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/web"
)

// FromPath returns the person named by {person} in the route. If there is none,
// it answers the request and returns false.
func FromPath(w http.ResponseWriter, r *http.Request, db *sql.DB) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("person"), 10, 64)
	if err != nil {
		web.Error(w, http.StatusNotFound, "This person does not exist.")
		return 0, false
	}
	switch err := db.QueryRowContext(r.Context(), `SELECT id FROM people WHERE id = ?`, id).Scan(&id); {
	case errors.Is(err, sql.ErrNoRows):
		web.Error(w, http.StatusNotFound, "This person does not exist.")
		return 0, false
	case err != nil:
		web.ServerError(w, err)
		return 0, false
	}
	return id, true
}

// MayDecide reports whether this login may decide for a person. A profile linked
// to a login is decided on from that login only. One without a login of its own
// can be decided on by anyone, because its owner has no other way.
func MayDecide(r *http.Request, db *sql.DB, person int64) (bool, error) {
	var owner sql.NullString
	if err := db.QueryRowContext(r.Context(), `SELECT ha_user_id FROM people WHERE id = ?`, person).Scan(&owner); err != nil {
		return false, err
	}
	user, _ := ingress.UserFrom(r.Context())
	return !owner.Valid || owner.String == user.ID, nil
}

// Decider is FromPath for changes that only the person may make. It answers the
// request itself if someone else asks.
func Decider(w http.ResponseWriter, r *http.Request, db *sql.DB) (int64, bool) {
	person, ok := FromPath(w, r, db)
	if !ok {
		return 0, false
	}
	allowed, err := MayDecide(r, db, person)
	if err != nil {
		web.ServerError(w, err)
		return 0, false
	}
	if !allowed {
		web.Error(w, http.StatusForbidden, "This profile belongs to another login. Only that person can decide this.")
		return 0, false
	}
	return person, true
}

// Runs reports whether a person wants to see anything about runs.
func Runs(ctx context.Context, db *sql.DB, person int64) (bool, error) {
	var running bool
	err := db.QueryRowContext(ctx, `SELECT running FROM people WHERE id = ?`, person).Scan(&running)
	return running, err
}
