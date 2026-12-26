package app

import (
	"image"

	"inkmatter/internal/ui/paint"
)

// further answers a tap on a page of the substances, of the materials or of a
// subject with acts of its own.
func (a *App) further(s paint.Spot, at image.Point) {
	switch s.Act / paint.ActsEach * paint.ActsEach {
	case paint.SuperconductorsActs:
		a.superconductorsTap(s, at)
	case paint.SpectraActs:
		a.spectraTap(s, at)
	case paint.CrystalsActs:
		a.crystalsTap(s, at)
	case paint.ElectromagnetismActs:
		a.electromagnetismTap(s, at)
	case paint.ExtremesActs:
		a.extremesTap(s, at)
	case paint.MoleculesActs:
		a.moleculesTap(s, at)
	default:
		a.matter(s, at)
	}
}
