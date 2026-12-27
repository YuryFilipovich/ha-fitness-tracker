// Package people manages profiles, step goals and the link between a profile
// and a Home Assistant login.
package people

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/ha"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/ingress"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/metrics"
	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/web"
)

// firstYear is the first year with step goals. Goals set before it starts are
// saved for it.
const firstYear = 2027

var (
	colourRE = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	sensorRE = regexp.MustCompile(`^sensor\.[a-z0-9_]+$`)
)

// SensorLister lists the sensors that can be picked for a person.
type SensorLister interface {
	Sensors(ctx context.Context) ([]ha.State, error)
}

// Person is one profile. GoalYear is the year that StepGoal belongs to.
type Person struct {
	ID int64 `json:"id"`
	input
	GoalYear int `json:"goal_year"`
	// Running is whether this person wants to see anything about runs.
	Running bool `json:"running"`
	Units
	// DaysOff is whether this person wants to mark rest, sick and holiday days.
	DaysOff bool `json:"days_off"`
	// Island is whether this person wants an island that grows with the year.
	Island bool `json:"island"`
}

type input struct {
	Name           string `json:"name"`
	Colour         string `json:"colour"`
	StepSensor     string `json:"step_sensor"`
	DistanceSensor string `json:"distance_sensor"`
	SleepSensor    string `json:"sleep_sensor"`
	StepGoal       *int64 `json:"step_goal"` // null means no goal
}

type api struct {
	db      *sql.DB
	sensors SensorLister
	now     func() time.Time
}

// Register adds the people, login and sensor list routes.
func Register(mux *http.ServeMux, db *sql.DB, sensors SensorLister, now func() time.Time) {
	a := &api{db, sensors, now}
	mux.HandleFunc("GET /api/people", a.list)
	mux.HandleFunc("POST /api/people", a.create)
	mux.HandleFunc("PUT /api/people/{person_id}", a.update)
	mux.HandleFunc("PUT /api/people/{person}/running", a.setRunning)
	mux.HandleFunc("PUT /api/people/{person}/units", a.setUnits)
	mux.HandleFunc("PUT /api/people/{person}/days-off-shown", a.setDaysOff)
	mux.HandleFunc("GET /api/me", a.me)
	mux.HandleFunc("PUT /api/me", a.link)
	mux.HandleFunc("GET /api/sensors", a.listSensors)
}

func (a *api) goalYear() int {
	return max(a.now().In(day.Location()).Year(), firstYear)
}

func (a *api) list(w http.ResponseWriter, r *http.Request) {
	year := a.goalYear()
	rows, err := a.db.QueryContext(r.Context(), `
		SELECT p.id, p.name, p.colour, p.step_sensor, p.distance_sensor, p.sleep_sensor, p.running, p.days_off, p.island, p.distance_unit, p.weight_unit, g.target
		FROM people p LEFT JOIN step_goals g ON g.person_id = p.id AND g.year = ?
		ORDER BY p.id`, year)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	defer rows.Close()
	people := []Person{}
	for rows.Next() {
		p := Person{GoalYear: year}
		if err := rows.Scan(&p.ID, &p.Name, &p.Colour, &p.StepSensor, &p.DistanceSensor, &p.SleepSensor, &p.Running, &p.DaysOff, &p.Island, &p.Units.Distance, &p.Units.Weight, &p.StepGoal); err != nil {
			web.ServerError(w, err)
			return
		}
		people = append(people, p)
	}
	if err := rows.Err(); err != nil {
		web.ServerError(w, err)
		return
	}
	web.JSON(w, http.StatusOK, people)
}

func (a *api) create(w http.ResponseWriter, r *http.Request) { a.save(w, r, 0) }

func (a *api) update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("person_id"), 10, 64)
	if err != nil || id <= 0 {
		web.Error(w, http.StatusNotFound, "This person does not exist.")
		return
	}
	a.save(w, r, id)
}

