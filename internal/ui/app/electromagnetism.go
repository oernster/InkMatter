package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/paint"
)

// electromagnetismPainter draws the pages of electromagnetism.
type electromagnetismPainter interface {
	Conductors(h worded.Head, of application.ScaledPage, apart string, page int) atlas.Drawn
	Magnets(h worded.Head, of application.ScaledPage, page int) atlas.Drawn
}

// electromagnetism draws the list showing, at the row a search led to until the
// reader turns from it.
func (a *pages) electromagnetism(p Painter) atlas.Drawn {
	desk, page := a.desk, a.view.page
	at := desk.Page().Electromagnetism
	if at.Found > 0 {
		page = loop.LastLookedAt
	}
	if at.View == application.Magnetism {
		return p.Magnets(desk.Head(), desk.TheScale(), page)
	}
	return p.Conductors(desk.Head(), desk.TheScale(), desk.Apart(), page)
}

// electromagnetismTap answers a tap on one of them.
func (a *pages) electromagnetismTap(p Painter, s atlas.Spot, _ image.Point) {
	desk := a.desk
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
