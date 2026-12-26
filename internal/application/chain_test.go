package application_test

import (
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/figures"
	commonkit "remarkablepro-common/testkit"

	. "inkmatter/internal/application"
	"inkmatter/internal/domain/nuclides"
	"inkmatter/testkit"
)

// at opens a nuclide.
func at(t *testing.T, z, n int) desk {
	t.Helper()
	d := opened()
	d.Show(Nuclides)
	d.Near(z, n)
	d.OpenNuclide()
	return d
}

func chain(p ChainPage) string {
	return labels(p.Steps, func(s ChainStep) string { return s.Short + " " + s.Life + " " + s.Does })
}

// FR-205: every figure of a nuclide, with its place on the curve.
func TestTheNucleus(t *testing.T) {
	t.Parallel()
	d := at(t, 92, 146)
	d.Everything()
	page := d.TheNucleus()
	same(t, "the page", page.Name, "Uranium-238")
	same(t, "the headings", labels(page.Groups, func(g atlas.Group) string { return g.Title }), "Nucleus; How firmly it is held; How it breaks up")
	has(t, sheet(page.Groups), "Each particle: 7.5701 MeV on average", "By alpha: 4.2699 MeV let go 100%", "By spontaneous fission: splits in many ways")
	same(t, "the one on the curve", page.Of.Name, "Uranium-238")
	same(t, "iron", page.Iron.Name, "Iron-56")
	same(t, "the curve", len(page.Line) > 200, true)
	has(t, d.Head().Credit, "IAEA")

	d = at(t, 0, 1)
	same(t, "a neutron held by nothing", sheet(d.TheNucleus().Groups[1:2]) != "", true)
}

// FR-206: uranium-238 becomes lead-206 in fourteen decays.
func TestWhatANuclideBecomes(t *testing.T) {
	t.Parallel()
	d := at(t, 92, 146)
	d.Becomes()
	page := d.TheChain()
	same(t, "the title", page.Title, "What uranium-238 becomes")
	same(t, "the decays", len(page.Steps)-1, 14)
	last := page.Steps[len(page.Steps)-1]
	same(t, "the last", last.Name+" "+last.Life, "Lead Stable")
	has(t, chain(page), "lets go an alpha; ", "beta minus; ")
	has(t, page.Note, "ground states")
	has(t, d.Head().Credit, "IAEA")
	d.Keep()
	d.OpenNuclide()
	d.Everything()
	d.Keep()
	all, _ := d.Bookmarks()
	same(t, "their names", labels(all, func(l atlas.Listed) string { return l.Name }), "Uranium-238, every figure; What uranium-238 becomes")
}

// FR-207: a chain that stops short says why and a stable nuclide that it stays.
func TestWhyAChainStops(t *testing.T) {
	t.Parallel()
	ends := map[nuclides.End]bool{}
	d := opened()
	for _, n := range d.Chart.All {
		steps, end := d.Chart.Chain(n.Z, n.N)
		if ends[end] && len(steps) > 1 {
			continue
		}
		ends[end] = true
		d := at(t, n.Z, n.N)
		page := d.TheChain()
		want := map[nuclides.End]string{
			nuclides.AtStable: ".", nuclides.Splits: "splits in ways nobody can name beforehand.", nuclides.NotHeld: "is not in the source.",
			nuclides.NoWay: "The source does not give how", nuclides.Backwards: "leads back to one before it.",
		}[end]
		if !strings.Contains(page.Note, want) || len(page.Steps) != len(steps) {
			t.Errorf("%s: %d steps, %s", page.Title, len(page.Steps), page.Note)
		}
	}
	same(t, "carbon-12", at(t, 6, 6).TheChain().Note, "Carbon-12 is stable: no decay of it has been seen.")
}

// A made-up chart: a chain that comes back to where it was and an energy too small
// for the places shown.
func TestAMadeUpChain(t *testing.T) {
	t.Parallel()
	timed := nuclides.Life{Kind: nuclides.Timed, Lasts: 1, Of: nuclides.Measure{Of: figures.Decimal{Digits: 1}, Known: true}}
	one := nuclides.Nuclide{Z: 6, N: 8, Life: timed, Decays: []nuclides.Decay{{Code: "B-"}}}
	one.More[nuclides.Binding] = nuclides.Measure{Of: figures.Decimal{Digits: 1, Places: 9}, Known: true}
	from := testkit.Sources()
	from.Chart = nuclides.NewChart([]nuclides.Nuclide{one, {Z: 7, N: 7, Life: timed, Decays: []nuclides.Decay{{Code: "EC"}}}, {Z: 26, N: 30}})
	d := Open(from, &commonkit.Kept[atlas.State[Page]]{}, &commonkit.Notebooks[string]{}, nil)
	d.Near(6, 8)
	has(t, d.TheChain().Note, "Nitrogen-14 leads back to one before it.")
	has(t, sheet(d.TheNucleus().Groups), "Each particle: 0 MeV")
}

// Every nuclide of the chart has a page of figures and one of what it becomes.
func TestEveryNuclideHasItsPages(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Nuclides)
	for _, n := range d.Chart.All {
		d.Near(n.Z, n.N)
		d.OpenNuclide()
		if p := d.TheNucleus(); len(p.Groups) < 2 {
			t.Errorf("%s has %d headings", p.Name, len(p.Groups))
		}
		for _, s := range d.TheChain().Steps {
			if s.Life == "" || s.Lines[0] == "" || s.Name == "" {
				t.Errorf("a step from %s: %+v", d.TheNucleus().Name, s)
			}
		}
	}
}

// FR-200: every figure of an element stands under its heading.
func TestEveryFigureOfAnElement(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenElement(26)
	d.Everything()
	page := d.TheElementSheet()
	same(t, "the page", page.Name+", "+page.Symbol, "Iron, Fe · 26")
	same(t, "the headings", labels(page.Groups, func(g atlas.Group) string { return g.Title }), "Atom; Crystal; Weight; Heat; Strength; Electricity and magnetism; Chemistry; Name and history")
	has(t, sheet(page.Groups), "Vapour reaches: at 1,728 K 1 Pa", "Oxidation states: ")
	d.Keep()
	all, _ := d.Bookmarks()
	same(t, "its bookmark", all[0].Name, "Iron, every figure")
	d.OpenElement(118)
	has(t, sheet(d.TheElementSheet().Groups), "Oxidation states: ")
}
