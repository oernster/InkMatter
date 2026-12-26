package electromagnetism

import (
	"testing"

	"remarkablepro-common/domain/figures"
)

func whole(n, places int64) figures.Decimal {
	return figures.Decimal{Digits: n, Places: int(places)}
}

// FR-170: a metal, an insulator and what lies between; a range goes by its lower end.
func TestSorts(t *testing.T) {
	t.Parallel()
	for places, want := range map[int64]Sort{8: Metal, 5: Between, 0: Between, -7: Between, -8: Insulator, -11: Insulator} {
		c := Conductor{Resists: Range{Low: whole(1, places), High: whole(1, -20)}}
		if got := c.Sort(); got != want {
			t.Errorf("one of 10 to the %d is of sort %d, not %d", -places, got, want)
		}
	}
}

// FR-170 and FR-171: what resists least and what lasts warmest come first; those of
// one lower end go by the upper.
func TestSorted(t *testing.T) {
	t.Parallel()
	row := func(name string, low, high int64) Conductor {
		return Conductor{Named: Named{Name: name}, Resists: Range{Low: whole(low, 0), High: whole(high, 0)}}
	}
	last := func(name string, low, high int64) Magnet {
		return Magnet{Named: Named{Name: name}, Lasts: Range{Low: whole(low, 0), High: whole(high, 0)}}
	}
	in := Atlas{Conductors: []Conductor{row("c", 2, 9), row("b", 2, 3), row("a", 1, 1)}, Magnets: []Magnet{last("z", 5, 5), last("y", 7, 7), last("x", 7, 8)}}
	got, names := in.Sorted(), ""
	for _, c := range got.Conductors {
		names += c.Name
	}
	for _, m := range got.Magnets {
		names += m.Name
	}
	if names != "abcxyz" {
		t.Errorf("in the order %s", names)
	}
	if in.Conductors[0].Name != "c" {
		t.Error("what was sorted has changed")
	}
}
