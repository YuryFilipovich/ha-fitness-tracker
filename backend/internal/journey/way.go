package journey

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"math"
	"strconv"
)

// point is a place on the earth, in degrees.
type point struct{ Lat, Lon float64 }

func (p point) valid() bool {
	// Mercator maps end near 85 degrees. Comparisons with NaN are false.
	return p.Lat >= -85 && p.Lat <= 85 && p.Lon >= -180 && p.Lon <= 180
}

// metresBetween is the shortest distance over the WGS84 ellipsoid, by Vincenty's
// formula. It is right to less than a millimetre.
func metresBetween(p, q point) float64 {
	if p == q {
		return 0
	}
	const a, f = 6378137.0, 1 / 298.257223563
	const b = a * (1 - f)
	rad := math.Pi / 180
	l := (q.Lon - p.Lon) * rad
	sinU1, cosU1 := math.Sincos(math.Atan((1 - f) * math.Tan(p.Lat*rad)))
	sinU2, cosU2 := math.Sincos(math.Atan((1 - f) * math.Tan(q.Lat*rad)))
	lambda := l
	for range 100 {
		sinL, cosL := math.Sincos(lambda)
		sinS := math.Hypot(cosU2*sinL, cosU1*sinU2-sinU1*cosU2*cosL)
		if sinS == 0 {
			return 0
		}
		cosS := sinU1*sinU2 + cosU1*cosU2*cosL
		s := math.Atan2(sinS, cosS)
		sinA := cosU1 * cosU2 * sinL / sinS
		cos2A := 1 - sinA*sinA
		cosM := 0.0 // on the equator
		if cos2A > 0 {
			cosM = cosS - 2*sinU1*sinU2/cos2A
		}
		c := f / 16 * cos2A * (4 + f*(4-3*cos2A))
		last := lambda
		lambda = l + (1-c)*f*sinA*(s+c*sinS*(cosM+c*cosS*(2*cosM*cosM-1)))
		if math.Abs(lambda-last) < 1e-12 {
			u := cos2A * (a*a - b*b) / (b * b)
			A := 1 + u/16384*(4096+u*(-768+u*(320-175*u)))
			B := u / 1024 * (256 + u*(-128+u*(74-47*u)))
			d := B * sinS * (cosM + B/4*(cosS*(2*cosM*cosM-1)-B/6*cosM*(4*sinS*sinS-3)*(4*cosM*cosM-3)))
			return b * A * (s - d)
		}
	}
	// Almost opposite sides of the earth, where the formula does not settle. A
	// sphere is good enough for a step that nobody walks.
	sinU, sinV := math.Sin((q.Lat-p.Lat)*rad/2), math.Sin(l/2)
	h := sinU*sinU + math.Cos(p.Lat*rad)*math.Cos(q.Lat*rad)*sinV*sinV
	return 2 * 6371009 * math.Asin(math.Min(1, math.Sqrt(h)))
}

// way is a route on the map with the distance walked up to each point.
type way struct {
	Points []point
	At     []float64
	// Ships are the points that are reached by ship from the point before. They
	// add no distance.
	Ships []int
}

func (w way) length() float64 { return w.At[len(w.At)-1] }

// refusal is an error that the person can do something about, in words for them.
type refusal string

func (r refusal) Error() string { return string(r) }

const (
	errTooShort = refusal("The way is shorter than 500 m.")
	errTooLong  = refusal("The way is longer than 100,000 km.")
	errNoWay    = refusal("There is no way in this file. It needs a track or a route.")
)

// newWay measures a way. Between two legs is water, or a gap in the file, which
// nobody walks.
func newWay(legs [][]point) (way, error) {
	var w way
	at := 0.0
	for _, leg := range legs {
		for i, p := range leg {
			if i == 0 && len(w.Points) > 0 {
				w.Ships = append(w.Ships, len(w.Points))
			}
			if i > 0 {
				if p == leg[i-1] {
					continue
				}
				at += metresBetween(leg[i-1], p)
			}
			w.Points, w.At = append(w.Points, p), append(w.At, at)
		}
	}
	switch {
	case at < 500:
		return way{}, errTooShort
	case at > 1e8:
		return way{}, errTooLong
	}
	// Past 180 degrees the numbers go on, so that the line does not jump to the
	// other side of the map.
	turn := 0.0
	for i := 1; i < len(w.Points); i++ {
		lon := w.Points[i].Lon + turn
		for ; lon-w.Points[i-1].Lon > 180; lon -= 360 {
			turn -= 360
		}
		for ; lon-w.Points[i-1].Lon < -180; lon += 360 {
			turn += 360
		}
		w.Points[i].Lon = lon
	}
	return w, nil
}

