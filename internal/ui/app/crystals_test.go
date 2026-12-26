package app

import (
	"testing"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/paint"
)

// forms among all of them.
const (
	diamondForm = 0
	vaterite    = 14
)

func (p drawn) Crystals(h application.Head, title string, of []application.CompositionRow) paint.Drawn {
	return p.said(p.Painter.Crystals(h, title, of), "crystals: %s", title)
}

func (p drawn) Forms(h application.Head, of application.FormsPage, says string) paint.Drawn {
	return p.said(p.Painter.Forms(h, of, says), "beside %s from %s: %s", of.Title, of.Forms[0].Name, says)
}

func (p drawn) EveryForm(h application.Head, title string, of []application.Solid, last, page int) paint.Drawn {
	return p.said(p.Painter.EveryForm(h, title, of, last, page), "structures, page %d", page)
}

func (p drawn) Form(h application.Head, of application.MaterialPage, says string) paint.Drawn {
	return p.said(p.Painter.Form(h, of, says), "form %s: %s", of.Name, says)
}

// FR-160 to FR-162: a composition opened, its forms turned through, one opened with
// its figures and all of them on one list.
func TestTheCrystals(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Crystals)
	r.does(paint.OpenComposition, diamondForm)
	r.sees("beside Carbon, four ways from Diamond")
	r.does(paint.AnotherForm, 0)
	r.sees("beside Carbon, four ways from Graphite")
	r.does(paint.Move, 1)
	r.sees("beside Silica, five ways from Quartz")
	r.does(paint.Move, -1)
	r.sees("beside Carbon, four ways from Diamond")
	r.does(paint.OpenForm, diamondForm)
	r.sees("form Diamond")
	r.does(paint.FormFigures, 0)
	r.sees("sheet Diamond")
	r.does(paint.OpenForm, diamondForm)
	r.sees("form Diamond")
	r.does(paint.OpenComposition, diamondForm)
	r.sees("beside Carbon")
	r.does(paint.Go, layout.NavFirst)
	r.sees("crystals")
	r.does(paint.EveryForm, 0)
	r.sees("structures, page 0")
	r.does(paint.Turn, 1)
	r.sees("structures, page 1")
	r.does(paint.Turn, 0)
	r.sees("structures, page 0")
	r.does(paint.OpenForm, vaterite)
	r.sees("form Vaterite")
	r.does(paint.Move, 1)
	r.sees("form Andalusite")
	r.does(paint.Go, layout.NavFirst)
	r.sees("crystals")
	r.does(paint.EveryForm, 0)
	r.sees("structures")
	r.does(paint.OpenCrystals, 0)
	r.sees("crystals")
}
