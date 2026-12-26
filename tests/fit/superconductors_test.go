package fit

import (
	"fmt"
	"testing"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/paint"
)

// scale holds every page of a list of bars to its place and the font, those its
// arrows ask for by turn.
func (r rig) scale(of application.ScaledPage, turn paint.Act, draw func(page int) paint.Drawn) {
	r.Helper()
	r.letters(of.Title, of.Title)
	for _, row := range of.Rows {
		r.letters(row.Name, row.Name+row.Formula+row.Aside+row.Value+row.Standing)
	}
	for page := range len(of.Rows) {
		d := draw(page)
		r.fits(fmt.Sprintf("%s, page %d", of.Title, page+1), d)
		more := false
		for _, s := range d.Spots {
			more = more || s.Act == turn && s.At > page
		}
		if !more {
			return
		}
	}
	r.Errorf("%s has no last page", of.Title)
}

// FR-120 to FR-123: the list, each family's and the years.
func TestTheSuperconductorsFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Superconductors)
		for family := application.NoRow; family < len(application.SuperconductorKeys()); family++ {
			r.ListSuperconductors(family)
			of, on := r.TheSuperconductors()
			r.scale(of, paint.Turn, func(page int) paint.Drawn { return r.p.Superconductors(r.Head(), of, on, page) })
		}
		r.SuperconductorsByYear()
		years := r.TheYears()
		r.letters(years.Title, years.Note)
		r.fits("the years", r.p.SuperconductorYears(r.Head(), years))
	})
}

// FR-124 and FR-125: every superconductor with every report of it.
func TestEverySuperconductorFits(t *testing.T) {
	over(t, func(r rig) {
		for i := range r.Superconductors.All {
			r.OpenSuperconductor(i)
			page := r.TheSuperconductor()
			r.letters(page.Name, page.Name+page.Formula+page.Words)
			for _, g := range page.Groups {
				for _, row := range g.Rows {
					r.letters(page.Name, row.Label+row.Note+row.Value)
				}
			}
			r.fits(page.Name, r.p.Superconductor(r.Head(), page, says[i%len(says)]))
			r.EveryReport()
			r.sheet(r.TheReports())
		}
	})
}
