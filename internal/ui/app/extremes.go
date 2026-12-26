package app

import (
	"image"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/paint"
)

// extremesPainter draws the pages of extreme phases.
type extremesPainter interface {
	Extremes(h application.Head, of application.ExtremePage, says string) paint.Drawn
}

func (a *App) extremes(p Painter) paint.Drawn {
	desk := a.d.Desk
	if desk.Page().Extremes.View == application.ExtremePhases {
		return p.Sheet(desk.Head(), desk.TheExtremePhases(), a.view.page, a.says())
	}
	return p.Extremes(desk.Head(), desk.TheExtreme(), a.says())
}

// extremesTap answers a tap on one of them.
func (a *App) extremesTap(s paint.Spot, _ image.Point) {
	a.d.Desk.ExtremeShown(s.Act == paint.ListExtremes)
	a.view = view{}
}
