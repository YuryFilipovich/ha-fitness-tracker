// Package daysoff keeps the rest, sick and holiday days that pause a streak.
//
// That a day was off is visible to the household, like everything else. The reason can
// be about someone's health, so it is handed out only to the login that marked the day,
// and only while that login is linked to the profile. A profile without a login has no
// owner to tell apart, so there everyone may mark days and see the reasons.
package daysoff

import (
	"context"
	"database/sql"
	"net/http"
	"slices"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/ingress"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/people"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/web"
)

const (
	// The most that can be marked at once, and how far ahead.
	maxDays  = 366
	maxAhead = 366
)

var reasons = []string{"rest", "sick", "holiday"}

// Query lists a person's days off, oldest first. Its arguments are the person and the
// two results of Viewer.
const Query = `SELECT date, CASE WHEN ?3 AND ha_user_id IN ('', ?2) THEN reason END AS reason
	FROM days_off WHERE person_id = ?1 ORDER BY date`

// Viewer returns the login behind the request, and whether the reasons of this profile
// may be shown to it. The login is "" for a profile without one.
func Viewer(ctx context.Context, db *sql.DB, person int64) (login string, may bool, err error) {
	var owner sql.NullString
	if err := db.QueryRowContext(ctx, `SELECT ha_user_id FROM people WHERE id = ?`, person).Scan(&owner); err != nil {
		return "", false, err
	}
	user, _ := ingress.UserFrom(ctx)
	if owner.Valid && owner.String != user.ID {
		return "", false, nil
	}
	return owner.String, true, nil
}

// Day is one marked day. Reason is nil for everyone who may not know it.
type Day struct {
	Date   string  `json:"date"`
	Reason *string `json:"reason"`
}

type answer struct {
	Today     string `json:"today"`
	MayChange bool   `json:"may_change"`
	// Private is whether the reasons stay with one login.
	Private bool  `json:"private"`
	Days    []Day `json:"days"` // oldest first, also those still to come
}

type api struct {
	db  *sql.DB
	now func() time.Time
}

// Register adds the days off:
//
//	GET /api/people/{person}/days-off
//	PUT /api/people/{person}/days-off   {"days": {"2027-03-02": "sick", "2027-03-03": null}}; null removes the mark
func Register(mux *http.ServeMux, db *sql.DB, now func() time.Time) {
	a := api{db, now}
	mux.HandleFunc("GET /api/people/{person}/days-off", func(w http.ResponseWriter, r *http.Request) {
		if person, ok := people.FromPath(w, r, db); ok {
			a.answer(w, r, person)
		}
	})
	mux.HandleFunc("PUT /api/people/{person}/days-off", a.put)
}

func (a api) answer(w http.ResponseWriter, r *http.Request, person int64) {
	login, may, err := Viewer(r.Context(), a.db, person)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	res := answer{Today: day.Of(a.now()), MayChange: may, Private: !may || login != "", Days: []Day{}}
	rows, err := a.db.QueryContext(r.Context(), Query, person, login, may)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var d Day
		if err := rows.Scan(&d.Date, &d.Reason); err != nil {
			web.ServerError(w, err)
			return
		}
		res.Days = append(res.Days, d)
	}
	if err := rows.Err(); err != nil {
		web.ServerError(w, err)
		return
	}
	web.JSON(w, http.StatusOK, res)
}

func (a api) put(w http.ResponseWriter, r *http.Request) {
	person, ok := people.Decider(w, r, a.db)
	if !ok {
		return
	}
	var in struct {
		Days map[string]*string `json:"days"`
	}
	if !web.Decode(w, r, &in) {
		return
	}
	if len(in.Days) == 0 || len(in.Days) > maxDays {
		web.Error(w, http.StatusBadRequest, "Choose from 1 to 366 days.")
		return
	}
	last := day.Of(a.now().AddDate(0, 0, maxAhead))
	for date, reason := range in.Days {
		switch {
		case !day.Valid(date):
			web.Error(w, http.StatusBadRequest, "The date must look like 2027-03-02.")
			return
		case reason != nil && !slices.Contains(reasons, *reason):
			web.Error(w, http.StatusBadRequest, "The reason must be rest, sick or holiday.")
			return
		case reason != nil && date > last:
			web.Error(w, http.StatusBadRequest, "Days can be marked up to a year ahead.")
			return
		}
	}
	login, _, err := Viewer(r.Context(), a.db, person)
	if err == nil {
		err = a.save(r.Context(), person, login, in.Days)
	}
	if err != nil {
		web.ServerError(w, err)
		return
	}
	a.answer(w, r, person)
}

func (a api) save(ctx context.Context, person int64, login string, days map[string]*string) error {
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for date, reason := range days {
		if reason == nil {
			_, err = tx.ExecContext(ctx, `DELETE FROM days_off WHERE person_id = ? AND date = ?`, person, date)
		} else {
			_, err = tx.ExecContext(ctx, `INSERT INTO days_off (person_id, date, reason, ha_user_id) VALUES (?, ?, ?, ?)
				ON CONFLICT DO UPDATE SET reason = excluded.reason, ha_user_id = excluded.ha_user_id`, person, date, *reason, login)
		}
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}
