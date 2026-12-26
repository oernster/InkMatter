package application

import (
	"fmt"

	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/nuclides"
)

// Run is so many slabs of a tower one after another with one colour.
type Run struct{ Band, Many int }

// Tower is an element's nuclides stood on it, the lightest first (FR-039).
type Tower struct {
	Z      int
	Symbol string
	Runs   []Run
}

func towersOf(from Sources) (out []Tower) {
	for _, e := range from.Table.All {
		t := Tower{Z: e.Z, Symbol: e.Symbol}
		for _, n := range from.Chart.Of(e.Z) {
			band := n.Life.Band()
			if last := len(t.Runs) - 1; last >= 0 && t.Runs[last].Band == band {
				t.Runs[last].Many++
			} else {
				t.Runs = append(t.Runs, Run{band, 1})
			}
		}
		out = append(out, t)
	}
	return out
}

// TowersPage is the periodic table with a tower on each element; Counts are how
// many slabs have each colour.
type TowersPage struct {
	Towers []Tower
	Total  int
	Counts [nuclides.BandCount]int
}

// TheTowers is the page Nuclides opens on.
func (d *Desk) TheTowers() TowersPage {
	page := TowersPage{Towers: d.towers}
	for _, t := range d.towers {
		for _, r := range t.Runs {
			page.Counts[r.Band] += r.Many
			page.Total += r.Many
		}
	}
	return page
}

// OneTowerPage is an element's tower on its own (FR-050): Slabs are its nuclides,
// the lightest first, Lower its name in a sentence and Place where it is among the
// elements.
type OneTowerPage struct {
	Z                         int
	Name, Lower, Symbol, Said string
	Place                     string
	Slabs                     []Small
	Counts                    [nuclides.BandCount]int
	Earlier, Later            bool
}

// OpenTower shows an element's tower. The nuclide chosen stays when it is of the
// element; else it is the one the element is shown by.
func (d *Desk) OpenTower(z int) {
	if d.page.Nuclides.Z != z {
		d.choose(d.Chart.All[d.Chart.Longest(z)])
	}
	d.page.Subject, d.page.Nuclides.View = Nuclides, OneTower
}

// Whose answers the question whose nuclides to show: from the towers with the
// element's own, else with its place on the chart.
func (d *Desk) Whose(z int) {
	if d.page.Nuclides.View == Towers {
		d.OpenTower(z)
	} else {
		d.NuclidesOf(z)
	}
}

// TheTower is the tower of the element whose nuclide is chosen.
func (d *Desk) TheTower() OneTowerPage {
	e := d.Table.Of(d.page.Nuclides.Z)
	page := OneTowerPage{
		Z: e.Z, Name: e.Name, Lower: e.Lower(), Symbol: e.Symbol, Place: fmt.Sprintf("%d of %d", e.Z, elements.Count),
		Earlier: d.Table.Has(e.Z - 1), Later: d.Table.Has(e.Z + 1),
	}
	for _, n := range d.Chart.Of(e.Z) {
		one := d.small(n)
		page.Slabs = append(page.Slabs, one)
		page.Counts[one.Band]++
	}
	stable := "none"
	if n := page.Counts[nuclides.StableBand]; n > 0 {
		stable = fmt.Sprint(n)
	}
	page.Said = plural(len(page.Slabs), "nuclide") + ", " + stable + " stable"
	return page
}

// toTower are the words on the way from a nuclide back to its element's tower, at
// length and in short.
func (d *Desk) toTower(z, i, of int) []string {
	place := fmt.Sprintf(" tower: %d of %d", i+1, of)
	return []string{d.Table.Of(z).Name + "'s" + place, "Its" + place}
}
