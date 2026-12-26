package fit

import (
	"fmt"
	"testing"

	"remarkablepro-common/ui/scrawl"

	"inkmatter/internal/application"
	"inkmatter/internal/domain/fluids"
	"inkmatter/internal/ui/theme"
	"inkmatter/testkit"
)

// steps are how finely a diagram is tapped, across and up.
const steps = 12

// FR-060 to FR-065: every substance's page at states all over its diagram.
func TestTheSubstancesFit(t *testing.T) {
	const parts = 3
	shared(t, parts, func(r rig, part int) {
		r.Show(application.Phases)
		r.fits("substances", r.p.Substances(r.Head(), r.Substances()))
		for i := range r.Fluids {
			if i%parts != part {
				continue
			}
			for at := range steps * steps {
				r.OpenSubstance(i)
				r.Point((float64(at%steps)+0.5)/steps, (float64(at/steps)+0.5)/steps)
				page := r.TheSubstance()
				r.fits(fmt.Sprint(page.Name, " at place ", at), r.p.Substance(r.Head(), page, says[at%len(says)]))
			}
		}
	})
}

// FR-063: every quantity of every substance typed as long as it can be, in each
// unit, with each of the others worked out.
func TestTheSettingsFit(t *testing.T) {
	over(t, func(r rig) {
		for i := range r.Fluids {
			r.OpenSubstance(i)
			for q := range application.Quantities {
				e := r.Setting(q)
				r.fits("a quantity", r.p.Setting(r.Head(), r.SettingOf(e)))
				for _, celsius := range []bool{false, q == application.Temperature} {
					e = r.Setting(q).Shown(celsius)
					for range 20 {
						e = e.Type("8", false)
					}
					page := r.SettingOf(e)
					r.fits(page.Title, r.p.Setting(r.Head(), page))
				}
			}
		}
	})
}

// FR-066: both paths of every substance with every figure, through a few states.
func TestThePathsFit(t *testing.T) {
	const parts = 6
	shared(t, parts, func(r rig, part int) {
		r.OpenSubstance(part)
		for _, at := range [][2]float64{{0.3, 0.3}, {0.6, 0.6}, {0.9, 0.95}, {0.05, 0.1}} {
			r.OpenSubstance(part)
			r.Point(at[0], at[1])
			for f := range fluids.FigureCount {
				r.Follow(f)
				for _, warm := range []bool{false, true} {
					r.Path(warm)
					page := r.ThePath()
					r.fits(fmt.Sprint(page.Name, " along a path, warm ", warm, ", figure ", f, " from ", at), r.p.Path(r.Head(), page, says[int(f)%len(says)]))
				}
			}
		}
	})
}

// FR-080 to FR-083: every material, alone and beside every other, with a colour
// for each of its elements.
func TestTheMaterialsFit(t *testing.T) {
	const parts = 4
	shared(t, parts, func(r rig, part int) {
		r.Show(application.Materials)
		r.fits("materials", r.p.Shelves(r.Head(), r.Shelves()))
		for i := range r.Materials {
			r.OpenMaterial(i)
			page := r.TheMaterial()
			for _, a := range page.Atoms {
				if _, ok := theme.Atom(a.Symbol); !ok {
					r.Errorf("%s: %s has no colour", page.Name, a.Symbol)
				}
			}
			r.fits(page.Name, r.p.Material(r.Head(), page, says[i%len(says)]))
			for j := range r.Materials {
				if j <= i || (i+j)%parts != part {
					continue
				}
				r.BesideMaterial(0, i)
				r.BesideMaterial(1, j)
				two := r.MaterialsCompared()
				r.fits(fmt.Sprint(two.Solids[0].Name, " beside ", two.Solids[1].Name), r.p.Solids(r.Head(), two))
			}
			r.OpenMaterial(i)
			r.fits("asking beside "+page.Name, r.p.Shelves(r.Head(), r.ShelvesAsking(1)))
		}
	})
}

// FR-101: the list of notes with nothing in it, then with a line for everything
// that can have a notebook of the longest names.
func TestTheNotesFit(t *testing.T) {
	over(t, func(r rig) {
		r.fits("no notes", r.p.Notes(r.Notes(), 0))
		jot := func(open func()) {
			open()
			n := r.Write()
			scrawl.Says(n, "same atoms, two solids", 70, 270)
			n.Saved(n.Saving()())
			r.Wrote()
		}
		for i := range r.Materials {
			jot(func() { r.OpenMaterial(i) })
		}
		for i := range r.Fluids {
			jot(func() { r.OpenSubstance(i) })
		}
		for _, z := range []int{104, 111, 118} {
			jot(func() { r.OpenElement(z) })
			r.fits(r.TheElement().Name+" with notes", r.p.Element(r.Head(), r.TheElement(), ""))
			jot(func() { r.NuclidesOf(z); r.OpenNuclide() })
		}
		all := r.Notes()
		for page := range 10 {
			r.fits(fmt.Sprint("notes, page ", page), r.p.Notes(all, page))
		}
	})
}

// The font has every letter of what is said of the materials and the substances.
func TestTheFontHasTheNewLetters(t *testing.T) {
	over(t, func(r rig) {
		for _, m := range testkit.Sources().Materials {
			r.letters(m.Name, m.Name+m.Formula+m.Words.Text())
			for _, f := range m.Figures {
				r.letters(m.Name, f.Value+f.Unit+f.Note)
			}
		}
		for i := range r.Fluids {
			r.OpenSubstance(i)
			page := r.TheSubstance()
			r.letters(page.Name, page.Name+page.Formula)
		}
	})
}
