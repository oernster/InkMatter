package extremes

import (
	"math"

	"remarkablepro-common/domain/figures"
)

// Point is a temperature in kelvin and a pressure in gigapascals.
type Point struct{ T, P float64 }

// units are what one of each unit of pressure is in gigapascals: an atmosphere and a kilogram-force are
// exact by their definitions.
var units = map[string]float64{
	"Pa": 1e-9, "kPa": 1e-6, "MPa": 1e-3, "GPa": 1, "atm": 101325e-9, "kgf/cm²": 98066.5e-9, "kbar": 0.1,
}

// Units is what a unit of pressure is in gigapascals; 0 for one not known.
func Units(name string) float64 { return units[name] }

// Celsius is the unit of a temperature not in kelvin.
const Celsius = "°C"

// freezing is 0 °C in kelvin.
var freezing = figures.Decimal{Digits: 27315, Places: 2}

// Given is a figure as its source gives it: Off is how far off it may be and Unit is empty for one not
// given.
type Given struct {
	Of, Off figures.Decimal
	Unit    string
}

// Kelvin is a temperature in kelvin.
func (g Given) Kelvin() figures.Decimal {
	if g.Unit == Celsius {
		return g.Of.Plus(freezing)
	}
	return g.Of
}

// Pressure is a pressure in gigapascals.
func (g Given) Pressure() float64 { return g.Of.Float() * units[g.Unit] }

// String is the figure in its source's digits.
func (g Given) String() string {
	if g.Off.Digits != 0 {
		return g.Of.String() + " ± " + g.Off.String() + " " + g.Unit
	}
	return g.Of.String() + " " + g.Unit
}

// Claim is where one source has phases meet; it may give the pressure alone.
type Claim struct {
	T, P Given
	By   string
}

// Point is the place of a claim that gives both.
func (c Claim) Point() Point { return Point{c.T.Kelvin().Float(), c.P.Pressure()} }

// Meet is where three phases stand together, as each source has it.
type Meet struct {
	Phases []string
	Found  []Claim
}

// Differ reports whether two of its sources are further apart than both say they may be off (FR-182).
func (m Meet) Differ() bool {
	for i, a := range m.Found {
		for _, b := range m.Found[:i] {
			if apart(a.P.Pressure(), b.P.Pressure(), (a.P.Off.Float())*units[a.P.Unit]+b.P.Off.Float()*units[b.P.Unit]) {
				return true
			}
			if a.T.Unit != "" && b.T.Unit != "" && apart(a.T.Kelvin().Float(), b.T.Kelvin().Float(), a.T.Off.Float()+b.T.Off.Float()) {
				return true
			}
		}
	}
	return false
}

func apart(a, b, off float64) bool { return math.Abs(a-b) > off }

// Term is N times a power of a temperature.
type Term struct{ N, To float64 }

// Law is a published equation of an edge: the pressure in Unit is Base plus the sum of the terms, each N
// times T over Over to a power, T counted from Zero. Less has 1 less each power in its place; Log has the
// logarithm of the pressure over Base be the sum.
type Law struct {
	Unit             string
	Base, Over, Zero float64
	Terms            []Term
	Less, Log        bool
}

func (l *Law) at(t float64) float64 {
	sum := 0.0
	for _, e := range l.Terms {
		power := math.Pow((t-l.Zero)/l.Over, e.To)
		if l.Less {
			power = 1 - power
		}
		sum += e.N * power
	}
	if l.Log {
		return units[l.Unit] * l.Base * math.Exp(sum)
	}
	return units[l.Unit] * (l.Base + sum)
}

// Edge is a border between two phases: an equation from one temperature to another, else a line through
// points. By is its source; one with none is a sketch. One Hidden is not drawn.
type Edge struct {
	Key, By  string
	Law      *Law
	From, To float64
	Points   []Point
	Hidden   bool
}

// Sketch reports whether nobody has published the edge (FR-181).
func (e *Edge) Sketch() bool { return e.By == "" }

// fine is how many parts the line of an equation has.
const fine = 40

// Line is the edge from its coldest point or its first.
func (e *Edge) Line() (out []Point) {
	if e.Law == nil {
		return append(out, e.Points...)
	}
	for i := range fine + 1 {
		t := e.From + (e.To-e.From)*float64(i)/fine
		out = append(out, Point{t, e.Law.at(t)})
	}
	return out
}

// At is the pressure of the edge at a temperature; false where it does not reach.
func (e *Edge) At(t float64) (p float64, ok bool) {
	if e.Law != nil {
		return e.Law.at(t), t >= e.From && t <= e.To
	}
	for i := 1; i < len(e.Points); i++ {
		a, b := e.Points[i-1], e.Points[i]
		if part := (t - a.T) / (b.T - a.T); part >= 0 && part <= 1 {
			return a.P + part*(b.P-a.P), true
		}
	}
	return 0, false
}
