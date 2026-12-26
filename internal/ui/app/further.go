package app

import (
	"image"

	"remarkablepro-common/ui/atlas"

	"inkmatter/internal/ui/paint"
)

// further answers a tap on a page of the substances, of the materials or of a
// subject with acts of its own.
func (a *pages) further(p Painter, s atlas.Spot, at image.Point) {
	switch s.Act.Block() {
	case paint.SuperconductorsActs:
		a.superconductorsTap(p, s, at)
	case paint.SpectraActs:
		a.spectraTap(p, s, at)
	case paint.CrystalsActs:
		a.crystalsTap(p, s, at)
	case paint.ElectromagnetismActs:
		a.electromagnetismTap(p, s, at)
	case paint.ExtremesActs:
		a.extremesTap(p, s, at)
	case paint.MoleculesActs:
		a.moleculesTap(p, s, at)
	default:
		a.matter(p, s, at)
	}
}
