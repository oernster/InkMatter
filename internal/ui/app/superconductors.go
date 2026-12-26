package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/paint"
)

// superconductorsPainter draws the pages of superconductors.
type superconductorsPainter interface {
	Superconductors(h worded.Head, of application.ScaledPage, family, page int) atlas.Drawn
	SuperconductorYears(h worded.Head, of application.YearsPage) atlas.Drawn
	Superconductor(h worded.Head, of application.SuperconductorPage, says string) atlas.Drawn
}

func (a *pages) superconductors(p Painter, says string) atlas.Drawn {
	desk := a.desk
	switch desk.Page().Superconductors.View {
	case application.SuperconductorYears:
		return p.SuperconductorYears(desk.Head(), desk.TheYears())
	case application.OneSuperconductor:
		return p.Superconductor(desk.Head(), desk.TheSuperconductor(), says)
	case application.SuperconductorReports:
		return p.Figures(desk.Head(), desk.TheReports(), a.view.page, says)
	}
	of, family := desk.TheSuperconductors()
	return p.Superconductors(desk.Head(), of, family, a.view.page)
}

// superconductorsTap answers a tap on one of them.
func (a *pages) superconductorsTap(p Painter, s atlas.Spot, _ image.Point) {
	desk := a.desk
	switch s.Act {
	case paint.OpenSuperconductor:
		desk.OpenSuperconductor(s.At)
	case paint.ListSuperconductors:
		desk.ListSuperconductors(s.At)
	case paint.SuperconductorsByYear:
		desk.SuperconductorsByYear()
	case paint.EveryReport:
		desk.EveryReport()
	}
	a.view = view{}
}
