package crystals_test

import (
	"math"
	"testing"

	"remarkablepro-common/domain/figures"
	"remarkablepro-common/domain/solid"

	"inkmatter/internal/domain/crystals"
	"inkmatter/testkit"
)

// FR-160, FR-161: each form has as many neighbours round the element counted as its
// kind of crystal has, as far off as its source's cell puts them.
func TestTheNeighbours(t *testing.T) {
	t.Parallel()
	want := map[string]solid.Around{
		"diamond": {Fewest: 4, Most: 4, Nearest: 154, Farthest: 154}, "graphite": {Fewest: 3, Most: 3, Nearest: 142, Farthest: 142},
		"quartz": {Fewest: 4, Most: 4, Nearest: 161, Farthest: 162}, "stishovite": {Fewest: 6, Most: 6, Nearest: 176, Farthest: 181},
		"calcite": {Fewest: 6, Most: 6, Nearest: 236, Farthest: 236}, "aragonite": {Fewest: 9, Most: 9, Nearest: 242, Farthest: 265},
		"alpha-iron": {Fewest: 8, Most: 8, Nearest: 248, Farthest: 248}, "gamma-iron": {Fewest: 12, Most: 12, Nearest: 258, Farthest: 258},
	}
	undrawn, seen := 0, 0
	for _, c := range testkit.Sources().Crystals.Compositions {
		for _, f := range c.Forms {
			got, ok := f.Around(c.Of)
			if ok != f.Drawn() {
				t.Errorf("%s is drawn %v and has neighbours %v", f.Name, f.Drawn(), ok)
			}
			if !ok {
				undrawn++
				if m := f.Model(); len(m.Balls)+len(m.Edges) > 0 || f.Note == "" {
					t.Errorf("%s has %d atoms and says %q", f.Name, len(m.Balls), f.Note)
				}
				continue
			}
			if m := f.Model(); len(m.Balls) == 0 || f.Metal != (len(m.Joins) == 0) {
				t.Errorf("%s has %d atoms and %d joins", f.Name, len(m.Balls), len(m.Joins))
			}
			if got.Fewest < 3 || got.Nearest > got.Farthest {
				t.Errorf("%s has %+v", f.Name, got)
			}
			got.Nearest, got.Farthest = math.Round(got.Nearest), math.Round(got.Farthest)
			if w, told := want[f.Key]; told {
				seen++
				if got != w {
					t.Errorf("%s has %+v, not %+v", f.Name, got, w)
				}
			}
		}
	}
	if undrawn != 2 || seen != len(want) {
		t.Errorf("%d forms are not drawn, %d looked at", undrawn, seen)
	}
}

func decimals(a, b, c int64) [3]figures.Decimal {
	return [3]figures.Decimal{{Digits: a}, {Digits: b}, {Digits: c}}
}

// FR-161: a cell of any shape is laid out as it is: its volume, its box and the atoms
// on its faces, which are drawn on both sides.
func TestACellOfAnyShape(t *testing.T) {
	t.Parallel()
	c := &solid.Cell{Edges: decimals(300, 400, 500), Angles: decimals(80, 95, 110), Atoms: []solid.Atom{{Element: "Fe"}, {Element: "S", At: [3]float64{.5, .5, .5}}}, Times: [3]int{1, 1, 1}}
	cos := func(degrees float64) float64 { return math.Cos(degrees * math.Pi / 180) }
	x, y, z := cos(80), cos(95), cos(110)
	if want := 300 * 400 * 500 * math.Sqrt(1-x*x-y*y-z*z+2*x*y*z); math.Abs(c.Volume()/want-1) > 1e-9 {
		t.Errorf("it holds %v, not %v", c.Volume(), want)
	}
	f := crystals.Form{Cell: c, Pairs: []solid.Pair{{A: "S", B: "Fe", Within: 360}}}
	m := f.Model()
	if len(m.Balls) != 9 || len(m.Edges) != 12 {
		t.Errorf("%d atoms and %d edges", len(m.Balls), len(m.Edges))
	}
	around, _ := f.Around("S")
	for _, j := range m.Joins {
		if a, b := m.Balls[j[0]].Element, m.Balls[j[1]].Element; a == b {
			t.Errorf("%s is joined to %s", a, b)
		}
	}
	if len(m.Joins) == 0 || around.Most < len(m.Joins) {
		t.Errorf("%d joins, %+v round it", len(m.Joins), around)
	}
	f.Metal = true
	if m := f.Model(); len(m.Joins) != 0 {
		t.Errorf("a metal has %d joins drawn", len(m.Joins))
	}
}