// simplified leaves out points of which the line is at most the given metres away.
// The others keep their distance along the full way.
func (w way) simplified(metres float64) way {
	const most = 4000 // points looked at together, so that no file takes long
	keep := make([]bool, len(w.Points))
	keep[0], keep[len(keep)-1] = true, true
	for _, i := range w.Ships {
		keep[i-1], keep[i] = true, true
	}
	last := 0
	for i := range keep {
		if i-last >= most {
			keep[i] = true
		}
		if keep[i] {
			w.between(last, i, metres, keep)
			last = i
		}
	}
	var out way
	ships := w.Ships
	for i, k := range keep {
		if !k {
			continue
		}
		if len(ships) > 0 && ships[0] == i {
			out.Ships = append(out.Ships, len(out.Points))
			ships = ships[1:]
		}
		out.Points, out.At = append(out.Points, w.Points[i]), append(out.At, w.At[i])
	}
	return out
}

// between marks the points to keep from a to b, by Douglas and Peucker.
func (w way) between(a, b int, metres float64, keep []bool) {
	for b-a > 1 {
		far, at := metres, 0
		for i := a + 1; i < b; i++ {
			if _, d := nearestOn(w.Points[a], w.Points[b], w.Points[i]); d > far {
				far, at = d, i
			}
		}
		if at == 0 {
			return
		}
		keep[at] = true
		w.between(a, at, metres, keep)
		a = at
	}
}

// nearestOn returns how far along the line from a to b, from 0 to 1, it is closest
// to p, and how many metres p is away. The earth is taken as flat around p.
func nearestOn(a, b, p point) (float64, float64) {
	const unit = 111_200
	k := math.Cos(p.Lat * math.Pi / 180)
	turn := func(lon float64) float64 { return math.Remainder(lon-p.Lon, 360) * k }
	ax, ay := turn(a.Lon), a.Lat-p.Lat
	bx, by := turn(b.Lon)-ax, b.Lat-p.Lat-ay
	t := 0.0
	if n := bx*bx + by*by; n > 0 {
		t = math.Min(1, math.Max(0, -(ax*bx+ay*by)/n))
	}
	return t, math.Hypot(ax+t*bx, ay+t*by) * unit
}

// nearest returns the distance along the way at which it is closest to a place, and
// how many metres away that is.
func (w way) nearest(p point) (at, away float64) {
	away = math.Inf(1)
	ships := w.Ships
	for i := 1; i < len(w.Points); i++ {
		if len(ships) > 0 && ships[0] == i {
			ships = ships[1:]
			continue
		}
		if t, d := nearestOn(w.Points[i-1], w.Points[i], p); d < away {
			at, away = w.At[i-1]+t*(w.At[i]-w.At[i-1]), d
		}
	}
	return at, away
}

// place is where someone is after a distance.
func (w way) place(at float64) point {
	i := 1
	for i < len(w.At)-1 && w.At[i] < at {
		i++
	}
	a, b := w.Points[i-1], w.Points[i]
	t := 1.0
	if w.At[i] > w.At[i-1] {
		t = math.Min(1, math.Max(0, (at-w.At[i-1])/(w.At[i]-w.At[i-1])))
	}
	return point{a.Lat + t*(b.Lat-a.Lat), math.Remainder(a.Lon+t*(b.Lon-a.Lon), 360)}
}

// packedWay is how the page reads a way: x, y in 1/100000 degree and metres, each as
// the difference to the point before.
type packedWay struct {
	Points []int64    `json:"points"`
	Ships  []int      `json:"ships"`
	Box    [4]float64 `json:"box"`
}

func (w way) pack() ([]byte, error) {
	p := packedWay{Points: make([]int64, 0, 3*len(w.Points)), Ships: append([]int{}, w.Ships...)}
	left, right, bottom, top := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	var x, y, m int64
	for i, q := range w.Points {
		nx, ny, nm := int64(math.Round(q.Lon*1e5)), int64(math.Round(q.Lat*1e5)), int64(math.Round(w.At[i]))
		p.Points = append(p.Points, nx-x, ny-y, nm-m)
		x, y, m = nx, ny, nm
		left, right = math.Min(left, q.Lon), math.Max(right, q.Lon)
		bottom, top = math.Min(bottom, q.Lat), math.Max(top, q.Lat)
	}
	p.Box = [4]float64{left, bottom, right, top}
	body, err := json.Marshal(p)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	z := gzip.NewWriter(&out)
	_, err = z.Write(body)
	err = errors.Join(err, z.Close()) // before the bytes are taken: it writes the rest
	return out.Bytes(), err
}

