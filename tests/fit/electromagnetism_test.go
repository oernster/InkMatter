package fit

import (
	"testing"

	"remarkablepro-common/ui/atlas"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/paint"
)

// FR-170, FR-171 and FR-173: every page of both lists.
func TestElectromagnetismFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Electromagnetism)
		apart := r.Apart()
		r.Letters("the note", apart)
		of := r.TheScale()
		r.scale(of, paint.TurnScale, func(page int) atlas.Drawn { return r.p.Conductors(r.Head(), of, apart, page) })
		r.ShowMagnetism(true)
		magnets := r.TheScale()
		r.scale(magnets, paint.TurnScale, func(page int) atlas.Drawn { return r.p.Magnets(r.Head(), magnets, page) })
	})
}
