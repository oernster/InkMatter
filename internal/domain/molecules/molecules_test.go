package molecules_test

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"inkmatter/internal/domain/materials"
	. "inkmatter/internal/domain/molecules"
	"inkmatter/testkit"
)

func called(t *testing.T, key string) *Molecule {
	t.Helper()
	all := testkit.Sources().Molecules.All
	i := slices.IndexFunc(all, func(m Molecule) bool { return m.Key == key })
	if i < 0 {
		t.Fatalf("there is no %s", key)
	}
	return &all[i]
}

// FR-190: at least a hundred molecules, each in one family and no family empty.
func TestTheFamilies(t *testing.T) {
	t.Parallel()
	all := testkit.Sources().Molecules
	sum := 0
	for f := Every + 1; f < Families; f++ {
		n := len(all.Of(f))
		if n == 0 {
			t.Errorf("family %d is empty", f)
		}
		sum += n
	}
	if len(all.All) < 100 || sum != len(all.All) || len(all.Of(Every)) != sum {
		t.Errorf("%d in families, %d in all", sum, len(all.All))
	}
	if got := strings.Join(called(t, "penicillin-g").Elements(), " "); got != "C H N O S" {
		t.Errorf("penicillin is of %s", got)
	}
}

// FR-191: the lengths of the joins, sort by sort.
func TestTheLengths(t *testing.T) {
	t.Parallel()
	var got []string
	for _, l := range called(t, "caffeine").Lengths() {
		got = append(got, fmt.Sprintf("%s%s%d %.0f-%.0f", l.A, l.B, l.Order, l.Least, l.Most))
	}
	if want := "CC1 143-143, CC2 137-137, CN1 137-146, CN2 132-132, CO2 123-124, CH1 108-109"; strings.Join(got, ", ") != want {
		t.Errorf("%v, not %s", got, want)
	}
	if l := called(t, "lycopene").Lengths(); l != nil {
		t.Errorf("one with no shape has %v", l)
	}
}

func apart(a, b materials.Point) float64 {
	return math.Hypot(math.Hypot(a[0]-b[0], a[1]-b[1]), a[2]-b[2])
}

// turned is whether the fourth place is on one side of the first three or the other.
func turned(p [4]materials.Point) float64 {
	var v [3]materials.Point
	for i := range v {
		for j := range v[i] {
			v[i][j] = p[i+1][j] - p[0][j]
		}
	}
	return v[0][0]*(v[1][1]*v[2][2]-v[1][2]*v[2][1]) - v[0][1]*(v[1][0]*v[2][2]-v[1][2]*v[2][0]) + v[0][2]*(v[1][0]*v[2][1]-v[1][1]*v[2][0])
}

// FR-191, FR-192: a shape is laid as it was worked out: every atom as far from every
// other and never as its mirror image, from its side too.
func TestAShapeIsOnlyTurned(t *testing.T) {
	t.Parallel()
	for i := range testkit.Sources().Molecules.All {
		m := &testkit.Sources().Molecules.All[i]
		for _, side := range []bool{false, true} {
			laid := m.Laid(side)
			if m.Lacks != Shaped {
				if len(laid.Balls) > 0 {
					t.Errorf("%s has no shape but %d balls", m.Name, len(laid.Balls))
				}
				continue
			}
			if len(laid.Balls) != len(m.Atoms) || len(laid.Joins) != len(m.Joins) || len(laid.Orders) != len(m.Joins) {
				t.Fatalf("%s has %d balls and %d joins", m.Name, len(laid.Balls), len(laid.Joins))
			}
			for a := range m.Atoms {
				b := (a + 1) % len(m.Atoms)
				if was, is := apart(m.Atoms[a].At, m.Atoms[b].At), apart(laid.Balls[a].At, laid.Balls[b].At); math.Abs(was-is) > 1e-6 {
					t.Fatalf("%s: atoms %d and %d are %v apart, not %v", m.Name, a, b, is, was)
				}
			}
			for a := range len(m.Atoms) - 3 {
				var was, is [4]materials.Point
				for n := range was {
					was[n], is[n] = m.Atoms[a+n].At, laid.Balls[a+n].At
				}
				if math.Abs(turned(was)-turned(is)) > 1e-3 {
					t.Fatalf("%s is drawn as its mirror image", m.Name)
				}
			}
		}
	}
	front, side := called(t, "caffeine").Laid(false), called(t, "caffeine").Laid(true)
	if front.Balls[0] == side.Balls[0] {
		t.Error("its side is its front")
	}
}

// FR-191: a formula leaves out no more than the hydrogens on carbon and writes the
// others beside their atoms.
func TestTheStructuralFormula(t *testing.T) {
	t.Parallel()
	sides := map[Side]int{}
	for i := range testkit.Sources().Molecules.All {
		m := &testkit.Sources().Molecules.All[i]
		of := m.Skeleton()
		if of.Whole && len(of.Corners) != len(m.Atoms) {
			t.Errorf("%s: %d corners of %d atoms", m.Name, len(of.Corners), len(m.Atoms))
		}
		written, wanted, charge := 0, 0, 0
		for _, c := range of.Corners {
			written += c.Hydrogens
			charge += c.Charge
			if c.Hydrogens > 0 {
				sides[c.Side]++
			}
			if of.Whole && c.Letter == "" || !of.Whole && c.Letter == "C" {
				t.Errorf("%s: a corner has %q", m.Name, c.Letter)
			}
		}
		for _, j := range m.Joins {
			a, b := m.Atoms[j.A].Element, m.Atoms[j.B].Element
			if !of.Whole && (a == "H" && b != "C" || b == "H" && a != "C") {
				wanted++
			}
		}
		if written != wanted || charge != 0 {
			t.Errorf("%s: %d hydrogens written of %d, charge %d", m.Name, written, wanted, charge)
		}
	}
	for _, s := range []Side{Right, Left, Over, Under} {
		if sides[s] == 0 {
			t.Errorf("no hydrogen stands on side %d", s)
		}
	}
	if of := called(t, "water").Skeleton(); !of.Whole || len(of.Joins) != 2 {
		t.Errorf("water is %+v", of)
	}
	if of := called(t, "caffeine").Skeleton(); of.Whole || len(of.Corners) != 14 || len(of.Joins) != 15 {
		t.Errorf("caffeine has %d corners and %d joins", len(of.Corners), len(of.Joins))
	}
}
