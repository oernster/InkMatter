package fit

import (
	"fmt"
	"testing"

	"inkmatter/internal/application"
)

// FR-180 to FR-182: every substance's drawing with every word an article may add; then the list of its phases.
func TestTheExtremesFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Extremes)
		for _, b := range r.Figures().Body {
			r.Letters("the subject's figures", fmt.Sprint(b))
		}
		for _, s := range r.Extremes.Of {
			r.OpenExtreme(s.Key)
			page := r.TheExtreme()
			r.Letters(s.Key, page.Name+page.Formula+page.Note+page.Place+r.Head().Credit)
			for _, f := range page.Drawing.Fields {
				r.Letters(s.Key, f.Name)
			}
			for _, g := range page.Groups {
				r.Letters(s.Key, g.Title)
				for _, row := range g.Rows {
					r.Letters(s.Key, row.Label+row.Note+row.Value)
				}
			}
			for _, words := range says {
				r.Fits(page.Name, r.p.Extremes(r.Head(), page, words))
			}
			r.ExtremeShown(true)
			r.sheet(r.TheExtremePhases())
		}
	})
}
