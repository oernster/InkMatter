package elements

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/domain/figures"
)

// Property is something the table can be coloured by.
type Property int

// The properties, in the order they are offered (FR-023).
const (
	Families Property = iota
	Blocks
	Weight
	Negativity
	Ionisation
	Affinity
	Radius
	State
	Melting
	Boiling
	Density
	Conductivity
	Year
	Properties // how many there are
)

// Sorted reports whether a property sorts the elements into named sets rather
// than giving each a figure.
func (p Property) Sorted() bool { return p == Families || p == Blocks || p == State }

// BlockNames and Phases are the sets of those properties in the order of their
// keys.
var (
	BlockNames = strings.Split(blocks, "")
	Phases     = []string{"solid", "liquid", "gas"}
)

// Set is the place in its key of the set an element is in for a property that
// sorts; -1 where the source gives none.
func (e Element) Set(p Property) int {
	switch p {
	case Families:
		return int(FamilyOf(e.Z))
	case Blocks:
		return slices.Index(BlockNames, Block(e.Z))
	}
	return slices.Index(Phases, e.Figures[p].Text)
}

// Bands is how many colours a property's figures are spread over.
const Bands = 7

// Band is one colour's share of the elements: the lowest and highest of them.
type Band struct{ Low, High Value }

// Shades is how a property colours the table: the band of each element by its
// place in the table, -1 where the source gives no figure; then the bands.
type Shades struct {
	Of    []int
	Bands [Bands]Band
	None  int // how many have no figure
	// Fewest and Most are how many elements the bands hold.
	Fewest, Most int
}

// Shade spreads the elements over seven bands of equal number by a property's
// figures (FR-022). Equal figures share a band, so one may hold a few more. A
// range counts by its lower end.
func (t *Table) Shade(p Property) Shades {
	out := Shades{Of: make([]int, len(t.All))}
	var known []Element
	for i, e := range t.All {
		out.Of[i] = -1
		if e.Figures[p].Known() {
			known = append(known, e)
		}
	}
	out.None = len(t.All) - len(known)
	slices.SortStableFunc(known, func(a, b Element) int { return cmp.Compare(a.Figures[p].Low, b.Figures[p].Low) })
	var held [Bands]int
	for i, e := range known {
		v, band := e.Figures[p], i*Bands/len(known)
		if i > 0 && known[i-1].Figures[p].Low == v.Low {
			band = out.Of[known[i-1].Z-1]
		}
		if held[band] == 0 {
			out.Bands[band].Low = v
		}
		held[band]++
		out.Bands[band].High = v
		out.Of[e.Z-1] = band
	}
	out.Fewest, out.Most = slices.Min(held[:]), slices.Max(held[:])
	return out
}

// What a cell of the table has room for.
const (
	room      = 4     // characters of the source's own
	least     = 0.1   // below which a figure is said to be under it
	hundred   = 100.0 // from here on a figure is given whole
	tens      = 10.0  // from here on, to a tenth
	thousands = 1e4   // from here on, in thousands
	thousand  = 1e3
	bits      = 64
)

// before is what a cell says of a year before the common era.
const before = "BCE"

// Brief is a figure short enough for a cell: the source's own digits when they
// fit, else rounded.
func (v Value) Brief(p Property) string {
	n := v.Low
	size := math.Abs(n)
	switch {
	case !v.Known():
		return "?"
	case p == Year && n < 0:
		return before
	case p == Year:
		return strconv.Itoa(int(n))
	case n > 0 && n < least:
		return "<" + strconv.FormatFloat(least, 'f', -1, bits)
	case size >= thousands:
		return written(n/thousand, 0) + "k"
	}
	if digits := v.digits(); len([]rune(digits)) <= room {
		return digits
	}
	places := 2
	switch {
	case size >= hundred:
		places = 0
	case size >= tens:
		places = 1
	}
	if n < 0 { // the sign takes the place of a digit
		places = max(0, places-1)
	}
	return written(n, places)
}

func written(n float64, places int) string {
	return strings.Replace(strconv.FormatFloat(n, 'f', places, bits), "-", figures.Minus, 1)
}

// digits is the figure alone: the text up to a range's second end or an
// uncertainty, with no separators.
func (v Value) digits() string {
	s, _, _ := strings.Cut(v.Text, " ")
	return strings.ReplaceAll(s, ",", "")
}
