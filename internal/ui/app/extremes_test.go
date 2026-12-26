package app

import (
	"testing"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/paint"
)

func (p drawn) Extremes(h application.Head, of application.ExtremePage, says string) paint.Drawn {
	return p.said(p.Painter.Extremes(h, of, says), "extreme phases of %s: %s", of.Name, says)
}

// FR-180: from ice to helium, to the list of its phases and back to its drawing.
func TestTheExtremePhases(t *testing.T) {
	r := opened(t, application.Extremes)
	r.does(paint.Move, 1)
	r.sees("extreme phases of Helium-4")
	r.does(paint.ListExtremes, 0)
	r.sees("sheet Helium-4")
	r.does(paint.DrawExtreme, 1)
	r.sees("extreme phases of Helium-4")
}
