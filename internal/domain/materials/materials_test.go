package materials_test

import (
	"math"
	"testing"

	"inkmatter/internal/domain/materials"
	"inkmatter/testkit"
)

func apart(a, b materials.Point) float64 {
	return math.Hypot(math.Hypot(a[0]-b[0], a[1]-b[1]), a[2]-b[2])
}

// FR-080: each structure has as many atoms as its cells hold and joins as many
// neighbours as its kind has, at the distance that follows from its edges.
func TestTheStructures(t *testing.T) {
	t.Parallel()
	const metal = 0
	for i, want := range []struct {
		balls, edges int
		most         int // joins of one atom
		length       float64
	}{
		{18, 12, 4, 154.46}, {75, 12, 3, 142.11}, {0, 0, 3, 142}, {60, 0, 3, 140},
		{18, 12, 4, 235.17}, {18, 12, 4, 244.99}, {18, 12, 4, 244.79}, {0, 12, 4, 0},
		{14, 12, metal, 0}, {14, 12, metal, 0}, {9, 12, metal, 0}, {22, 12, metal, 0},
		{27, 12, 6, 282.01}, {27, 12, 6, 210.6}, {0, 12, 4, 0}, {0, 12, 4, 0},
	} {
		m := testkit.Sources().Materials[i]
		model := m.Structure.Model()
		if want.balls > 0 && len(model.Balls) != want.balls || len(model.Edges) != want.edges {
			t.Errorf("%s has %d atoms and %d edges", m.Name, len(model.Balls), len(model.Edges))
		}
		joins, short := map[int]int{}, math.Inf(1)
		for _, j := range model.Joins {
			joins[j[0]]++
			joins[j[1]]++
			short = min(short, apart(model.Balls[j[0]].At, model.Balls[j[1]].At))
		}
		most := 0
		for _, n := range joins {
			most = max(most, n)
		}
		if most != want.most {
			t.Errorf("%s joins an atom to %d others, not %d", m.Name, most, want.most)
		}
		if want.length > 0 && math.Abs(short-want.length) > .1 {
			t.Errorf("%s joins atoms %.2f pm apart, not %.2f", m.Name, short, want.length)
		}
	}
}

// FR-203: a cell with one edge of another length is drawn so. A material whose
// atoms were not checked has nothing drawn.
func TestATetragonalCellAndNone(t *testing.T) {
	t.Parallel()
	tetragonal, undrawn := 0, 0
	for _, m := range testkit.Sources().Materials {
		s := m.Structure
		model := s.Model()
		switch s.Shape {
		case materials.Undrawn:
			undrawn++
			if len(model.Balls)+len(model.Edges)+len(model.Joins) != 0 {
				t.Errorf("%s is drawn", m.Name)
			}
		case materials.Tetragonal:
			tetragonal++
			var far materials.Point
			for _, edge := range model.Edges {
				for i := range far {
					far[i] = max(far[i], edge[0][i], edge[1][i])
				}
			}
			a, c := s.A.Float(), s.C.Float()
			if want := (materials.Point{a, a, c}); a == c || apart(far, want) > .01 {
				t.Errorf("%s reaches %v, not %v", m.Name, far, want)
			}
		}
	}
	if tetragonal == 0 || undrawn == 0 {
		t.Errorf("%d tetragonal, %d undrawn", tetragonal, undrawn)
	}
}

// The three cells read from the open database fill their space: every silicon of
// quartz has four oxygens at about 161 pm, an oxygen of ice four others at about
// 276 and gallium four nitrogens at about 194.
func TestTheCrystalsReadFromFiles(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]struct {
		of, by       string
		from, to     float64
		atoms, joins int
	}{
		"Quartz": {"Si", "O", 159, 163, 9, 4}, "Ice": {"O", "O", 274, 277, 4, 4}, "Gallium nitride": {"Ga", "N", 192, 196, 4, 4},
	} {
		for _, m := range testkit.Sources().Materials {
			if m.Name != name {
				continue
			}
			if len(m.Structure.Atoms) != want.atoms {
				t.Errorf("%s has %d atoms to a cell", name, len(m.Structure.Atoms))
			}
			m.Structure.Times = [3]int{3, 3, 3}
			balls := m.Structure.Model().Balls
			full := 0
			for _, a := range balls {
				n := 0
				for _, b := range balls {
					if d := apart(a.At, b.At); a.Element == want.of && b.Element == want.by && d > want.from && d < want.to {
						n++
					}
				}
				if n > want.joins {
					t.Fatalf("%s: an atom has %d neighbours", name, n)
				}
				if n == want.joins {
					full++
				}
			}
			if full < 20 {
				t.Errorf("%s: only %d atoms have all their neighbours", name, full)
			}
		}
	}
}
