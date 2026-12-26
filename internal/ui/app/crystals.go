package app

import (
	"image"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/paint"
)

// crystalsPainter draws the pages of crystals.
type crystalsPainter interface {
	Crystals(h application.Head, title string, of []application.CompositionRow) paint.Drawn
	Forms(h application.Head, of application.FormsPage, says string) paint.Drawn
	EveryForm(h application.Head, title string, of []application.Solid, last, page int) paint.Drawn
	Form(h application.Head, of application.MaterialPage, says string) paint.Drawn
}

func (a *App) crystals(p Painter) paint.Drawn {
	desk := a.d.Desk
	switch at := desk.Page().Crystals; at.View {
	case application.SideBySide:
		return p.Forms(desk.Head(), desk.TheForms(), a.says())
	case application.AllForms:
		title, all := desk.EveryStructure()
		return p.EveryForm(desk.Head(), title, all, at.Form, a.view.page)
	case application.OneForm:
		return p.Form(desk.Head(), desk.TheForm(), a.says())
	case application.AllOfForm:
		return p.Sheet(desk.Head(), desk.TheFormSheet(), a.view.page, a.says())
	}
	title, rows := desk.TheCrystals()
	return p.Crystals(desk.Head(), title, rows)
}

// crystalsTap answers a tap on one of them.
func (a *App) crystalsTap(s paint.Spot, _ image.Point) {
	desk := a.d.Desk
	a.view = view{}
	switch s.Act {
	case paint.OpenCrystals:
		desk.First()
	case paint.OpenComposition:
		desk.OpenComposition(s.At)
	case paint.AnotherForm:
		desk.AnotherForm()
	case paint.WhereStable:
		desk.WhereStable()
	case paint.OpenForm:
		desk.OpenForm(s.At)
	case paint.EveryForm:
		desk.EveryForm()
	case paint.FormFigures:
		desk.FormFigures()
	}
}
