package fit

import (
	"fmt"
	"image/color"
	"testing"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/scrawl"

	"inkmatter/internal/application"
	"inkmatter/internal/domain/fluids"
	"inkmatter/internal/ui/theme"
	"inkmatter/testkit"
)

// steps are how finely a diagram is tapped, across and up.
const steps = 12

// hand is the last substance with a diagram laid out by hand.
const hand = 5

// few is how many places one is taken of where all would say the same.
const few = 6

// FR-060 to FR-065: every substance's page at states all over its diagram.
func TestTheSubstancesFit(t *testing.T) {
	const parts = 3
	shared(t, parts, func(r rig, part int) {
		r.Show(application.Phases)
		for by := range 2 {
			if part != by {
				continue
			}
			for page := range 4 {
				r.Fits(fmt.Sprint("substances ", by, page), r.p.Substances(r.Head(), r.TheSubstances(), page))
				r.List(true)
				r.Fits(fmt.Sprint("diagrams ", by, page), r.p.Diagrams(r.Head(), r.Diagrams(), by > 0, page))
				r.List(false)
			}
			r.Sort()
		}
		for i := range r.Fluids {
			if i%parts != part {
				continue
			}
			for at := range steps * steps {
				if i > hand && (at+i)%few != 0 { // drawn by one rule: some each
					continue
				}
				r.OpenSubstance(i)
				r.Point((float64(at%steps)+0.5)/steps, (float64(at/steps)+0.5)/steps)
				page := r.TheSubstance()
				r.Fits(fmt.Sprint(page.Name, " at place ", at), r.p.Substance(r.Head(), page, says[at%len(says)]))
				if at%few != i%few { // each place is on some substance's sheet
					continue
				}
				r.Everything()
				for n := range 2 {
					r.Fits(fmt.Sprint(page.Name, ", every figure at place ", at, " page ", n), r.p.Figures(r.Head(), r.TheSubstanceSheet(), n, says[at%len(says)]))
				}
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
				r.Fits("a quantity", r.p.Setting(r.Head(), r.SettingOf(e)))
				for _, celsius := range []bool{false, q == application.Temperature} {
					e = r.Setting(q).Shown(celsius)
					for range 20 {
						e = e.Type("8", false)
					}
					page := r.SettingOf(e)
					r.Fits(page.Title, r.p.Setting(r.Head(), page))
				}
			}
		}
	})
}

// FR-066: both paths of every substance with every figure, through a few states.
func TestThePathsFit(t *testing.T) {
	const parts = 6
	shared(t, parts, func(r rig, part int) {
		for i := part; i < len(r.Fluids); i += parts {
			for n, at := range [][2]float64{{0.3, 0.3}, {0.6, 0.6}, {0.9, 0.95}, {0.05, 0.1}} {
				r.OpenSubstance(i)
				r.Point(at[0], at[1])
				for f := range fluids.FigureCount {
					if i > hand && (int(f)+n)%2 != 0 {
						continue
					}
					r.Follow(f)
					for _, warm := range []bool{false, true} {
						r.Path(warm)
						page := r.ThePath()
						r.Fits(fmt.Sprint(page.Name, " along a path, warm ", warm, ", figure ", f, " from ", at), r.p.Path(r.Head(), page, says[int(f)%len(says)]))
					}
				}
			}
		}
	})
}

// besides is how many others each material is set beside: every one of the first
// few and some all through the list.
const besides = 12

// FR-080 to FR-083, FR-201, FR-202: every material, alone, with every figure of it
// and beside others, with a colour for each of its elements and no two of them alike.
func TestTheMaterialsFit(t *testing.T) {
	const parts = 4
	shared(t, parts, func(r rig, part int) {
		many := len(r.Materials)
		for i := part; i < many; i += parts {
			r.OpenMaterial(i)
			page := r.TheMaterial()
			r.Letters(page.Name, page.Words)
			colours := map[color.RGBA]string{}
			for _, a := range page.Atoms {
				c, ok := theme.Atom(a.Symbol)
				if other := colours[c]; !ok || other != "" {
					r.Errorf("%s: the colour of %s is that of %q", page.Name, a.Symbol, other)
				}
				colours[c] = a.Symbol
			}
			r.Fits(page.Name, r.p.Material(r.Head(), page, says[i%len(says)]))
			r.sheet(r.TheMaterialSheet())
			for n := range besides {
				r.BesideMaterial(0, i)
				r.BesideMaterial(1, (i+1+n*(many/besides+1))%many)
				two := r.MaterialsCompared()
				r.Fits(fmt.Sprint(two.Solids[0].Name, " beside ", two.Solids[1].Name), r.p.Solids(r.Head(), two))
			}
			r.OpenMaterial(i)
			r.Fits("asking beside "+page.Name, r.p.Families(r.Head(), r.FamiliesAsking(1)))
			r.Fits("a family beside "+page.Name, r.p.Family(r.Head(), r.FamilyAsking(0, 1), 0))
		}
	})
}

// FR-201, FR-204: the families, every page of each one's list and every page of
// each ranking.
func TestTheFamiliesFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Materials)
		families := r.TheFamilies()
		r.Fits("families", r.p.Families(r.Head(), families))
		ranked := func() {
			for _, c := range r.TheRanking().By {
				r.RankBy(c.By)
				of := r.TheRanking()
				r.EachPage(of.Title, func(page int) atlas.Drawn { return r.p.Ranked(r.Head(), of, page) })
			}
		}
		for f, tile := range families.Tiles {
			r.OpenFamily(f)
			r.EachPage(tile.Name, func(page int) atlas.Drawn { return r.p.Family(r.Head(), r.TheFamily(), page) })
			r.Rank(false)
			ranked()
		}
		r.Rank(true)
		ranked()
	})
}

// FR-103: the list of notes with a line for everything
// that can have a notebook of the longest names.
func TestTheNotesFit(t *testing.T) {
	over(t, func(r rig) {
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
			r.Fits(r.TheElement().Name+" with notes", r.p.Element(r.Head(), r.TheElement(), ""))
			jot(func() { r.NuclidesOf(z); r.OpenNuclide() })
		}
		all := r.Notes()
		for page := range 10 {
			r.Fits(fmt.Sprint("notes, page ", page), r.p.Notes(all, page))
		}
	})
}

// The font has every letter of what is said of the materials and the substances.
func TestTheFontHasTheNewLetters(t *testing.T) {
	over(t, func(r rig) {
		for _, m := range testkit.Sources().Materials {
			r.Letters(m.Name, m.Name+m.Formula+m.Words.Text())
			for _, f := range m.Figures {
				r.Letters(m.Name, f.Value+f.Unit+f.Note)
			}
		}
		for i := range r.Fluids {
			r.OpenSubstance(i)
			page := r.TheSubstance()
			r.Letters(page.Name, page.Name+page.Formula)
		}
	})
}
