package fit

import (
	"fmt"
	"testing"

	"remarkablepro-common/ui/atlas"

	"inkmatter/internal/application"
)

// scale holds every page of a list of bars to its place and the font, those its
// arrows ask for by turn.
func (r rig) scale(of application.ScaledPage, turn atlas.Act, draw func(page int) atlas.Drawn) {
	r.Helper()
	r.Letters(of.Title, of.Title)
	for _, row := range of.Rows {
		r.Letters(row.Name, row.Name+row.Formula+row.Aside+row.Value+row.Standing)
	}
	for page := range len(of.Rows) {
		d := draw(page)
		r.Fits(fmt.Sprintf("%s, page %d", of.Title, page+1), d)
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
			r.scale(of, atlas.Turn, func(page int) atlas.Drawn { return r.p.Superconductors(r.Head(), of, on, page) })
		}
		r.SuperconductorsByYear()
		years := r.TheYears()
		r.Letters(years.Title, years.Note)
		r.Fits("the years", r.p.SuperconductorYears(r.Head(), years))
	})
}

// FR-124 and FR-125: every superconductor with every report of it.
func TestEverySuperconductorFits(t *testing.T) {
	over(t, func(r rig) {
		for i := range r.Superconductors.All {
			r.OpenSuperconductor(i)
			page := r.TheSuperconductor()
			r.Letters(page.Name, page.Name+page.Formula+page.Words)
			for _, g := range page.Groups {
				for _, row := range g.Rows {
					r.Letters(page.Name, row.Label+row.Note+row.Value)
				}
			}
			r.Fits(page.Name, r.p.Superconductor(r.Head(), page, says[i%len(says)]))
			r.EveryReport()
			r.sheet(r.TheReports())
		}
	})
}
