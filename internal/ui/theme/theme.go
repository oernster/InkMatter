// Package theme is where the atlas's colours live: the shared module's pure
// hues and greys, since a muted shade reads as grey on the panel
// (NFR-COLOUR-001). Each thing coloured is named or keyed beside its colour.
package theme

import (
	"image/color"

	shared "remarkablepro-common/ui/theme"

	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/nuclides"
)

// The page's ground and its ink, notes, an arrow that leads nowhere and thin
// lines.
var (
	White = shared.White
	Black = shared.Black
	Note  = shared.Red
	Idle  = shared.Idle
	Line  = shared.Idle
)

// The parts of the drawings: an atom's middle, its electrons and their shells;
// the bars of what is found in nature and of two elements compared; the share
// left with its marker.
var (
	Nucleus  = shared.Yellow
	Electron = shared.Blue
	Shell    = shared.Idle
	Natural  = shared.Yellow
	Pair     = [2]color.RGBA{shared.Orange, shared.Cyan}
	Left     = shared.Cyan
	Marker   = shared.Red
	Blank    = shared.White // an element with no value given
)

var families = [elements.FamilyCount]color.RGBA{
	elements.Alkali: shared.Red, elements.AlkalineEarth: shared.Orange, elements.Transition: shared.Yellow,
	elements.PostTransition: shared.Cyan, elements.Metalloid: shared.Green, elements.Nonmetal: shared.White,
	elements.NobleGas: shared.Black, elements.Lanthanide: shared.Purple, elements.Actinide: shared.Blue, elements.Unsorted: shared.Idle,
}

// lowToHigh are the colours of a property's bands.
var lowToHigh = [elements.Bands]color.RGBA{shared.Purple, shared.Blue, shared.Cyan, shared.Green, shared.Yellow, shared.Orange, shared.Red}

var (
	blocks = []color.RGBA{shared.Red, shared.Cyan, shared.Yellow, shared.Purple}
	states = []color.RGBA{shared.Yellow, shared.Cyan, shared.Red}
)

// Set is the colour of a property's set; Blank for one with no value.
func Set(p elements.Property, set int) color.RGBA {
	switch {
	case set < 0:
		return Blank
	case p == elements.Families:
		return families[set]
	case p == elements.Blocks:
		return blocks[set]
	case p == elements.State:
		return states[set]
	}
	return lowToHigh[set]
}

var lives = [nuclides.BandCount]color.RGBA{
	shared.Black, shared.Purple, shared.Blue, shared.Cyan, shared.Green, shared.Yellow, shared.Orange, shared.Red, shared.Idle,
}

// Life is the colour of a band of half-lives.
func Life(band int) color.RGBA { return lives[band] }

// Edge is the colour of a line round a box of colour c, which shows against it.
func Edge(c color.RGBA) color.RGBA {
	if c == Black {
		return Line
	}
	return Black
}
