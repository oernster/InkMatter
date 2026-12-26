package app

import (
	"image"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/paint"
)

// superconductorsPainter draws the pages of superconductors.
type superconductorsPainter interface {
	Superconductors(h application.Head, of application.ScaledPage, family, page int) paint.Drawn
	SuperconductorYears(h application.Head, of application.YearsPage) paint.Drawn
	Superconductor(h application.Head, of application.SuperconductorPage, says string) paint.Drawn
}

func (a *App) superconductors(p Painter) paint.Drawn {
	desk := a.d.Desk
	switch desk.Page().Superconductors.View {
	case application.SuperconductorYears:
		return p.SuperconductorYears(desk.Head(), desk.TheYears())
	case application.OneSuperconductor:
		return p.Superconductor(desk.Head(), desk.TheSuperconductor(), a.says())
	case application.SuperconductorReports:
		return p.Sheet(desk.Head(), desk.TheReports(), a.view.page, a.says())
	}
	of, family := desk.TheSuperconductors()
	return p.Superconductors(desk.Head(), of, family, a.view.page)
}

// superconductorsTap answers a tap on one of them.
func (a *App) superconductorsTap(s paint.Spot, _ image.Point) {
	desk := a.d.Desk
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
