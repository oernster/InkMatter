// Package fit lays the pages of everything built in and holds their words to
// their places.
package fit

import (
	"fmt"
	"slices"
	"testing"

	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/reader"
	"remarkablepro-common/ui/screens"

	"inkmatter/internal/application"
	"inkmatter/internal/domain/elements"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/paint"
	"inkmatter/testkit"
)

// rig is a painter of one layout over what is built in.
type rig struct {
	*testing.T
	*application.Desk
	p     *paint.Painter
	fonts *canvas.Fonts
	has   func(rune) bool
}

// letters holds words to the letters the font has.
func (r rig) letters(what, words string) {
	r.Helper()
	for _, l := range words {
		if !r.has(l) {
			r.Errorf("%s: the font has no %q", what, l)
		}
	}
}

// over runs a test over what is built in, in each layout, beside the others.
func over(t *testing.T, test func(rig)) { shared(t, 1, func(r rig, _ int) { test(r) }) }

// shared is over with the work of each layout cut into parts done at once.
func shared(t *testing.T, parts int, test func(r rig, part int)) {
	t.Parallel()
	for i := range 2 * parts {
		g := []layout.Geometry{layout.Landscape, layout.Portrait}[i%2]
		t.Run(fmt.Sprint(g.Layout, i/2), func(t *testing.T) {
			t.Parallel()
			fonts, err := canvas.NewFonts()
			if err != nil {
				t.Fatal(err)
			}
			d := application.Open(testkit.Sources(), &testkit.Kept{}, &commonkit.Notebooks[string]{}, &commonkit.Log{})
			test(rig{t, d, paint.New(g, fonts, screens.About{Title: "InkMatter"}), fonts, paint.Has(fonts)}, i/2)
		})
	}
}

// fits holds a page to saying all of its words with every place to tap on it
// and none over another.
func (r rig) fits(what string, d paint.Drawn) {
	r.Helper()
	r.whole(what, d)
	for i, s := range d.Spots {
		for _, o := range d.Spots[:i] {
			if s.Box.Overlaps(o.Box) {
				r.Errorf("%s: %d at %v and %d at %v overlap", what, s.Act, s.Box, o.Act, o.Box)
			}
		}
	}
}

// whole holds a page to saying all of its words with every place to tap on it. The
// frame is then drawn on again.
func (r rig) whole(what string, d paint.Drawn) {
	r.Helper()
	for _, words := range d.Cut {
		r.Errorf("%s cuts %q", what, words)
	}
	for _, s := range d.Spots {
		if s.Box.Empty() || !s.Box.In(d.Frame.Bounds()) {
			r.Errorf("%s: %v of %d leaves the frame", what, s.Box, s.Act)
		}
	}
	r.fonts.Again(d.Frame)
}

// sheet holds every page of a thing's figures to its place and the font (FR-200).
func (r rig) sheet(of application.SheetPage) {
	r.Helper()
	for _, g := range of.Groups {
		for _, row := range g.Rows {
			r.letters(of.Name, row.Label+row.Note+row.Value+row.Short)
		}
	}
	r.pages("every figure of "+of.Name, func(page int) paint.Drawn { return r.p.Sheet(r.Head(), of, page, says[page%len(says)]) })
}

// pages holds each page of a list to its place, for as long as one leads to the next.
func (r rig) pages(what string, draw func(page int) paint.Drawn) {
	r.Helper()
	for page := 0; ; page++ {
		d := draw(page)
		r.fits(fmt.Sprintf("%s, page %d", what, page+1), d)
		if !slices.ContainsFunc(d.Spots, func(s paint.Spot) bool { return s.Act == paint.Turn && s.At > page }) {
			return
		}
	}
}

// says are the words an article's page may add.
var says = []string{"", reader.SaysFetching, reader.SaysOffline, reader.SaysRefused, reader.SaysNone}

// The font has every letter of what is said.
func TestTheFontHasEveryLetter(t *testing.T) {
	over(t, func(r rig) {
		for name, p := range r.Book.Elements {
			r.letters(name, p.Text())
		}
		for name, p := range r.Book.Nuclides {
			r.letters(name, p.Text())
		}
		for _, e := range r.Table.All {
			r.OpenElement(e.Z)
			page := r.TheElement()
			r.letters(e.Name, page.Name+page.Symbol)
			for _, row := range page.Rows {
				r.letters(e.Name, row.Label+row.Note+row.Value+row.Short)
			}
		}
	})
}

// FR-020 to FR-025: the table by every property, with every element chosen.
func TestTheTableFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Elements)
		for i := range elements.Properties {
			p := elements.Property(i)
			r.Colour(p)
			r.fits(fmt.Sprint("properties at ", p), r.p.Properties(r.Choices()))
			// Every element's strip, a different ninth of them for each property.
			for z := 1 + int(p)%every; z <= elements.Count; z += every {
				r.Choose(z)
				r.fits(fmt.Sprintf("the table by %d with %d", p, z), r.p.Table(r.Head(), r.TheTable()))
			}
		}
	})
}

// every is how many elements are passed over between two drawn on a table.
const every = 9