func unpackWay(packed []byte) (way, error) {
	z, err := gzip.NewReader(bytes.NewReader(packed))
	if err != nil {
		return way{}, err
	}
	var p packedWay
	if err := json.NewDecoder(z).Decode(&p); err != nil {
		return way{}, err
	}
	w := way{Ships: p.Ships}
	var x, y, m int64
	for i := 0; i+2 < len(p.Points); i += 3 {
		x, y, m = x+p.Points[i], y+p.Points[i+1], m+p.Points[i+2]
		w.Points = append(w.Points, point{float64(y) / 1e5, float64(x) / 1e5})
		w.At = append(w.At, float64(m))
	}
	return w, nil
}

// drawing is the way as a small picture, x and y from 0 to 1.
func (w way) drawing() [][]float64 {
	flat := make([]point, len(w.Points))
	left, right, bottom, top := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	for i, p := range w.Points {
		y := math.Log(math.Tan(math.Pi/4+p.Lat*math.Pi/360)) * 180 / math.Pi
		flat[i] = point{y, p.Lon}
		left, right = math.Min(left, p.Lon), math.Max(right, p.Lon)
		bottom, top = math.Min(bottom, y), math.Max(top, y)
	}
	size := math.Max(right-left, top-bottom)
	var out [][]float64
	round := func(v float64) float64 { return math.Round(v*1000) / 1000 }
	for i, p := range flat {
		x := round((p.Lon - left + (size-(right-left))/2) / size)
		y := round(1 - (p.Lat-bottom+(size-(top-bottom))/2)/size)
		if n := len(out); n > 0 && i < len(flat)-1 && math.Hypot(x-out[n-1][0], y-out[n-1][1]) < 0.02 {
			continue
		}
		out = append(out, []float64{x, y})
	}
	return out
}

// readGPX reads the tracks of a GPX file, or its routes if it has no track. The parts
// of a track belong together unless there is more than a kilometre between them.
func readGPX(in io.Reader) ([][]point, error) {
	var tracks, routes [][]point
	d := xml.NewDecoder(in)
	d.CharsetReader = func(_ string, in io.Reader) (io.Reader, error) {
		return asciiOnly{in}, nil // names are not read, and numbers are the same in every encoding
	}
	for {
		token, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			var broken *xml.SyntaxError
			if errors.As(err, &broken) {
				return nil, refusal("This is not a complete GPX file.")
			}
			return nil, err
		}
		tag, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		switch tag.Name.Local {
		case "trkseg":
			tracks = append(tracks, nil)
		case "rte":
			routes = append(routes, nil)
		case "trkpt", "rtept":
			var p point
			found := 0
			for _, a := range tag.Attr {
				v, err := strconv.ParseFloat(a.Value, 64)
				switch {
				case err != nil:
				case a.Name.Local == "lat":
					p.Lat = v
					found++
				case a.Name.Local == "lon":
					p.Lon = v
					found++
				}
			}
			if found != 2 || !p.valid() {
				return nil, refusal("A point in this file has no valid place.")
			}
			to := &tracks
			if tag.Name.Local == "rtept" {
				to = &routes
			}
			if len(*to) == 0 {
				return nil, errNoWay
			}
			(*to)[len(*to)-1] = append((*to)[len(*to)-1], p)
		}
	}
	var legs [][]point
	list := tracks
	if joined(tracks) == nil {
		list = routes
	}
	if legs = joined(list); legs == nil {
		return nil, errNoWay
	}
	return legs, nil
}

type asciiOnly struct{ in io.Reader }

func (a asciiOnly) Read(p []byte) (int, error) {
	n, err := a.in.Read(p)
	for i, c := range p[:n] {
		if c >= 0x80 {
			p[i] = '?'
		}
	}
	return n, err
}

func joined(parts [][]point) [][]point {
	var legs [][]point
	for _, part := range parts {
		if len(part) == 0 {
			continue
		}
		if n := len(legs); n > 0 && metresBetween(legs[n-1][len(legs[n-1])-1], part[0]) <= 1000 {
			legs[n-1] = append(legs[n-1], part...)
			continue
		}
		legs = append(legs, part)
	}
	return legs
}