// save adds a person when id is 0 and changes that person otherwise.
func (a *api) save(w http.ResponseWriter, r *http.Request, id int64) {
	var in input
	if !web.Decode(w, r, &in) {
		return
	}
	if msg := in.clean(); msg != "" {
		web.Error(w, http.StatusBadRequest, msg)
		return
	}
	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	defer tx.Rollback()

	var taken bool
	if err := tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM people WHERE name = ? AND id <> ?)`, in.Name, id).Scan(&taken); err != nil {
		web.ServerError(w, err)
		return
	}
	if taken {
		web.Error(w, http.StatusConflict, "Someone with this name already exists.")
		return
	}
	status := http.StatusOK
	var res sql.Result
	if id == 0 {
		status = http.StatusCreated
		res, err = tx.Exec(`INSERT INTO people (name, colour, step_sensor, distance_sensor, sleep_sensor, island_seed)
			VALUES (?, ?, ?, ?, ?, abs(random() % 2147483647))`,
			in.Name, in.Colour, in.StepSensor, in.DistanceSensor, in.SleepSensor)
		if err == nil {
			id, err = res.LastInsertId()
		}
	} else {
		res, err = tx.Exec(`UPDATE people SET name = ?, colour = ?, step_sensor = ?, distance_sensor = ?, sleep_sensor = ? WHERE id = ?`,
			in.Name, in.Colour, in.StepSensor, in.DistanceSensor, in.SleepSensor, id)
		if err == nil {
			if n, _ := res.RowsAffected(); n == 0 {
				web.Error(w, http.StatusNotFound, "This person does not exist.")
				return
			}
		}
	}
	if err != nil {
		web.ServerError(w, err)
		return
	}
	year := a.goalYear()
	if in.StepGoal == nil {
		_, err = tx.Exec(`DELETE FROM step_goals WHERE person_id = ? AND year = ?`, id, year)
	} else {
		_, err = tx.Exec(`INSERT INTO step_goals (person_id, year, target) VALUES (?, ?, ?)
			ON CONFLICT (person_id, year) DO UPDATE SET target = excluded.target`, id, year, *in.StepGoal)
	}
	saved := Person{ID: id, input: in, GoalYear: year}
	if err == nil {
		err = tx.QueryRow(`SELECT running, days_off, island, distance_unit, weight_unit FROM people WHERE id = ?`, id).
			Scan(&saved.Running, &saved.DaysOff, &saved.Island, &saved.Units.Distance, &saved.Units.Weight)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		web.ServerError(w, err)
		return
	}
	web.JSON(w, status, saved)
}

// setRunning shows or hides everything about runs for one person. The runs stay saved.
func (a *api) setRunning(w http.ResponseWriter, r *http.Request) {
	person, ok := FromPath(w, r, a.db)
	if !ok {
		return
	}
	var in struct {
		Running *bool `json:"running"`
	}
	if !web.Decode(w, r, &in) {
		return
	}
	if in.Running == nil {
		web.Error(w, http.StatusBadRequest, "The request must hold running.")
		return
	}
	if _, err := a.db.ExecContext(r.Context(), `UPDATE people SET running = ? WHERE id = ?`, *in.Running, person); err != nil {
		web.ServerError(w, err)
		return
	}
	web.JSON(w, http.StatusOK, in)
}

// setDaysOff shows or hides the buttons for days off. The marked days stay.
func (a *api) setDaysOff(w http.ResponseWriter, r *http.Request) {
	person, ok := FromPath(w, r, a.db)
	if !ok {
		return
	}
	var in struct {
		DaysOff *bool `json:"days_off"`
	}
	if !web.Decode(w, r, &in) {
		return
	}
	if in.DaysOff == nil {
		web.Error(w, http.StatusBadRequest, "The request must hold days_off.")
		return
	}
	if _, err := a.db.ExecContext(r.Context(), `UPDATE people SET days_off = ? WHERE id = ?`, *in.DaysOff, person); err != nil {
		web.ServerError(w, err)
		return
	}
	web.JSON(w, http.StatusOK, in)
}

// clean trims the input and returns a message if something is wrong.
func (in *input) clean() string {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len([]rune(in.Name)) > 40 {
		return "Enter a name of up to 40 characters."
	}
	if !colourRE.MatchString(in.Colour) {
		return "Pick a colour."
	}
	for _, s := range []*string{&in.StepSensor, &in.DistanceSensor, &in.SleepSensor} {
		*s = strings.TrimSpace(*s)
		if *s != "" && !sensorRE.MatchString(*s) {
			return "A sensor looks like sensor.example_steps. Leave the field empty if there is none."
		}
	}
	if in.StepGoal != nil && (*in.StepGoal < 1 || *in.StepGoal > 100_000_000) {
		return "Enter a step goal between 1 and 100,000,000, or leave it empty."
	}
	return ""
}

type meResponse struct {
	User     *ingress.User `json:"user"`      // null if Home Assistant sent no user
	PersonID *int64        `json:"person_id"` // null until the login is linked
	TimeZone string        `json:"time_zone"` // the one Home Assistant uses
}

func (a *api) me(w http.ResponseWriter, r *http.Request) {
	u, ok := ingress.UserFrom(r.Context())
	if !ok {
		web.JSON(w, http.StatusOK, meResponse{TimeZone: day.Location().String()})
		return
	}
	res := meResponse{User: &u, TimeZone: day.Location().String()}
	var id int64
	switch err := a.db.QueryRowContext(r.Context(), `SELECT id FROM people WHERE ha_user_id = ?`, u.ID).Scan(&id); {
	case err == nil:
		res.PersonID = &id
	case !errors.Is(err, sql.ErrNoRows):
		web.ServerError(w, err)
		return
	}
	web.JSON(w, http.StatusOK, res)
}

// link connects the logged-in account to a person, replacing an earlier link.
func (a *api) link(w http.ResponseWriter, r *http.Request) {
	u, ok := ingress.UserFrom(r.Context())
	if !ok {
		web.Error(w, http.StatusConflict, "Home Assistant did not say who is logged in.")
		return
	}
	var in struct {
		PersonID int64 `json:"person_id"`
	}
	if !web.Decode(w, r, &in) {
		return
	}
	tx, err := a.db.BeginTx(r.Context(), nil)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`UPDATE people SET ha_user_id = NULL WHERE ha_user_id = ?`, u.ID); err != nil {
		web.ServerError(w, err)
		return
	}
	res, err := tx.Exec(`UPDATE people SET ha_user_id = ? WHERE id = ? AND ha_user_id IS NULL`, u.ID, in.PersonID)
	if err != nil {
		web.ServerError(w, err)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		web.Error(w, http.StatusConflict, "This person does not exist or belongs to another Home Assistant login.")
		return
	}
	if err := tx.Commit(); err != nil {
		web.ServerError(w, err)
		return
	}
	web.JSON(w, http.StatusOK, meResponse{User: &u, PersonID: &in.PersonID, TimeZone: day.Location().String()})
}

type sensor struct {
	EntityID string `json:"entity_id"`
	Name     string `json:"name"`
	State    string `json:"state"`
	Unit     string `json:"unit"`
	// Whether the unit can be read as a distance, a duration, a weight or a body fat.
	Distance bool `json:"distance"`
	Sleep    bool `json:"sleep"`
	Weight   bool `json:"weight"`
	Fat      bool `json:"fat"`
}

func (a *api) listSensors(w http.ResponseWriter, r *http.Request) {
	states, err := a.sensors.Sensors(r.Context())
	if err != nil {
		log.Printf("list sensors: %v", err)
		web.Error(w, web.StatusElsewhere, "Home Assistant's sensor list is not available right now. You can type the sensor names.")
		return
	}
	list := make([]sensor, 0, len(states))
	for _, s := range states {
		name, _ := s.Attributes.FriendlyName.(string)
		unit, _ := s.Attributes.Unit.(string)
		list = append(list, sensor{
			EntityID: s.EntityID, Name: name, State: s.State, Unit: unit,
			Distance: metrics.Reads(metrics.Distance, unit), Sleep: metrics.Reads(metrics.Sleep, unit),
			Weight: metrics.Reads(metrics.Weight, unit), Fat: metrics.Reads(metrics.Fat, unit),
		})
	}
	web.JSON(w, http.StatusOK, list)
}
