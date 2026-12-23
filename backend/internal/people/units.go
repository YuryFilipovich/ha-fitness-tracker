package people

import (
	"context"
	"database/sql"
	"math"
	"net/http"
	"strconv"

	"github.com/YuryFilipovich/ha-fitness-tracker/backend/internal/web"
)

const metresPerMile = 1609.344

// Units is how a person reads distances and weights. The records do not depend on it.
type Units struct {
	Distance string `json:"distance_unit"` // km or mi
	Weight   string `json:"weight_unit"`   // kg or lb
}

// UnitsOf returns the units a person chose.
func UnitsOf(ctx context.Context, db *sql.DB, person int64) (Units, error) {
	var u Units
	err := db.QueryRowContext(ctx, `SELECT distance_unit, weight_unit FROM people WHERE id = ?`, person).Scan(&u.Distance, &u.Weight)
	return u, err
}

// DistanceText writes metres with one decimal, such as "12.3 km" or "7.6 mi".
func (u Units) DistanceText(metres int64) string {
	unit, length := "km", 1000.0
	if u.Distance == "mi" {
		unit, length = "mi", metresPerMile
	}
	return strconv.FormatFloat(math.Round(float64(metres)/length*10)/10, 'f', 1, 64) + " " + unit
}

// setUnits only changes what is shown, so nobody else may do it for a person with a login.
func (a *api) setUnits(w http.ResponseWriter, r *http.Request) {
	person, ok := Decider(w, r, a.db)
	if !ok {
		return
	}
	var in Units
	if !web.Decode(w, r, &in) {
		return
	}
	if in.Distance != "km" && in.Distance != "mi" || in.Weight != "kg" && in.Weight != "lb" {
		web.Error(w, http.StatusBadRequest, "Choose km or mi, and kg or lb.")
		return
	}
	if _, err := a.db.ExecContext(r.Context(), `UPDATE people SET distance_unit = ?, weight_unit = ? WHERE id = ?`, in.Distance, in.Weight, person); err != nil {
		web.ServerError(w, err)
		return
	}
	web.JSON(w, http.StatusOK, in)
}
