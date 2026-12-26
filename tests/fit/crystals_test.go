package fit

import (
	"strings"
	"testing"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/paint"
)

// FR-160 to FR-162: the compositions, the forms of each side by side, every form with
// its figures and all of them on their lists.
func TestTheCrystalsFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Crystals)
		title, rows := r.TheCrystals()
		r.fits("crystals", r.p.Crystals(r.Head(), title, rows))
		title, all := r.EveryStructure()
		r.pages(title, func(page int) paint.Drawn { return r.p.EveryForm(r.Head(), title, all, 0, page) })
		r.letters("credit", r.Credit())
		for i, f := range all {
			r.OpenComposition(i)
			beside := r.TheForms()
			r.letters(beside.Title, beside.Title+beside.Formula+beside.Words+r.Credit())
			for _, row := range beside.Rows {
				r.letters(beside.Title, row.Label+strings.Join(row.Values, ""))
			}
			for _, stable := range []bool{false, true} { // with the button to come and without
				beside.Stable = stable
				r.fits(beside.Title+" with "+f.Name, r.p.Forms(r.Head(), beside, says[i%len(says)]))
			}
			r.OpenForm(i)
			page := r.TheForm()
			r.letters(page.Name, page.Name+page.Formula+page.Note+page.Words+r.Credit())
			for _, row := range page.Built {
				r.letters(page.Name, row.Label+row.Note+row.Value)
			}
			for _, words := range says {
				r.fits(page.Name, r.p.Form(r.Head(), page, words))
			}
			r.FormFigures()
			r.sheet(r.TheFormSheet())
		}
	})
}
