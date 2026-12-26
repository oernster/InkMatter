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
	// Unheld is where a substance's solid may be and its border is not held.
	Unheld = shared.Idle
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
	// Bar is a material in a ranking; Seen the energies of light we can see.
	Bar   = shared.Blue
	Seen  = shared.Yellow
	Blank = shared.White // an element with no value given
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

// sorts are the colours of what a nuclide of a chain does.
var sorts = [nuclides.Sorts]color.RGBA{
	nuclides.Settled: shared.Black, nuclides.Alpha: shared.Yellow, nuclides.BetaMinus: shared.Blue, nuclides.Capture: shared.Cyan,
	nuclides.Another: shared.Orange, nuclides.Lost: shared.White,
}

// Sort is the colour of a sort of decay.
func Sort(s nuclides.Sort) color.RGBA { return sorts[s] }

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

// atoms are the colours of the elements in the materials and the molecules,
// no two alike in one compound.
var atoms = map[string]color.RGBA{
	"C": shared.Black, "H": shared.White,
	"Si": shared.Orange, "Cu": shared.Orange, "P": shared.Orange, "Se": shared.Orange, "B": shared.Orange, "I": shared.Orange, "Be": shared.Orange, "Rb": shared.Orange, "Os": shared.Orange,
	"Ge": shared.Green, "Cl": shared.Green, "F": shared.Green, "Ni": shared.Green, "Pr": shared.Green,
	"Ga": shared.Purple, "Na": shared.Purple, "In": shared.Purple, "Te": shared.Purple, "Li": shared.Purple, "K": shared.Purple, "Co": shared.Purple, "V": shared.Purple, "Mn": shared.Purple, "Nd": shared.Purple, "Eu": shared.Purple, "Ho": shared.Purple,
	"As": shared.Yellow, "Mg": shared.Yellow, "S": shared.Yellow, "Cd": shared.Yellow, "Cs": shared.Yellow, "Ce": shared.Yellow, "Th": shared.Yellow, "Ca": shared.Yellow, "Ba": shared.Yellow, "Au": shared.Yellow,
	"N": shared.Blue, "Ta": shared.Blue, "Nb": shared.Blue, "Rh": shared.Blue, "Ir": shared.Blue,
	"Fe": shared.Red, "O": shared.Red, "Sb": shared.Red, "Br": shared.Red, "Er": shared.Red,
	"Ti": shared.Cyan, "Zn": shared.Cyan, "Sn": shared.Cyan, "Zr": shared.Cyan, "U": shared.Cyan, "Sr": shared.Cyan, "W": shared.Cyan, "Hf": shared.Cyan, "Y": shared.Cyan, "Pa": shared.Cyan, "Sc": shared.Cyan,
	"Al": shared.Idle, "Pb": shared.Idle, "Ag": shared.Idle, "Cr": shared.Idle, "Mo": shared.Idle, "Pd": shared.Idle, "Pt": shared.Idle, "Re": shared.Idle, "Ru": shared.Idle, "Tl": shared.Idle, "La": shared.Idle, "Gd": shared.Idle, "Tb": shared.Idle, "Dy": shared.Idle, "Tm": shared.Idle, "Yb": shared.Idle, "Lu": shared.Idle,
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
