package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/paint"
)

// extremesPainter draws the pages of extreme phases.
type extremesPainter interface {
	Extremes(h worded.Head, of application.ExtremePage, says string) atlas.Drawn
}

func (a *pages) extremes(p Painter, says string) atlas.Drawn {
	desk := a.desk
	if desk.Page().Extremes.View == application.ExtremePhases {
		return p.Figures(desk.Head(), desk.TheExtremePhases(), a.view.page, says)
	}
	return p.Extremes(desk.Head(), desk.TheExtreme(), says)
}

// extremesTap answers a tap on one of them.
func (a *pages) extremesTap(p Painter, s atlas.Spot, _ image.Point) {
	a.desk.ExtremeShown(s.Act == paint.ListExtremes)
	a.view = view{}
}
