// Package facts holds the figures a source gives of an element or a material: each
// of a kind, with its unit and what it holds for.
package facts

import (
	"math"
	"regexp"
	"strconv"
	"strings"

	"remarkablepro-common/domain/figures"
)

// Kind is what a figure is of. The packed files hold its number, so they are made
// again when these change.
type Kind int

const (
	Density Kind = iota
	Hardness
	Melting
	Conductivity
	Gap
	Refraction
	Resistivity
	Mobility
	HoleMobility
	Stiffness
	Absorbs
	AbsorbsFrom
	Curie
	Across
	Shells
	SecondIonisation
	ThirdIonisation
	AtomicRadius
	VanDerWaals
	Built
	Edge
	Angle
	Neighbours
	CellFormulas
	MolarMass
	Boiling
	BreaksUp
	Sublimes
	TriplePoint
	CriticalPoint
	Fusion
	Vaporisation
	HeatCapacity
	Entropy
	Formation
	FreeEnergy
	Expansion
	VapourPressure
	MeltDensity
	BoilDensity
	Shear
	Bulk
	Poisson
	Tensile
	Vickers
	Brinell
	Sound
	Magnetism
	Susceptibility
	Dielectric
	Looks
	Dissolves
	Discovered
	Isolated
	Number
	AlsoCalled
	SpaceGroup
	Habit
	Lustre
	Clarity
	Streak
	Cleaves
	Breaks
	Kinds
)

// Fact is one figure as the source writes it: Note is the condition or the form it
// is of, empty where the source names none.
type Fact struct {
	Of          Kind
	Value, Unit string
	Note        string
}

// String is the value with its unit.
func (f Fact) String() string { return strings.TrimSpace(f.Value + " " + f.Unit) }

var (
	// first is the first number of a value: figures with commas between the
	// thousands, a power of ten after them or on its own.
	first   = regexp.MustCompile(`(` + figures.Minus + `)?(\d[\d,]*(?:\.\d+)?)(?: × 10([⁻⁰¹²³⁴⁵⁶⁷⁸⁹]+))?`)
	powered = regexp.MustCompile(`^10([⁻⁰¹²³⁴⁵⁶⁷⁸⁹]+)`)
)

// Size is a value as a number to rank it by, the lower end of a range; false where
// it is none.
func (f Fact) Size() (float64, bool) {
	raised := func(s string) float64 {
		n, _ := strconv.Atoi(strings.Replace(figures.Lowered(s), figures.Minus, "-", 1))
		return math.Pow(10, float64(n))
	}
	if m := powered.FindStringSubmatch(f.Value); m != nil {
		return raised(m[1]), true
	}
	m := first.FindStringSubmatch(f.Value)
	if m == nil {
		return 0, false
	}
	v, _ := strconv.ParseFloat(strings.ReplaceAll(m[2], ",", ""), 64)
	if m[1] != "" {
		v = -v
	}
	if m[3] != "" {
		v *= raised(m[3])
	}
	return v, true
}

// Find is the first figure of a kind.
func Find(all []Fact, of Kind) (Fact, bool) {
	for _, f := range all {
		if f.Of == of {
			return f, true
		}
	}
	return Fact{}, false
}
