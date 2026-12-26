package nuclides

import (
	"math"
	"testing"

	"remarkablepro-common/domain/figures"
)

func timed(seconds float64) Life { return Life{Kind: Timed, Lasts: seconds} }

func share(hundredths int64) Measure {
	return Measure{Of: figures.Decimal{Digits: hundredths}, Known: true}
}

func some() *Chart {
	return NewChart([]Nuclide{
		{Z: 6, N: 8, Life: timed(5700 * Year)},
		{Z: 6, N: 7, Life: Life{Kind: Stable}, Share: share(1)},
		{Z: 6, N: 6, Life: Life{Kind: Stable}, Share: share(99)},
		{Z: 6, N: 5, Life: timed(1200)},
		{Z: 43, N: 54, Life: timed(4.2e6 * Year)},
		{Z: 43, N: 55, Life: timed(4.2e5 * Year)},
		{Z: 0, N: 1, Life: timed(600)},
	})
}

// FR-040, FR-045: a colour for each span and stable is not the same as unknown.
func TestAHalfLifeHasItsBand(t *testing.T) {
	t.Parallel()
	for i, l := range []Life{
		{Kind: Stable}, timed(2e6 * Year), timed(2 * Year), timed(2 * Day), timed(2 * Hour), timed(2 * Minute), timed(2), timed(0.5), {},
	} {
		if got := l.Band(); got != i {
			t.Errorf("life %d is in band %d", i, got)
		}
	}
	// A half-life longer than 300 ns may be of any length; one longer than two years
	// is long and one shorter than a moment short.
	for mark, want := range map[Mark][2]int{MoreThan: {UnknownBand, 2}, AtLeast: {UnknownBand, 2}, LessThan: {UnknownBand - 1, 2}, About: {UnknownBand - 1, 2}} {
		short, long := timed(3e-7), timed(2*Year)
		short.Mark, long.Mark = mark, mark
		if short.Band() != want[0] || long.Band() != want[1] {
			t.Errorf("mark %d: bands %d and %d, want %v", mark, short.Band(), long.Band(), want)
		}
	}
	if Days.Length() != Day {
		t.Error("a day is not a day long")
	}
}

// FR-047: a limit has no curve, nor what is stable or not known.
func TestOnlyAKnownHalfLifeHasACurve(t *testing.T) {
	t.Parallel()
	for _, l := range []Life{{Kind: Timed}, {Kind: ByWidth}, {Kind: Timed, Mark: About}} {
		if !l.Curved() {
			t.Errorf("%+v has no curve", l)
		}
	}
	for _, l := range []Life{{}, {Kind: Stable}, {Kind: Timed, Mark: MoreThan}, {Kind: Timed, Mark: LessThan}, {Kind: Timed, Mark: AtLeast}} {
		if l.Curved() {
			t.Errorf("%+v has a curve", l)
		}
	}
}

// FR-046.
func TestAQuarterIsLeftAfterTwoHalfLives(t *testing.T) {
	t.Parallel()
	if got := Left(2); math.Abs(got-0.25) > 1e-12 {
		t.Errorf("after two half-lives %v is left", got)
	}
}

func TestTheChartFindsItsNuclides(t *testing.T) {
	t.Parallel()
	c := some()
	if c.All[0].Z != 0 || c.MostZ != 43 || c.MostN != 55 || c.Count[StableBand] != 2 {
		t.Errorf("the chart starts at %d protons, ends at %d and %d and has %d stable", c.All[0].Z, c.MostZ, c.MostN, c.Count[StableBand])
	}
	if i, ok := c.At(6, 8); !ok || c.All[i].A() != 14 {
		t.Error("carbon-14 is not where it should be")
	}
	if _, ok := c.At(6, 20); ok {
		t.Error("carbon-26 was found")
	}
	if got := c.Of(6); len(got) != 4 || got[0].N != 5 {
		t.Errorf("carbon has %d", len(got))
	}
	if len(c.Of(44)) != 0 || len(c.Of(7)) != 0 {
		t.Error("an element with none has some")
	}
	if got := c.All[c.Nearest(7, 20)]; got.N != 8 || got.Z != 6 { // FR-042
		t.Errorf("nearest is %+v", got)
	}
}

// FR-049: carbon is shown by its commonest, technetium by what lasts longest.
func TestAnElementIsShownByItsLongestLived(t *testing.T) {
	t.Parallel()
	c := some()
	for z, n := range map[int]int{6: 6, 43: 54} {
		if got := c.All[c.Longest(z)]; got.N != n {
			t.Errorf("%d is shown by %d neutrons, want %d", z, got.N, n)
		}
	}
}

// FR-043: carbon-14 leaves nitrogen-14.
func TestADecayLeavesWhatItShould(t *testing.T) {
	t.Parallel()
	carbon := Nuclide{Z: 6, N: 8}
	if z, n, ok := carbon.Leaves(Decay{Code: "B-"}); !ok || z != 7 || n != 7 {
		t.Errorf("carbon-14 leaves %d and %d", z, n)
	}
	if _, _, ok := (Nuclide{Z: 92, N: 146}).Leaves(Decay{Code: "SF"}); ok {
		t.Error("what fission leaves was named")
	}
	if got := (Decay{Code: "B-"}).Name(); got != "beta minus" {
		t.Errorf("B- is %q", got)
	}
	if KnownWay("X") || !KnownWay("A") {
		t.Error("the codes known are not the source's")
	}
	// What leaves with the beta particle takes its share of the protons and neutrons.
	for code, w := range ways {
		if w.name == "" || w.splits && (w.z != 0 || w.n != 0) {
			t.Errorf("%s: %+v", code, w)
		}
	}
	for code, lost := range map[string]int{"B-": 0, "2B-": 0, "EC": 0, "B-N": 1, "B-7N": 7, "ECP": 1, "EC2P": 2, "B+2P": 2, "A": 4, "ECA": 4, "B-A": 4, "B+A": 4, "B-P": 1, "14C": 14, "24NE": 24, "{+22}Ne": 22, "{+25}Ne": 25, "34SI": 34, "2N": 2, "2P": 2, "IT": 0} {
		if w := ways[code]; -(w.z + w.n) != lost {
			t.Errorf("%s loses %d, want %d", code, -(w.z + w.n), lost)
		}
	}
}
