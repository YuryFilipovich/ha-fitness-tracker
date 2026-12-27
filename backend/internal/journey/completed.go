package journey

import (
	"cmp"
	"context"
	"database/sql"
	"slices"
)

// Completed is a journey whose end someone has reached.
type Completed struct {
	Date string `json:"date"`
	Name string `json:"name"` // of the route
}

// CompletedBy lists the journeys that a person finished from one date to another, the
// oldest first. It sees what the person's Journey tab shows: nothing if journeys are
// turned off. mine says whether the login may decide for the person.
func CompletedBy(ctx context.Context, db *sql.DB, person int64, mine bool, today, from, to string) ([]Completed, error) {
	list := []Completed{}
	h := handler{db: db}
	var on, joined bool
	if err := db.QueryRowContext(ctx, `SELECT ifnull((SELECT wanted FROM journey_settings WHERE person_id = ?1), 0),
		EXISTS (SELECT 1 FROM household_members WHERE person_id = ?1)`, person).Scan(&on, &joined); err != nil || !on {
		return list, err
	}
	routes, _, err := h.known(ctx, person, mine)
	if err != nil {
		return nil, err
	}
	journeys, err := h.journeys(ctx, person, joined, true, routes)
	if err != nil {
		return nil, err
	}
	journeys = slices.DeleteFunc(journeys, func(j journey) bool { return j.Status != "walking" || j.From > to })
	spans, err := h.spans(ctx, journeys)
	if err != nil {
		return nil, err
	}
	since := map[bool]map[int64]string{false: {}, true: {}} // by bike or not
	for _, j := range journeys {
		if j.Kind == "race" {
			spans[j.ID] = slices.DeleteFunc(spans[j.ID], func(s span) bool { return s.Person != person })
		}
		for _, s := range spans[j.ID] {
			if old, ok := since[j.Ride][s.Person]; !ok || s.From < old {
				since[j.Ride][s.Person] = s.From
			}
		}
	}
	days := map[bool]map[int64]map[string]float64{false: {}, true: {}}
	for id, first := range since[true] {
		if days[true][id], err = ridden(ctx, db, id, first, today); err != nil {
			return nil, err
		}
	}
	for id, first := range since[false] {
		step, err := stepsOf(ctx, db, id, today)
		if err != nil {
			return nil, err
		}
		if days[false][id], err = walked(ctx, db, id, step, first, today); err != nil {
			return nil, err
		}
	}
	for _, j := range journeys {
		if date := follow(routes[j.Route], today, spans[j.ID], days[j.Ride]).Finished; date >= from && date <= to {
			list = append(list, Completed{date, routes[j.Route].Name})
		}
	}
	slices.SortStableFunc(list, func(a, b Completed) int { return cmp.Compare(a.Date, b.Date) })
	return list, nil
}
