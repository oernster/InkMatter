package app

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/paint"
)

// crystalsPainter draws the pages of crystals.
type crystalsPainter interface {
	Crystals(h worded.Head, title string, of []application.CompositionRow) atlas.Drawn
	Forms(h worded.Head, of application.FormsPage, says string) atlas.Drawn
	EveryForm(h worded.Head, title string, of []application.Solid, last, page int) atlas.Drawn
	Form(h worded.Head, of application.MaterialPage, says string) atlas.Drawn
}

func (a *pages) crystals(p Painter, says string) atlas.Drawn {
	desk := a.desk
	switch at := desk.Page().Crystals; at.View {
	case application.SideBySide:
		return p.Forms(desk.Head(), desk.TheForms(), says)
	case application.AllForms:
		title, all := desk.EveryStructure()
		return p.EveryForm(desk.Head(), title, all, at.Form, a.view.page)
	case application.OneForm:
		return p.Form(desk.Head(), desk.TheForm(), says)
	case application.AllOfForm:
		return p.Figures(desk.Head(), desk.TheFormSheet(), a.view.page, says)
	}
	title, rows := desk.TheCrystals()
	return p.Crystals(desk.Head(), title, rows)
}

// crystalsTap answers a tap on one of them.
func (a *pages) crystalsTap(p Painter, s atlas.Spot, _ image.Point) {
	desk := a.desk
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
