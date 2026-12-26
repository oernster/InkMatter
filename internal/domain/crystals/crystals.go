// Package crystals is the substances of the atlas that make more than one crystal:
// each form with its figures and where its atoms are (REQUIREMENTS.md FR-160 to
// FR-162).
package crystals

import (
	"remarkablepro-common/domain/solid"

	"inkmatter/internal/domain/facts"
	"remarkablepro-common/domain/passage"
)

// Form is one crystal of a substance.
type Form struct {
	Key          string // its own, which never changes
	Name, System string
	Article      string
	// Entry is the number of its file at the open database and By who found the
	// structure or which article states it. Note is a condition of the structure.
	Entry, By, Note string
	// Cell is where its atoms are; a sheet and a molecule have a Structure instead.
	// One with neither is not drawn.
	Cell      *solid.Cell      `json:",omitempty"`
	Structure *solid.Structure `json:",omitempty"`
	// Metal says that its atoms have neighbours but no joins to draw.
	Metal   bool         `json:",omitempty"`
	Pairs   []solid.Pair `json:",omitempty"`
	Figures []facts.Fact
}

// Composition is one substance and its forms. Of is the element whose neighbours
// are counted.
type Composition struct {
	Key, Name, Formula, Of string
	Words                  passage.Passage
	Forms                  []Form
}

// Atlas is all of them.
type Atlas struct{ Compositions []Composition }

// Drawn says that a form's atoms are held.
func (f *Form) Drawn() bool { return f.Cell != nil || f.Structure != nil }

// Model is a form's atoms with what is drawn between them; empty when they are not
// known.
func (f *Form) Model() (m solid.Model) {
	switch {
	case f.Structure != nil:
		return f.Structure.Model()
	case f.Cell == nil:
		return m
	}
	return f.Cell.Model(f.pairs())
}

// Around counts the neighbours of every atom of an element in the whole crystal;
// false when its atoms are not known.
func (f *Form) Around(element string) (out solid.Around, ok bool) {
	switch {
	case f.Structure != nil:
		return f.Structure.Around(), true
	case f.Cell == nil:
		return out, false
	}
	return f.Cell.Around(element, f.pairs()), true
}

// pairs are the elements joined, none of a metal.
func (f *Form) pairs() []solid.Pair {
	if f.Metal {
		return nil
	}
	return f.Pairs
}
