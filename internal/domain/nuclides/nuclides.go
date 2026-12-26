// Package nuclides is what the atlas knows of the sorts of nuclei: how long
// each lasts and what it becomes, as evaluated from measurements, with the
// marks its source gives for limits and estimates kept as they are.
package nuclides

import (
	"math"
	"slices"

	"remarkablepro-common/domain/figures"
)

// Nuclide is one sort of nucleus: so many protons and neutrons.
type Nuclide struct {
	Z, N   int
	Life   Life
	Decays []Decay
	Spin   string // with its parity; empty when not known
	Mass   Measure
	Share  Measure // of the element in nature, in hundredths
	More   [Figures]Measure
	Found  int // the year it was; 0 where the source gives none
}

// A is the mass number.
func (n Nuclide) A() int { return n.Z + n.N }

// Measure is a figure with how far off it may be in its last digits: Up and Down
// are the same for most. Known is false for one the source lacks and Guessed marks
// one estimated from trends.
type Measure struct {
	Of             figures.Decimal
	Up, Down       figures.Decimal
	Known, Guessed bool
}

// Mark is what the source says of a half-life besides its figure (FR-044).
type Mark int

// The marks.
const (
	Exact Mark = iota
	MoreThan
	LessThan
	AtLeast
	About
	Marks
)

// Kind tells apart what is known of how long a nuclide lasts (FR-045).
type Kind int

// The kinds: one that is Timed has a half-life; for one known by the width of
// its state in energy, the half-life is worked out from that.
const (
	Unknown Kind = iota
	Stable
	Timed
	ByWidth
	Kinds
)

// Unit is what a half-life or a width is given in.
type Unit int

// The units: of time, longest first, then of energy.
const (
	Years Unit = iota
	Days
	Hours
	Minutes
	Seconds
	Milliseconds
	Microseconds
	Nanoseconds
	Picoseconds
	Attoseconds
	MeV
	KeV
	EV
	Units
)

// Lengths of time in seconds. A year is the tropical one, as the source counts.
const (
	Minute = 60.0
	Hour   = 60 * Minute
	Day    = 24 * Hour
	Year   = 365.2422 * Day

	million = 1e6
)

var lengths = [Units]float64{
	Years: Year, Days: Day, Hours: Hour, Minutes: Minute, Seconds: 1, Milliseconds: 1e-3, Microseconds: 1e-6,
	Nanoseconds: 1e-9, Picoseconds: 1e-12, Attoseconds: 1e-18,
}

// Length is how many seconds a unit of time has.
func (u Unit) Length() float64 { return lengths[u] }

// Life is how long half of a great many nuclei take to decay. Lasts is that in
// seconds, 0 where it is not known or the nuclide is stable.
type Life struct {
	Kind  Kind
	Mark  Mark
	Of    Measure
	Unit  Unit
	Lasts float64
}

// Curved reports whether the share left can be drawn: the half-life is known
// and no mere limit (FR-047).
func (l Life) Curved() bool {
	return (l.Kind == Timed || l.Kind == ByWidth) && (l.Mark == Exact || l.Mark == About)
}

// Bands are the colours of the chart: stable, seven spans of half-life from the
// longest and one for a half-life that is not known.
const (
	StableBand  = 0
	UnknownBand = 8
	BandCount   = 9
)

// least is the shortest half-life of each band from the second on.
var least = [...]float64{million * Year, Year, Day, Hour, Minute, 1}

// Band is which colour a half-life has. One known only to be longer than some time
// under a second may be of any length, so it has that of one not known (FR-045).
func (l Life) Band() int {
	switch l.Kind {
	case Stable:
		return StableBand
	case Unknown:
		return UnknownBand
	}
	for i, s := range least {
		if l.Lasts >= s {
			return i + 1
		}
	}
	if l.Mark == MoreThan || l.Mark == AtLeast {
		return UnknownBand
	}
	return UnknownBand - 1
}

// Left is the part of a great many nuclei left after so many half-lives
// (FR-046).
func Left(halfLives float64) float64 { return math.Pow(0.5, halfLives) }

type key struct{ z, n int }

// Chart is every nuclide in order of protons and then of neutrons.
type Chart struct {
	All   []Nuclide
	at    map[key]int
	Count [BandCount]int
	// MostZ and MostN are the most protons and neutrons of any.
	MostZ, MostN int
}

// NewChart is a chart of all, which is put in order.
func NewChart(all []Nuclide) *Chart {
	all = slices.Clone(all)
	slices.SortFunc(all, func(a, b Nuclide) int {
		if a.Z != b.Z {
			return a.Z - b.Z
		}
		return a.N - b.N
	})
	c := &Chart{All: all, at: make(map[key]int, len(all))}
	for i, n := range all {
		c.at[key{n.Z, n.N}] = i
		c.Count[n.Life.Band()]++
		c.MostZ, c.MostN = max(c.MostZ, n.Z), max(c.MostN, n.N)
	}
	return c
}

// At is the place in All of the nuclide with z protons and n neutrons.
func (c *Chart) At(z, n int) (int, bool) {
	i, ok := c.at[key{z, n}]
	return i, ok
}

// Of are the nuclides of the element with z protons, the lightest first.
func (c *Chart) Of(z int) []Nuclide {
	from, to := c.span(z)
	return c.All[from:to]
}

func (c *Chart) span(z int) (from, to int) {
	from = slices.IndexFunc(c.All, func(n Nuclide) bool { return n.Z >= z })
	if from < 0 {
		return len(c.All), len(c.All)
	}
	for to = from; to < len(c.All) && c.All[to].Z == z; to++ {
	}
	return from, to
}

// Nearest is the place in All of the nuclide nearest to z protons and n
// neutrons (FR-042).
func (c *Chart) Nearest(z, n int) int {
	best, far := 0, math.MaxInt
	for i, one := range c.All {
		if d := (one.Z-z)*(one.Z-z) + (one.N-n)*(one.N-n); d < far {
			best, far = i, d
		}
	}
	return best
}

// Longest is the place in All of an element's nuclide to show for it: of the
// stable ones that with the largest share in nature, else the one that lasts
// longest (FR-049).
func (c *Chart) Longest(z int) int {
	from, to := c.span(z)
	best := from
	for i := from; i < to; i++ {
		if c.All[i].outlasts(c.All[best]) {
			best = i
		}
	}
	return best
}

func (n Nuclide) outlasts(other Nuclide) bool {
	one, two := n.Life.Kind == Stable, other.Life.Kind == Stable
	switch {
	case one != two:
		return one
	case one:
		return n.Share.Of.Float() > other.Share.Of.Float()
	}
	return n.Life.Lasts > other.Life.Lasts
}
