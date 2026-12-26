package app

import (
	"image"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/paint"
)

// electromagnetismPainter draws the pages of electromagnetism.
type electromagnetismPainter interface {
	Conductors(h application.Head, of application.ScaledPage, apart string, page int) paint.Drawn
	Magnets(h application.Head, of application.ScaledPage, page int) paint.Drawn
}

// electromagnetism draws the list showing, at the row a search led to until the
// reader turns from it.
func (a *App) electromagnetism(p Painter) paint.Drawn {
	desk, page := a.d.Desk, a.view.page
	at := desk.Page().Electromagnetism
	if at.Found > 0 {
		page = lastLookedAt
	}
	if at.View == application.Magnetism {
		return p.Magnets(desk.Head(), desk.TheScale(), page)
	}
	return p.Conductors(desk.Head(), desk.TheScale(), desk.Apart(), page)
}

// electromagnetismTap answers a tap on one of them.
func (a *App) electromagnetismTap(s paint.Spot, _ image.Point) {
	desk := a.d.Desk
	a.view = view{}
	switch s.Act {
	case paint.ShowMagnetism:
		desk.ShowMagnetism(s.At > 0)
	case paint.BandGaps:
		desk.BandGaps()
	case paint.OpenRow:
		desk.OpenRow(s.At)
	case paint.TurnScale:
		desk.Unmark()
		a.view.page = s.At
	}
}
