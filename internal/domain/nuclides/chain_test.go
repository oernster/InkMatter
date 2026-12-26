package nuclides

import (
	"testing"

	"remarkablepro-common/domain/figures"
)

func decays(z, n int, ways ...Decay) Nuclide {
	return Nuclide{Z: z, N: n, Life: timed(1), Decays: ways}
}

func by(code string, hundredths int64) Decay { return Decay{Code: code, Share: share(hundredths)} }

func still(z, n int) Nuclide { return Nuclide{Z: z, N: n, Life: Life{Kind: Stable}} }

// FR-206, FR-207: a chain goes by the likeliest way to a stable nuclide or says
// why it stops before one.
func TestAChain(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		of     []Nuclide
		steps  int
		end    End
		others int
		unsure bool
	}{
		"to a stable one":         {of: []Nuclide{decays(6, 8, by("A", 30), by("B-", 70), Decay{Code: "P"}), still(7, 7)}, steps: 2, end: AtStable, others: 1},
		"stable itself":           {of: []Nuclide{still(6, 8)}, steps: 1, end: AtStable},
		"no share known":          {of: []Nuclide{decays(6, 8, Decay{Code: "B-"}, Decay{Code: "A"}), still(7, 7)}, steps: 2, end: AtStable, unsure: true},
		"only a change of state":  {of: []Nuclide{decays(6, 8, by("IT", 100))}, steps: 1, end: NoWay},
		"no way":                  {of: []Nuclide{decays(6, 8)}, steps: 1, end: NoWay},
		"one that splits":         {of: []Nuclide{decays(6, 8, by("SF", 100))}, steps: 1, end: Splits},
		"one not in the source":   {of: []Nuclide{decays(6, 8, by("B-", 100))}, steps: 1, end: NotHeld},
		"one that comes back":     {of: []Nuclide{decays(6, 8, by("B-", 100)), decays(7, 7, by("EC", 100))}, steps: 2, end: Backwards},
		"none of it in the chart": {of: []Nuclide{still(1, 1)}, end: NotHeld},
	} {
		steps, end := NewChart(c.of).Chain(6, 8)
		if len(steps) != c.steps || end != c.end {
			t.Errorf("%s: %d steps to end %d", name, len(steps), end)
			continue
		}
		if c.steps > 0 && (len(steps[0].Others) != c.others || steps[0].Unsure != c.unsure) {
			t.Errorf("%s: %+v", name, steps[0])
		}
	}
}

// Each code of a decay is of the sort its step is coloured by.
func TestASortOfDecay(t *testing.T) {
	t.Parallel()
	for code, want := range map[string]Sort{"A": Alpha, "B-": BetaMinus, "EC": Capture, "B+": Capture, "EC+B+": Capture, "SF": Another} {
		if got := (Decay{Code: code}).Sort(); got != want {
			t.Errorf("%s is of sort %d", code, got)
		}
	}
}

func held(z, n int, energy int64, guessed bool) Nuclide {
	one := still(z, n)
	one.More[Binding] = Measure{Of: figures.Decimal{Digits: energy}, Known: true, Guessed: guessed}
	return one
}

// FR-205: the curve goes through the nuclide held firmest of each number, never
// through one that is estimated.
func TestTheFirmest(t *testing.T) {
	t.Parallel()
	all := NewChart([]Nuclide{held(3, 3, 5, false), held(2, 1, 2, false), held(1, 2, 3, false), held(2, 4, 9, true), still(1, 0)}).Firmest()
	if len(all) != 2 || all[0].Z != 1 || all[1].Z != 3 {
		t.Errorf("the firmest are %+v", all)
	}
}

// FR-205: a decay has its energy where the source gives it.
func TestWhatADecayLetsGo(t *testing.T) {
	t.Parallel()
	one := still(6, 8)
	one.More[ByBeta] = share(156)
	if m, ok := one.LetsGo(by("B-", 100)); !ok || m.Of.Digits != 156 {
		t.Errorf("beta minus lets go %+v", m)
	}
	for _, code := range []string{"A", "SF"} {
		if _, ok := one.LetsGo(by(code, 100)); ok {
			t.Errorf("%s lets something go", code)
		}
	}
}
