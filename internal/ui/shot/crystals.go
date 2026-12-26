package shot

import (
	"inkmatter/internal/application"
	"inkmatter/internal/ui/paint"
)

// The forms the pictures show, counted over every composition.
const (
	diamondForm = 0
	quartzForm  = 4
	coesite     = 7 // whose atoms are not drawn
	calcite     = 12
	kyanite     = 16
	alphaIron   = 22
)

// crystals draws crystals.
func crystals(add adds, p *paint.Painter, d *application.Desk) {
	d.Show(application.Crystals)
	title, rows := d.TheCrystals()
	add("crystals", p.Crystals(d.Head(), title, rows))
	beside := func(name string, i int) {
		d.OpenComposition(i)
		add(name, p.Forms(d.Head(), d.TheForms(), ""))
	}
	beside("crystals-beside", diamondForm)
	beside("crystals-calcite", calcite)
	beside("crystals-iron", alphaIron)
	beside("crystals-undrawn", coesite)
	d.EveryForm()
	title, all := d.EveryStructure()
	add("crystals-structures", p.EveryForm(d.Head(), title, all, diamondForm, 0))
	form := func(name string, i int) {
		d.OpenForm(i)
		add(name, p.Form(d.Head(), d.TheForm(), ""))
	}
	form("crystal", calcite)
	form("crystal-quartz", quartzForm)
	form("crystal-kyanite", kyanite)
	form("crystal-undrawn", coesite)
	d.FormFigures()
	add("crystal-figures", p.Figures(d.Head(), d.TheFormSheet(), 0, ""))
}
