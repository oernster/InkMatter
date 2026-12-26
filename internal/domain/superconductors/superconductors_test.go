package superconductors

import (
	"math"
	"slices"
	"testing"

	"remarkablepro-common/domain/figures"
)

func kelvin(tenths int64) figures.Decimal { return figures.Decimal{Digits: tenths, Places: 1} }

// tin is a made superconductor that loses its resistance at 10 K and bears 8 T.
func tin() One {
	return One{Name: "Tin", Family: Other, Low: kelvin(100), High: kelvin(100),
		Reports: []Report{{Year: 0, Kelvin: kelvin(90)}, {Year: 1970, Kelvin: kelvin(100)}, {Year: 1960, Kelvin: kelvin(105)}, {Year: 1980, Kelvin: kelvin(110)}},
		Fields:  []figures.Decimal{{Digits: 7}, {Digits: 8}, {Digits: 9}}}
}

// FR-124: the middle report, the year of the first and the field by temperature.
func TestOneSuperconductor(t *testing.T) {
	t.Parallel()
	o := tin()
	if m, ok := o.Middle(); !ok || m.Kelvin != kelvin(100) {
		t.Errorf("the middle of four is %v", m)
	}
	if o.First() != 1960 {
		t.Errorf("first reported in %d", o.First())
	}
	for at, want := range map[float64]float64{0: 8, 5: 6, 10: 0, 12: 0} {
		if got := o.Bears(at); math.Abs(got-want) > 1e-9 {
			t.Errorf("at %v K it bears %v T, not %v", at, got, want)
		}
	}
	none := One{Fields: o.Fields}
	if _, ok := none.Middle(); ok || none.First() != 0 || none.Bears(0) != 0 {
		t.Error("one without a report has some")
	}
}

// FR-120 and FR-123: the warmest first; what is over its family's highest
// demonstrated temperature is left out and counted, a claim withdrawn raising none.
func TestTheAtlas(t *testing.T) {
	t.Parallel()
	a := Atlas{
		All: []One{tin(), {Name: "Claim", Family: Hydride, High: kelvin(2940), Retracted: 2023}, {Name: "Hydride", Family: Hydride, Low: kelvin(2000), High: kelvin(2500)}},
		Years: []Year{
			{Year: 1949, Family: Other, Kelvin: []float64{4}}, {Year: 1950, Family: Other, Kelvin: []float64{4, 10, 11}},
			{Year: 2020, Family: Hydride, Kelvin: []float64{250, 251}},
		},
	}
	if got := a.Order(func(*One) bool { return true }); !slices.Equal(got, []int{1, 2, 0}) {
		t.Errorf("in the order %v", got)
	}
	if got := a.Order(func(o *One) bool { return o.Family == Other }); !slices.Equal(got, []int{0}) {
		t.Errorf("the others are %v", got)
	}
	if a.Top(Hydride) != 250 || a.Top(Iron) != 0 {
		t.Errorf("the tops are %v and %v", a.Top(Hydride), a.Top(Iron))
	}
	dots, over, before := a.Dots(1950)
	if want := []Dot{{1950, Other, 4}, {1950, Other, 10}, {2020, Hydride, 250}}; !slices.Equal(dots, want) || over != 2 || before != 1 {
		t.Errorf("%v stand, %d are over and %d before", dots, over, before)
	}
	if a.Many() != len(dots)+over+before {
		t.Errorf("%d in all", a.Many())
	}
}
