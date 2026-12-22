package exercises

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/web"
)

type handler struct {
	store *Store
	now   func() time.Time
}

// Register adds the exercise routes. now is replaced in tests.
//
//	GET /api/people/{person}/exercise-days/{date}             date may be "today"
//	PUT /api/people/{person}/exercise-days/{date}/{exercise}
//
// Everyone draws from one list of exercises, and chooses which to see in which order:
//
//	GET  /api/people/{person}/exercises
//	POST /api/people/{person}/exercises        adds one, shown to this person only
//	PUT  /api/people/{person}/exercises        {"ids": [...]} sets this person's order
//	PUT  /api/people/{person}/exercises/{id}         changes it for everyone
//	PUT  /api/people/{person}/exercises/{id}/shown   {"shown": false} hides it for this person
func Register(mux *http.ServeMux, db *sql.DB, now func() time.Time) {
	h := handler{store: NewStore(db), now: now}
	mux.HandleFunc("GET /api/people/{person}/exercise-days/{date}", h.getDay)
	mux.HandleFunc("PUT /api/people/{person}/exercise-days/{date}/{exercise}", h.putLog)
	mux.HandleFunc("GET /api/people/{person}/exercises", h.list)
	mux.HandleFunc("POST /api/people/{person}/exercises", h.put)
	mux.HandleFunc("PUT /api/people/{person}/exercises", h.order)
	mux.HandleFunc("PUT /api/people/{person}/exercises/{id}", h.put)
	mux.HandleFunc("PUT /api/people/{person}/exercises/{id}/shown", h.show)
}

func (h handler) today() string { return day.Of(h.now()) }

func (h handler) parse(r *http.Request) (person int64, date string, err error) {
	person, err = strconv.ParseInt(r.PathValue("person"), 10, 64)
	if err != nil {
		return 0, "", ErrPersonNotFound
	}
	date = r.PathValue("date")
	if date == "today" {
		return person, h.today(), nil
	}
	if !day.Valid(date) {
		return 0, "", invalid("The date must look like 2027-03-02.")
	}
	if date > h.today() {
		return 0, "", invalid("The date is in the future.")
	}
	return person, date, nil
}

func (h handler) getDay(w http.ResponseWriter, r *http.Request) {
	person, date, err := h.parse(r)
	if err != nil {
		writeError(w, err)
		return
	}
	exercises, err := h.store.Day(r.Context(), person, date)
	if err != nil {
		writeError(w, err)
		return
	}
	web.JSON(w, http.StatusOK, map[string]any{"date": date, "today": h.today(), "exercises": exercises})
}

func (h handler) putLog(w http.ResponseWriter, r *http.Request) {
	person, date, err := h.parse(r)
	if err != nil {
		writeError(w, err)
		return
	}
	var body struct {
		Log      *Log `json:"log"`
		Expected *Log `json:"expected"`
	}
	if !web.Decode(w, r, &body) {
		return
	}
	if body.Log == nil || body.Expected == nil {
		writeError(w, invalid("The request must hold log and expected."))
		return
	}
	stored, err := h.store.Replace(r.Context(), person, r.PathValue("exercise"), date, *body.Log, *body.Expected, h.now())
	if errors.Is(err, ErrChanged) {
		web.JSON(w, http.StatusConflict, map[string]any{"error": err.Error(), "log": stored})
		return
	}
	if err != nil {
		writeError(w, err)
		return
	}
	if stored.Sets == nil {
		stored.Sets = []int{}
	}
	web.JSON(w, http.StatusOK, map[string]any{"log": stored})
}

func writeError(w http.ResponseWriter, err error) {
	var bad InvalidError
	switch {
	case errors.As(err, &bad):
		web.Error(w, http.StatusBadRequest, bad.Message)
	case errors.Is(err, ErrPersonNotFound), errors.Is(err, ErrExerciseNotFound):
		web.Error(w, http.StatusNotFound, err.Error())
	default:
		web.ServerError(w, err)
	}
}
