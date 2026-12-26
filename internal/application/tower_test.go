package application_test

import (
	"testing"

	. "inkmatter/internal/application"
	"inkmatter/internal/domain/nuclides"
)

// FR-050: carbon's tower with every nuclide on it, the way to it and from it.
func TestOneTower(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Nuclides)
	d.OpenTower(26)
	d.OpenTower(6)
	c := d.TheTower()
	same(t, "its head", c.Name+", "+c.Said+", "+c.Place, "Carbon, 14 nuclides, 2 stable, 6 of 118")
	same(t, "how it is written in a sentence", c.Lower+" "+c.Symbol, "carbon C")
	same(t, "the lightest", c.Slabs[0].Name, "C-8")
	same(t, "the heaviest", c.Slabs[13].Name, "C-22")
	same(t, "a half-life", c.Slabs[6].Name+" "+c.Slabs[6].Life, "C-14 5,700 y")
	same(t, "its key", c.Counts[nuclides.StableBand], 2)
	same(t, "another page leads to it", d.Inner(), true)
	same(t, "on the chart", func() string { d.OnChart(); return d.Region().Name }(), "Carbon-12")

	d.Ring(6, 8)
	d.OpenNuclide()
	same(t, "the way back", d.TheNuclide().Tower[0]+"; "+d.TheNuclide().Tower[1], "Carbon's tower: 7 of 14; Its tower: 7 of 14")
	d.OpenTower(6)
	d.OnChart()
	same(t, "the nuclide chosen in it stays", d.Region().Name, "Carbon-14")

	d.OpenTower(6)
	d.Move(1)
	same(t, "the next element", d.TheTower().Name, "Nitrogen")
	d.OpenTower(1)
	d.Move(-1)
	h := d.TheTower()
	if h.Name != "Hydrogen" || h.Earlier || !h.Later {
		t.Errorf("before hydrogen: %s, %v and %v", h.Name, h.Earlier, h.Later)
	}
	d.OpenTower(118)
	o := d.TheTower()
	same(t, "the last", o.Said, "1 nuclide, none stable")
	same(t, "nothing after it", o.Later, false)
}

// FR-039 and FR-041: an element asked for on the towers opens its tower, on the
// chart its region.
func TestWhoseNuclides(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Nuclides)
	d.Whose(50)
	same(t, "from the towers", d.Page().Nuclides.View, OneTower)
	d.Whole()
	d.Whose(50)
	same(t, "from the chart", d.Page().Nuclides.View, Closer)
}

// FR-006: a tower can be kept; one of no element cannot be shown.
func TestATowerIsKept(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenTower(6)
	d.Keep()
	after := opened(d.kept.State.Bookmarks...)
	rows, _ := after.Bookmarks()
	same(t, "its name", rows[0].Name, "Carbon's tower")
	after.Return(0)
	same(t, "the tower", after.TheTower().Name, "Carbon")
	none := opened(Page{Subject: Nuclides, Nuclides: NuclidesAt{Z: 0, N: 1, View: OneTower}})
	none.Return(0)
	same(t, "the neutron's", none.Page().Nuclides.View, Towers)
}
