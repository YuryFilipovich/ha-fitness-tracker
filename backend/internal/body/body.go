// Package body keeps weight, body fat and waist measurements, which are private.
//
// Everything else in the app is shared by the household. Measurements are handed out
// only to the Home Assistant login that entered them, and only while that login is
// linked to the profile. Nothing outside this package may read its tables, except
// the export, which asks Owner first.
package body

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/ingress"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/metrics"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/people"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/web"
)

const (
	minGrams, maxGrams = 20_000, 400_000
	minMM, maxMM       = 300, 2_500
	minFat, maxFat     = 20, 750 // tenths of a per cent
)

// Owner returns the login behind the request if this profile is linked to it. For
// everybody else, also when Home Assistant sent no login, it returns "".
func Owner(ctx context.Context, db *sql.DB, person int64) (string, error) {
	u, ok := ingress.UserFrom(ctx)
	if !ok || u.ID == "" {
		return "", nil
	}
	var linked bool
	err := db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM people WHERE id = ? AND ha_user_id = ?)`, person, u.ID).Scan(&linked)
	if err != nil || !linked {
		return "", err
	}
	return u.ID, nil
}

// Entry is what was measured on one day. Nil means not measured.
type Entry struct {
	Date    string `json:"date"`
	WeightG *int64 `json:"weight_g"`
	WaistMM *int64 `json:"waist_mm"`
	Fat     *int64 `json:"fat_permille"`
	// Whether a sensor gave the value.
	WeightAuto bool `json:"weight_auto"`
	FatAuto    bool `json:"fat_auto"`
}

// Sensors are the ones chosen in Settings. Empty means that it is typed by hand.
type Sensors struct {
	Weight string `json:"weight"`
	Fat    string `json:"fat"`
}

type answer struct {
	On    bool   `json:"on"`
	Today string `json:"today"`
	// Saved is how many entries there are, also while measurements are switched off.
	Saved   int     `json:"saved"`
	Entries []Entry `json:"entries"` // oldest first; empty while switched off
	Sensors Sensors `json:"sensors"`
	// Unsaved tells what the sensors say that is not among the measurements, and why.
	Unsaved []Unsaved `json:"unsaved"`
}

type Service struct {
	db  *sql.DB
	src metrics.Source
	now func() time.Time

	mu     sync.Mutex
	latest map[sensor]Unsaved // what the last look at each sensor could not save
}

func New(db *sql.DB, src metrics.Source, now func() time.Time) *Service {
	return &Service{db: db, src: src, now: now, latest: map[sensor]Unsaved{}}
}

// Register adds the measurements. Every route answers 403 to anyone but the owner.
//
//	GET    /api/people/{person}/body
//	PUT    /api/people/{person}/body          {"on": true}
//	DELETE /api/people/{person}/body          deletes every measurement
//	PUT    /api/people/{person}/body/{date}   {"weight_g": 80500, "waist_mm": null}; what is not sent stays
//	PUT    /api/people/{person}/body/sensors  {"weight": "sensor.example_weight", "fat": ""}
func (a *Service) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/people/{person}/body", a.get)
	mux.HandleFunc("PUT /api/people/{person}/body", a.turn)
	mux.HandleFunc("DELETE /api/people/{person}/body", a.clear)
	mux.HandleFunc("PUT /api/people/{person}/body/{date}", a.put)
	mux.HandleFunc("PUT /api/people/{person}/body/sensors", a.choose)
}

// owner answers the request itself and returns false if it does not come from the
// login that this profile is linked to.
func (a *Service) owner(w http.ResponseWriter, r *http.Request) (person int64, login string, ok bool) {
	person, ok = people.FromPath(w, r, a.db)
	if !ok {
		return 0, "", false
	}
	login, err := Owner(r.Context(), a.db, person)
	if err != nil {
		web.ServerError(w, err)
		return 0, "", false
	}
	if login == "" {
		web.Error(w, http.StatusForbidden, "Measurements are private. Only the Home Assistant login linked to this person can open them.")
		return 0, "", false
	}
	return person, login, true
}

func (a *Service) get(w http.ResponseWriter, r *http.Request) {
	if person, login, ok := a.owner(w, r); ok {
		a.answer(w, r, person, login)
	}
}

func (a *Service) answer(w http.ResponseWriter, r *http.Request, person int64, login string) {
	res := answer{Today: day.Of(a.now()), Entries: []Entry{}, Unsaved: []Unsaved{}}
	if err := a.db.QueryRowContext(r.Context(), `SELECT
		EXISTS (SELECT 1 FROM body_people WHERE person_id = ?1 AND ha_user_id = ?2),
		(SELECT COUNT(*) FROM body_measurements WHERE person_id = ?1 AND ha_user_id = ?2),
		IFNULL((SELECT entity_id FROM body_sensors WHERE person_id = ?1 AND ha_user_id = ?2 AND metric = 'weight'), ''),
		IFNULL((SELECT entity_id FROM body_sensors WHERE person_id = ?1 AND ha_user_id = ?2 AND metric = 'fat'), '')`,
		person, login).Scan(&res.On, &res.Saved, &res.Sensors.Weight, &res.Sensors.Fat); err != nil {
		web.ServerError(w, err)
		return
	}
	if res.On {
		rows, err := a.db.QueryContext(r.Context(), `SELECT date, weight_g, waist_mm, fat_permille, weight_auto, fat_auto FROM body_measurements
			WHERE person_id = ? AND ha_user_id = ? ORDER BY date`, person, login)
		if err != nil {
			web.ServerError(w, err)
			return
		}
		defer rows.Close()
		for rows.Next() {
			var e Entry
			if err := rows.Scan(&e.Date, &e.WeightG, &e.WaistMM, &e.Fat, &e.WeightAuto, &e.FatAuto); err != nil {
				web.ServerError(w, err)
				return
			}
			res.Entries = append(res.Entries, e)
		}
		if err := rows.Err(); err != nil {
			web.ServerError(w, err)
			return
		}
		res.Unsaved = a.unsaved(person, login, res.Sensors, res.Entries)
	}
	web.JSONIfChanged(w, r, res)
}

func (a *Service) turn(w http.ResponseWriter, r *http.Request) {
	person, login, ok := a.owner(w, r)
	if !ok {
		return
	}
	var in struct {
		On *bool `json:"on"`
	}
	if !web.Decode(w, r, &in) {
		return
	}
	if in.On == nil {
		web.Error(w, http.StatusBadRequest, "The request must hold on.")
		return
	}
	query := `DELETE FROM body_people WHERE person_id = ? AND ha_user_id = ?`
	if *in.On {
		query = `INSERT INTO body_people VALUES (?, ?) ON CONFLICT DO NOTHING`
	}
	if _, err := a.db.ExecContext(r.Context(), query, person, login); err != nil {
		web.ServerError(w, err)
		return
	}
	if *in.On {
		a.readNow(r)
	}
	a.answer(w, r, person, login)
}

func (a *Service) clear(w http.ResponseWriter, r *http.Request) {
	person, login, ok := a.owner(w, r)
	if !ok {
		return
	}
	if _, err := a.db.ExecContext(r.Context(), `DELETE FROM body_measurements WHERE person_id = ? AND ha_user_id = ?`, person, login); err != nil {
		web.ServerError(w, err)
		return
	}
	a.answer(w, r, person, login)
}

func (a *Service) put(w http.ResponseWriter, r *http.Request) {
	person, login, ok := a.owner(w, r)
	if !ok {
		return
	}
	date := r.PathValue("date")
	if !day.Valid(date) {
		web.Error(w, http.StatusBadRequest, "The date must look like 2027-03-02.")
		return
	}
	if date > day.Of(a.now()) {
		web.Error(w, http.StatusBadRequest, "The date is in the future.")
		return
	}
	var in struct {
		WeightG change `json:"weight_g"`
		WaistMM change `json:"waist_mm"`
		Fat     change `json:"fat_permille"`
	}
	if !web.Decode(w, r, &in) {
		return
	}
	switch {
	case !in.WeightG.within(minGrams, maxGrams):
		web.Error(w, http.StatusBadRequest, "Weight must be from 20 to 400 kg (45 to 880 lb).")
		return
	case !in.WaistMM.within(minMM, maxMM):
		web.Error(w, http.StatusBadRequest, "Waist must be from 30 to 250 cm (12 to 98 in).")
		return
	case !in.Fat.within(minFat, maxFat):
		web.Error(w, http.StatusBadRequest, "Body fat must be from 2 to 75%.")
		return
	}
	if err := a.save(r.Context(), person, login, date, in.WeightG, in.WaistMM, in.Fat); err != nil {
		web.ServerError(w, err)
		return
	}
	a.answer(w, r, person, login)
}

// change separates "not sent" (leave alone) from null (delete the value). A page that was
// opened before a sensor was read must not delete what the sensor gave.
type change struct {
	sent  bool
	value *int64
}

func (c *change) UnmarshalJSON(b []byte) error {
	c.sent = true
	return json.Unmarshal(b, &c.value) // null gives nil
}

func (c change) within(low, high int64) bool {
	return c.value == nil || (*c.value >= low && *c.value <= high)
}

// save writes what was typed. A day without any value is deleted.
func (a *Service) save(ctx context.Context, person int64, login, date string, weight, waist, fat change) error {
	tx, err := a.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var e Entry
	err = tx.QueryRowContext(ctx, `SELECT weight_g, waist_mm, fat_permille, weight_auto, fat_auto FROM body_measurements
		WHERE person_id = ? AND ha_user_id = ? AND date = ?`, person, login, date).Scan(&e.WeightG, &e.WaistMM, &e.Fat, &e.WeightAuto, &e.FatAuto)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if weight.sent {
		e.WeightG, e.WeightAuto = weight.value, false
	}
	if waist.sent {
		e.WaistMM = waist.value
	}
	if fat.sent {
		e.Fat, e.FatAuto = fat.value, false
	}
	if e.WeightG == nil && e.WaistMM == nil && e.Fat == nil {
		_, err = tx.ExecContext(ctx, `DELETE FROM body_measurements WHERE person_id = ? AND ha_user_id = ? AND date = ?`, person, login, date)
	} else {
		_, err = tx.ExecContext(ctx, `INSERT INTO body_measurements
			(person_id, ha_user_id, date, weight_g, waist_mm, fat_permille, weight_auto, fat_auto) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT DO UPDATE SET weight_g = excluded.weight_g, waist_mm = excluded.waist_mm, fat_permille = excluded.fat_permille,
				weight_auto = excluded.weight_auto, fat_auto = excluded.fat_auto`,
			person, login, date, e.WeightG, e.WaistMM, e.Fat, e.WeightAuto, e.FatAuto)
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}
