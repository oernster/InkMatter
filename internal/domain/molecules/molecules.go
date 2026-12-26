// Package molecules is the molecules of the atlas: their atoms with the places
// worked out for them, what joins them and the figures of each (REQUIREMENTS.md
// FR-190 to FR-193).
package molecules

import (
	"cmp"
	"math"
	"slices"

	"remarkablepro-common/domain/figures"

	"inkmatter/internal/domain/facts"
)

// Family is what a molecule is listed under, in the order of the page. What is
// kept has its number; Every is no family but all the molecules.
type Family int

const (
	Every Family = iota
	Gases
	Acids // with water
	Hydrocarbons
	Solvents // with the alcohols
	Sugars
	AminoAcids
	Life
	Vitamins
	Medicines
	Alkaloids
	Scents
	Pigments
	Polymers // what they are made from
	Families
)

// Reason is why no shape of a molecule is held (FR-193).
type Reason int

const (
	Shaped   Reason = iota
	Element         // one that shapes are not worked out for
	Flexible        // it bends in too many places
	Unknown         // the source tells no more than that it has none
	Reasons
)

// Atom is one of a molecule: its place on the flat drawing, across then up; its place in
// the shape, in picometres.
type Atom struct {
	Element string
	Charge  int `json:",omitempty"`
	Flat    [2]float64
	At      [3]float64
}

// Join is what holds two atoms, by their places, joined Order times.
type Join struct{ A, B, Order int }

// Molecule is one of them.
type Molecule struct {
	Key           string // its own, which never changes
	Name, Formula string
	Also          []string `json:",omitempty"`
	Family        Family
	Article       string
	// Compound and Conformer are what the source of the shape calls it.
	Compound  int
	Conformer string          `json:",omitempty"`
	Lacks     Reason          `json:",omitempty"`
	Mass      figures.Decimal // in g/mol
	Atoms     []Atom
	Joins     []Join
	Figures   []facts.Fact
}

// Atlas is all of them.
type Atlas struct{ All []Molecule }

// Of are the places of a family's molecules, in order.
func (a *Atlas) Of(f Family) (out []int) {
	for i := range a.All {
		if f == Every || a.All[i].Family == f {
			out = append(out, i)
		}
	}
	return out
}

// Elements are the symbols of the elements in a molecule, each once, in the order
// of its formula: carbon, hydrogen, then the others by name.
func (m *Molecule) Elements() (out []string) {
	for _, a := range m.Atoms {
		if !slices.Contains(out, a.Element) {
			out = append(out, a.Element)
		}
	}
	slices.SortFunc(out, func(a, b string) int { return cmp.Or(cmp.Compare(rank(a), rank(b)), cmp.Compare(a, b)) })
	return out
}

const (
	carbon   = "C"
	hydrogen = "H"
)

func rank(symbol string) int {
	switch symbol {
	case carbon:
		return 0
	case hydrogen:
		return 1
	}
	return 2
}

// Length is how long the joins of one sort are: from Least to Most, in picometres.
type Length struct {
	A, B        string
	Order       int
	Least, Most float64
}

// Lengths are those of every sort of join, the sorts without hydrogen first; none
// where no shape is held.
func (m *Molecule) Lengths() (out []Length) {
	if m.Lacks != Shaped {
		return nil
	}
	for _, j := range m.Joins {
		a, b := m.Atoms[j.A], m.Atoms[j.B]
		if later(a.Element, b.Element) {
			a, b = b, a
		}
		long := math.Hypot(math.Hypot(a.At[0]-b.At[0], a.At[1]-b.At[1]), a.At[2]-b.At[2])
		i := slices.IndexFunc(out, func(l Length) bool { return l.A == a.Element && l.B == b.Element && l.Order == j.Order })
		if i < 0 {
			out = append(out, Length{A: a.Element, B: b.Element, Order: j.Order, Least: long, Most: long})
			continue
		}
		out[i].Least, out[i].Most = min(out[i].Least, long), max(out[i].Most, long)
	}
	slices.SortFunc(out, func(a, b Length) int {
		return cmp.Or(cmp.Compare(place(a.B), place(b.B)), cmp.Compare(place(a.A), place(b.A)), cmp.Compare(a.B, b.B), cmp.Compare(a.A, b.A), cmp.Compare(a.Order, b.Order))
	})
	return out
}

// place is where an element stands in the name of a join: carbon first, hydrogen
// last.
func place(symbol string) int {
	switch symbol {
	case carbon:
		return 0
	case hydrogen:
		return 2
	}
	return 1
}

func later(a, b string) bool { return place(a) > place(b) || place(a) == place(b) && a > b }