// The strip under the table for every element with every property: its rows are
// what differ, so they are drawn on their own table once each.
func TestEveryQuestionFits(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Elements)
		for z := 1; z <= elements.Count; z++ {
			r.OpenElement(z)
			r.fits(fmt.Sprint("asking beside ", z), r.p.Table(r.Head(), r.Asking(r.CompareWith(1))))
		}
		r.Show(application.Nuclides)
		r.fits("asking whose nuclides", r.p.Table(r.Head(), r.Asking(application.PickRegion)))
	})
}

// FR-026 to FR-031: every element's page.
func TestTheElementsFit(t *testing.T) {
	over(t, func(r rig) {
		for z := 1; z <= elements.Count; z++ {
			r.OpenElement(z)
			page := r.TheElement()
			r.fits(page.Name, r.p.Element(r.Head(), page, says[z%len(says)]))
			r.Everything()
			r.sheet(r.TheElementSheet())
		}
	})
}

// FR-205 to FR-207: every nuclide's figures and what it becomes.
func TestEveryNucleusFits(t *testing.T) {
	const parts = 6
	shared(t, parts, func(r rig, part int) {
		r.Show(application.Nuclides)
		for i := part; i < len(r.Sources.Chart.All); i += parts {
			n := r.Sources.Chart.All[i]
			r.Ring(n.Z, n.N)
			r.Everything()
			page := r.TheNucleus()
			r.fits("every figure of "+page.Name, r.p.Nucleus(r.Head(), page))
			r.Becomes()
			chain := r.TheChain()
			r.letters(chain.Title, chain.Note)
			r.fits(chain.Title, r.p.Chain(r.Head(), chain))
		}
	})
}

// FR-030: every element beside the next and beside one far from it.
func TestTheComparisonsFit(t *testing.T) {
	over(t, func(r rig) {
		r.Show(application.Elements)
		for z := 1; z <= elements.Count; z++ {
			for _, other := range []int{z%elements.Count + 1, elements.Count + 1 - z} {
				r.Beside(0, z)
				r.Beside(1, other)
				r.fits(fmt.Sprint(z, " beside ", other), r.p.Compared(r.Head(), r.Compared()))
			}
		}
	})
}

// FR-039 and FR-040: the towers and the whole chart.
func TestTheTowersAndTheChartFit(t *testing.T) {
	over(t, func(r rig) {
		r.fits("front", r.p.Front(r.TheFront()))
		r.Show(application.Nuclides)
		// The buttons lie over the corner of the towers' own place.
		r.whole("towers", r.p.Towers(r.Head(), r.TheTowers()))
		r.Whole()
		r.fits("chart", r.p.Chart(r.Head(), r.TheChart()))
	})
}

// FR-050: every element's tower, all of its words beside their slabs.
func TestEveryTowerFits(t *testing.T) {
	over(t, func(r rig) {
		for z := 1; z <= elements.Count; z++ {
			r.OpenTower(z)
			page := r.TheTower()
			r.fits(page.Name+"'s tower", r.p.OneTower(r.Head(), page))
		}
	})
}

// FR-041 and FR-042: the region round every nuclide's element and all it can be
// moved to from there.
func TestTheRegionsFit(t *testing.T) {
	over(t, func(r rig) {
		seen := map[[2]int]bool{}
		for _, n := range r.Sources.Chart.All {
			r.Near(n.Z, n.N)
			at := r.Page().Nuclides
			corner := [2]int{at.LeastZ / 4, at.LeastN / 5}
			if seen[corner] {
				continue
			}
			seen[corner] = true
			r.fits(r.Region().Name, r.p.Region(r.Head(), r.Region()))
		}
	})
}

// FR-043 to FR-047: every nuclide's page.
func TestTheNuclidesFit(t *testing.T) {
	const parts = 8
	shared(t, parts, func(r rig, part int) {
		r.Show(application.Nuclides)
		for i, n := range r.Sources.Chart.All {
			if i%parts != part {
				continue
			}
			r.Near(n.Z, n.N)
			r.OpenNuclide()
			for range i % 5 {
				r.Pass(1)
			}
			page := r.TheNuclide()
			r.fits(page.Name, r.p.Nuclide(r.Head(), page, says[i%len(says)]))
		}
	})
}

// FR-006 and FR-014: the bookmarks and the search.
func TestTheListsFit(t *testing.T) {
	over(t, func(r rig) {
		r.fits("no bookmarks", r.p.Bookmarks(nil, false, true, "", 0))
		for z := 1; z <= elements.Count; z++ {
			r.OpenElement(z)
			r.Keep()
			r.Beside(1, elements.Count+1-z)
			r.Keep()
		}
		rows, keeps := r.Bookmarks()
		for page := range 3 {
			r.fits("bookmarks", r.p.Bookmarks(rows, keeps, true, application.NoteNotKept, page))
		}
		for _, typed := range []string{"", "c", "u23", "14", "carbon-14", "zzzzzzzzzzzzzzzzzzzzzzzz"} {
			found := r.Find(typed)
			for page := range min(3, 1+len(found.Rows)) {
				r.fits("find "+typed, r.p.Find(found, page))
			}
		}
	})
}
