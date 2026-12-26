package fit

import (
	"strings"
	"testing"

	"remarkablepro-common/ui/atlas"

	"inkmatter/internal/application"
)

// FR-160 to FR-162: the compositions, the forms of each side by side, every form with
// its figures and all of them on their lists.
func TestTheCrystalsFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Crystals)
		title, rows := r.TheCrystals()
		r.Fits("crystals", r.p.Crystals(r.Head(), title, rows))
		title, all := r.EveryStructure()
		r.EachPage(title, func(page int) atlas.Drawn { return r.p.EveryForm(r.Head(), title, all, 0, page) })
		r.Letters("credit", r.Head().Credit)
		for i, f := range all {
			r.OpenComposition(i)
			beside := r.TheForms()
			r.Letters(beside.Title, beside.Title+beside.Formula+beside.Words+r.Head().Credit)
			for _, row := range beside.Rows {
				r.Letters(beside.Title, row.Label+strings.Join(row.Values, ""))
			}
			for _, stable := range []bool{false, true} { // with the button to come and without
				beside.Stable = stable
				r.Fits(beside.Title+" with "+f.Name, r.p.Forms(r.Head(), beside, says[i%len(says)]))
			}
			r.OpenForm(i)
			page := r.TheForm()
			r.Letters(page.Name, page.Name+page.Formula+page.Note+page.Words+r.Head().Credit)
			for _, row := range page.Built {
				r.Letters(page.Name, row.Label+row.Note+row.Value)
			}
			for _, words := range says {
				r.Fits(page.Name, r.p.Form(r.Head(), page, words))
			}
			r.FormFigures()
			r.sheet(r.TheFormSheet())
		}
	})
}
