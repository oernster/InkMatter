package app

import (
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/paint"
)

// forms among all of them.
const (
	diamondForm = 0
	vaterite    = 14
)

func (p drawn) Crystals(h worded.Head, title string, of []application.CompositionRow) atlas.Drawn {
	return p.Said(p.Painter.Crystals(h, title, of), "crystals: %s", title)
}

func (p drawn) Forms(h worded.Head, of application.FormsPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Forms(h, of, says), "beside %s from %s: %s", of.Title, of.Forms[0].Name, says)
}

func (p drawn) EveryForm(h worded.Head, title string, of []application.Solid, last, page int) atlas.Drawn {
	return p.Said(p.Painter.EveryForm(h, title, of, last, page), "structures, page %d", page)
}

func (p drawn) Form(h worded.Head, of application.MaterialPage, says string) atlas.Drawn {
	return p.Said(p.Painter.Form(h, of, says), "form %s: %s", of.Name, says)
}

// FR-160 to FR-162: a composition opened, its forms turned through, one opened with
// its figures and all of them on one list.
func TestTheCrystals(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Crystals)
	r.Does(paint.OpenComposition, diamondForm)
	r.Sees("beside Carbon, four ways from Diamond")
	r.Does(paint.AnotherForm, 0)
	r.Sees("beside Carbon, four ways from Graphite")
	r.Does(atlas.Move, 1)
	r.Sees("beside Silica, five ways from Quartz")
	r.Does(atlas.Move, -1)
	r.Sees("beside Carbon, four ways from Diamond")
	r.Does(paint.OpenForm, diamondForm)
	r.Sees("form Diamond")
	r.Does(paint.FormFigures, 0)
	r.Sees("sheet Diamond")
	r.Does(paint.OpenForm, diamondForm)
	r.Sees("form Diamond")
	r.Does(paint.OpenComposition, diamondForm)
	r.Sees("beside Carbon")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("crystals")
	r.Does(paint.EveryForm, 0)
	r.Sees("structures, page 0")
	r.Does(atlas.Turn, 1)
	r.Sees("structures, page 1")
	r.Does(atlas.Turn, 0)
	r.Sees("structures, page 0")
	r.Does(paint.OpenForm, vaterite)
	r.Sees("form Vaterite")
	r.Does(atlas.Move, 1)
	r.Sees("form Andalusite")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("crystals")
	r.Does(paint.EveryForm, 0)
	r.Sees("structures")
	r.Does(paint.OpenCrystals, 0)
	r.Sees("crystals")
}
