package theme

import (
	"image/color"

	shared "remarkablepro-common/ui/theme"

	"inkmatter/internal/domain/superconductors"
)

// Superconducting are the colours of the families of superconductors.
var Superconducting = [superconductors.Families]color.RGBA{
	superconductors.Cuprate: shared.Blue, superconductors.Iron: shared.Red, superconductors.Hydride: shared.Purple, superconductors.Other: shared.Green,
}

// The field one bears: where there is no resistance, the line that ends it and
// where liquid helium boils. Then the parts of the subject's tile.
var (
	NoResistance = shared.Cyan
	FieldLine    = shared.Blue
	Helium       = shared.Red

	Floating    = shared.Idle // the magnet
	Held        = shared.Blue // the superconductor under it
	MagnetField = shared.Red
)
