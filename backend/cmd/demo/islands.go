package main

import (
	"database/sql"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/day"
)

// fillIslands invents three people who spend the year very differently, to compare
// their islands: Wanda walks, Remy runs and Stella exercises.
func fillIslands(db *sql.DB, now time.Time) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`
		INSERT INTO people (id, name, colour, step_sensor, island_seed) VALUES
			(1, 'Wanda', '#e5483d', 'sensor.example_steps', 90210), (2, 'Remy', '#2f7fd1', '', 4711), (3, 'Stella', '#8a4fd0', '', 31337);
		INSERT INTO step_goals VALUES (1, 2027, 4000000), (2, 2027, 3000000), (3, 2027, 3000000);
		INSERT INTO household_members VALUES (1, ''), (2, ''), (3, '');
		INSERT INTO island_treasures SELECT 1, week, date, find FROM (
			SELECT '2027-01-04' week, '2027-01-09' date, 'deer' find UNION SELECT '2027-01-18', '2027-01-23', 'serpent' UNION SELECT '2027-02-01', '2027-02-06', 'whale'
			UNION SELECT '2027-02-15', '2027-02-21', 'deer' UNION SELECT '2027-03-01', '2027-03-07', 'deer') WHERE date <= '` + day.Of(now) + `';
		INSERT INTO journey_settings VALUES (1, 1, NULL);
		INSERT INTO journeys (id, route, kind, first_day, created_by, client_key) VALUES (1, 'warsaw-krakow', 'solo', '2027-01-01', 1, 'a'), (2, 'krakow-zakopane', 'solo', '2027-03-01', 1, 'b');
		INSERT INTO journey_people VALUES (1, 1, 'walking'), (2, 1, 'walking');
		INSERT INTO journey_walks VALUES (1, 1, '2027-01-01', NULL), (2, 1, '2027-03-01', NULL)`); err != nil {
		return err
	}
	rnd := rand.New(rand.NewPCG(2027, 3))
	steps := func(person int, date string, n float64) error {
		_, err := tx.Exec(`INSERT INTO daily_metrics (person_id, date, steps_auto) VALUES (?, ?, ?)`, person, date, int(max(n, 900)))
		return err
	}
	sets := func(person, exercise int, date string, amount int) error {
		for set := 1; set <= 3; set++ {
			if _, err := tx.Exec(`INSERT INTO exercise_entries (person_id, exercise_id, date, set_number, amount, created_at)
				VALUES (?, ?, ?, ?, ?, '')`, person, exercise, date, set, amount); err != nil {
				return err
			}
		}
		return nil
	}
	first := time.Date(2026, 12, 10, 12, 0, 0, 0, day.Location())
	for i, t := 0, first; !t.After(now); i, t = i+1, t.AddDate(0, 0, 1) {
		date, weekend := day.Of(t), t.Weekday() == time.Saturday || t.Weekday() == time.Sunday
		mood := 0.75 + 0.5*rnd.Float64()

		walk := 11_500 * mood
		if weekend {
			walk *= 1.5
		}
		if i%67 > 61 { // a quiet week now and then
			walk = 2500 * mood
		}
		if err := steps(1, date, walk); err != nil {
			return err
		}
		if t.Weekday() == time.Wednesday {
			if err := sets(1, 7, date, 12); err != nil {
				return err
			}
		}

		if err := steps(2, date, 6500*mood); err != nil {
			return err
		}
		km := map[time.Weekday]float64{time.Tuesday: 7, time.Thursday: 9, time.Friday: 5, time.Sunday: 14}[t.Weekday()]
		if km *= 0.7 + float64(i)/900 + 0.2*rnd.Float64(); km > 0 && i%80 < 72 {
			if _, err := tx.Exec(`INSERT INTO runs (person_id, date, distance_m, seconds, client_key, created_at) VALUES (2, ?, ?, ?, ?, '')`,
				date, int(km*1000), int(km*340), fmt.Sprint("i", i)); err != nil {
				return err
			}
		}
		if t.Weekday() == time.Monday {
			if err := sets(2, 3, date, 60); err != nil {
				return err
			}
		}

		if err := steps(3, date, 4800*mood); err != nil {
			return err
		}
		for exercise := 1; exercise <= 8; exercise++ {
			if (i+exercise)%2 == 0 || i%90 > 85 {
				continue
			}
			if err := sets(3, exercise, date, 12+i/20+rnd.IntN(6)); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}
