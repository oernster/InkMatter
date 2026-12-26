// Package theme is where the atlas's colours live: the shared module's pure
// hues and greys, since a muted shade reads as grey on the panel
// (NFR-COLOUR-001). Each thing coloured is named or keyed beside its colour.
package theme

import (
	"image/color"

	shared "remarkablepro-common/ui/theme"

	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/fluids"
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

// A phase diagram's phases, with the part of helium's under its triple point,
// where it is superfluid.
var (
	phases = [fluids.PhaseCount]color.RGBA{
		fluids.Solid: shared.Cyan, fluids.Liquid: shared.Blue, fluids.Vapour: shared.White, fluids.Gas: shared.White, fluids.Supercritical: shared.Yellow,
	}
	Superfluid = shared.Idle
)

// Phase is the colour of a phase.
func Phase(p fluids.Phase) color.RGBA { return phases[p] }

// The parts of a graph: the liquid's line, that of every other phase, the line
// where two stand together and the ground under the dome where they may.
var (
	LiquidLine = shared.Blue
	OtherLine  = shared.Red
	Dome       = shared.Green
)

// atoms are the colours of the elements in the materials.
var atoms = map[string]color.RGBA{
	"C": shared.Black, "Si": shared.Orange, "Ge": shared.Green, "Ga": shared.Purple, "As": shared.Yellow, "N": shared.Blue, "Cu": shared.Orange,
	"Al": shared.Idle, "Fe": shared.Red, "Ti": shared.Cyan, "Na": shared.Purple, "Cl": shared.Green, "Mg": shared.Yellow, "O": shared.Red,
}

// Atom is the colour of an element's atoms; false for one that has none yet.
func Atom(symbol string) (color.RGBA, bool) {
	c, ok := atoms[symbol]
	return c, ok
}

// Edge is the colour of a line round a box of colour c, which shows against it.
func Edge(c color.RGBA) color.RGBA {
	if c == Black {
		return Line
	}
	return Black
}
