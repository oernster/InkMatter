// Package electromagnetism holds how much materials resist an electric current and
// how warm the order of their magnets lasts.
package electromagnetism

import (
	"cmp"
	"slices"

	"remarkablepro-common/domain/figures"
)

// Range is a figure as its source gives it, in one unit; Low and High are the same
// where it is no range. Rough is the source's own word before it, such as about.
type Range struct {
	Low, High figures.Decimal
	Rough     string
}

// Sort is how well a material conducts.
type Sort int

const (
	Metal Sort = iota
	Between
	Insulator
	Sorts
)

// The borders between the sorts in ohm metres are this atlas's own: no source gives
// any. No metal it holds resists as much as the first; every glass and plastic
// resists more than the second.
const (
	MetalUnder    = 1e-5
	InsulatorFrom = 1e8
)

// Named is what a row is of. Material is the key of one held, Element the symbol
// of one that is no material held.
type Named struct{ Name, Formula, Material, Element string }

// Conductor is a material with its resistivity in ohm metres. Note is what the
// figure holds for.
type Conductor struct {
	Named
	Resists Range
	Note    string
}

// Sort is that of its resistivity, by the lower end of a range.
func (c Conductor) Sort() Sort {
	switch r := c.Resists.Low.Float(); {
	case r < MetalUnder:
		return Metal
	case r < InsulatorFrom:
		return Between
	}
	return Insulator
}

// Order is how the small magnets of a material's atoms stand to one another. The
// packed file holds its number.
type Order int

const (
	Ferro     Order = iota // all one way
	Ferri                  // against one another, one way the stronger
	Antiferro              // against one another, equal
	Unknown                // the source does not say
	Orders
)

// Magnet is a material with the temperature in kelvin its magnetic order lasts to.
type Magnet struct {
	Named
	Order Order
	Lasts Range
}

// Atlas is every one of both.
type Atlas struct {
	Conductors []Conductor
	Magnets    []Magnet
}

// Sorted are both in order: what resists least and what stays ordered warmest come
// first.
func (a Atlas) Sorted() Atlas {
	out := Atlas{slices.Clone(a.Conductors), slices.Clone(a.Magnets)}
	slices.SortStableFunc(out.Conductors, func(a, b Conductor) int { return compare(a.Resists, b.Resists) })
	slices.SortStableFunc(out.Magnets, func(a, b Magnet) int { return compare(b.Lasts, a.Lasts) })
	return out
}

func compare(a, b Range) int {
	return cmp.Or(cmp.Compare(a.Low.Float(), b.Low.Float()), cmp.Compare(a.High.Float(), b.High.Float()))
}
