// Package elements is what the atlas knows of the chemical elements: their
// figures as their source writes them, where each stands in the periodic table
// and how a property colours it.
package elements

import (
	"math"
	"strings"

	"inkmatter/internal/domain/facts"
)

// Count is how many elements there are.
const Count = 118

// Element is one element with its figures.
type Element struct {
	Z       int
	Symbol  string
	Name    string
	Config  string // of its electrons, the second one too where the source has two
	Guessed bool   // the configuration is predicted
	States  string // of oxidation
	Figures [Properties]Value
	// Sublimes is where a solid turns to gas with no liquid between.
	Sublimes Value
	// More are the rest of its source's figures (FR-200).
	More []facts.Fact
}

// Lower is the element's name as written inside a sentence.
func (e Element) Lower() string { return strings.ToLower(e.Name) }

// Value is a figure as its source writes it, in SI units. One the source lacks
// has no Text.
type Value struct {
	Text string  // the digits as the source has them, with any range or uncertainty
	Low  float64 // the figure, the lower end of a range
	Mark string  // what it says before the figure, such as about
	Form string  // the form of the element it is of, such as graphite
	When string  // the conditions it holds for, such as at 20 °C
	Said string  // the source's own doubt, such as predicted
}

// Known reports whether the source gives the figure.
func (v Value) Known() bool { return v.Text != "" }

// String is the figure with what is said before it.
func (v Value) String() string {
	if v.Mark != "" {
		return v.Mark + " " + v.Text
	}
	return v.Text
}

// Table is the elements in order of atomic number.
type Table struct{ All []Element }

// Of is the element with z protons, which must be from 1 to Count.
func (t *Table) Of(z int) Element { return t.All[z-1] }

// Has reports whether there is an element with z protons.
func (t *Table) Has(z int) bool { return z >= 1 && z <= len(t.All) }

// Beside is how long a bar for each of two values is against the larger of the
// two, from 0 to 1: nothing for one not known or below nothing.
func Beside(a, b Value) (first, second float64) {
	most := math.Max(a.Low, b.Low)
	part := func(v Value) float64 {
		if !v.Known() || v.Low <= 0 {
			return 0
		}
		return v.Low / most
	}
	return part(a), part(b)
}
