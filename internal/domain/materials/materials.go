// Package materials is some familiar solids: where their atoms lie, by the edges
// and places their sources give, with what was measured of each (REQUIREMENTS.md
// FR-080 to FR-083, FR-201 to FR-203).
package materials

import (
	"remarkablepro-common/domain/solid"

	"inkmatter/internal/domain/facts"
	"remarkablepro-common/domain/passage"
)

// Family is what a material is listed under, in the order of the page. What is kept
// has its number.
type Family int

const (
	Metals Family = iota
	Semiconductors
	Oxides
	Salts
	Ceramics // carbides, nitrides and borides
	Minerals
	Carbon
	Plastics
	Families
)

// Material is one of the solids.
type Material struct {
	Key           string // its own, which never changes
	Name, Formula string
	Family        Family
	Structure     solid.Structure
	Figures       []facts.Fact
	// Element is the symbol of the element whose words are its own; else Words
	// are.
	Element string
	Words   passage.Passage
}
