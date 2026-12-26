package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/paint"
)

func (p drawn) Extremes(h worded.Head, of application.ExtremePage, says string) atlas.Drawn {
	return p.Said(p.Painter.Extremes(h, of, says), "extreme phases of %s: %s", of.Name, says)
}

// FR-180: from ice to helium, to the list of its phases and back to its drawing.
func TestTheExtremePhases(t *testing.T) {
	r := opened(t, application.Extremes)
	r.Does(atlas.Move, 1)
	r.Sees("extreme phases of Helium-4")
	r.Does(paint.ListExtremes, 0)
	r.Sees("sheet Helium-4")
	r.Does(paint.DrawExtreme, 1)
	r.Sees("extreme phases of Helium-4")
}
