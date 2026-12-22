package people

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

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
