package spectra_test

import (
	"math"
	"slices"
	"testing"

	"remarkablepro-common/domain/figures"

	. "inkmatter/internal/domain/spectra"
	"inkmatter/testkit"
)

// by atomic number
const (
	hydrogen = 1
	carbon   = 6
	oxygen   = 8
	sodium   = 11
	calcium  = 20
)

func at(t *testing.T, s string) figures.Decimal {
	t.Helper()
	d, err := figures.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func written(lines []Line) (out []string) {
	for _, l := range lines {
		out = append(out, l.At.String()+l.Letter)
	}
	return out
}

// FR-140: hydrogen's red line is at 656.3 nm in air; each line is as near to the
// wavelength measured as the tenth it is given to allows.
func TestHydrogenIsWorkedOut(t *testing.T) {
	t.Parallel()
	of := testkit.Sources().Spectra.Of(hydrogen)
	if got := written(of.Lines); !slices.Equal(got, []string{"383.5", "388.9", "397.0", "410.2h", "434.1G\u2032", "486.1F", "656.3C"}) {
		t.Errorf("its lines are %q", got)
	}
	if of.By != ByFormula || Most(of.Lines) != 0 {
		t.Errorf("they are by %d with brightness %d", of.By, Most(of.Lines))
	}
	const sixth = 0.06 // of a nanometre: half of the tenth with the finer splitting
	for i, measured := range []float64{410.175, 434.047, 486.134, 656.281} {
		if got := of.Lines[i+3].At.Float(); math.Abs(got-measured) > sixth {
			t.Errorf("%v is not near %v", got, measured)
		}
	}
	// The refraction of air for yellow light is known to be about 1.000277.
	if n := Refraction(1e7 / 589); math.Abs(n-1.000277) > 1e-6 {
		t.Errorf("air slows yellow light %v times", n)
	}
}

// FR-140: a line has the pure hue nearest to it; the scale is from 380 to 750 nm.
func TestTheHueOfAWavelength(t *testing.T) {
	t.Parallel()
	for nm, want := range map[float64]Hue{200: Ultraviolet, 379.9: Ultraviolet, 380: Purple, 449.9: Purple, 450: Blue, 485: Cyan, 500: Green, 564.9: Green,
		565: Yellow, 589: Yellow, 590: Orange, 625: Red, 656.3: Red, 750: Red, 750.1: Infrared} {
		if got := HueOf(nm); got != want || got.Seen() != (nm >= Shortest && nm <= Longest) {
			t.Errorf("%v nm has hue %d, not %d", nm, got, want)
		}
	}
	last := float64(Shortest)
	for _, b := range Bands() {
		if b.From != last || HueOf(b.From) != b.Hue || b.To <= b.From {
			t.Errorf("the band of %d is from %v to %v after %v", b.Hue, b.From, b.To, last)
		}
		last = b.To
	}
	if last != Longest || len(Bands()) != int(Hues)-2 {
		t.Errorf("%d bands end at %v", len(Bands()), last)
	}
}

// FR-141: calcium's lines called H and K, its lines out of sight and how strong
// each is drawn.
func TestTheLinesOfAnElement(t *testing.T) {
	t.Parallel()
	a := testkit.Sources().Spectra
	of := a.Of(calcium)
	seen := of.Visible()
	if got := written(Brightest(seen, 3)); !slices.Equal(got, []string{"393.366K", "396.847H", "422.673"}) {
		t.Errorf("its brightest are %q", got)
	}
	if len(of.Lines) <= len(seen) || of.By != ByArc {
		t.Errorf("%d of %d are seen, by %d", len(seen), len(of.Lines), of.By)
	}
	for _, l := range seen {
		if nm := l.At.Float(); nm < Shortest || nm > Longest {
			t.Errorf("%v is taken as seen", l.At)
		}
	}
	edge := Spectrum{Lines: []Line{{At: at(t, "379.99")}, {At: at(t, "380")}, {At: at(t, "750.0")}, {At: at(t, "750.01")}}}
	if got := written(edge.Visible()); !slices.Equal(got, []string{"380", "750.0"}) {
		t.Errorf("at the edges %q are seen", got)
	}
	const most = 42000
	for bright, want := range map[int]float64{most: 1, most / 10: 1 - 1.0/3, most / 1000: 0, 1: 0} {
		if got := Strength(Line{Brightness: bright}, most); math.Abs(got-want) > 1e-9 {
			t.Errorf("%d of %d shows at %v, not %v", bright, most, got, want)
		}
	}
	if got := Strength(Line{}, most); got <= 0 || got > 0.1 {
		t.Errorf("a brightness not known shows at %v", got)
	}
	if s := a.Of(oxygen); len(s.Lines) != 0 || s.Z != oxygen || s.By != Unheld {
		t.Errorf("oxygen has %+v", s)
	}
	if n := len(a.Elements()); n != 76 || slices.Contains(a.Elements(), oxygen) {
		t.Errorf("%d elements have lines", n)
	}
	if got := len(a.Of(carbon).Visible()); got != 0 {
		t.Errorf("%d of carbon's are seen", got)
	}
}

// FR-143 and FR-144: what is near a wavelength, the nearest first.
func TestMatchingAWavelength(t *testing.T) {
	t.Parallel()
	a := testkit.Sources().Spectra
	near := a.Near(at(t, "589.0"))
	if len(near) == 0 || near[0].Z != sodium || near[0].Line.At.String() != "588.995" || near[0].Off.String() != at(t, "588.995").Less(at(t, "589.0")).String() {
		t.Fatalf("589.0 nm is near %+v", near)
	}
	last := 0.0
	seen := map[int]bool{}
	for _, m := range near {
		off := math.Abs(m.Off.Float())
		if off < last || off > Within || seen[m.Z] {
			t.Errorf("%+v is out of place", m)
		}
		last, seen[m.Z] = off, true
	}
	for typed, z := range map[string]int{"1150": 57, "1": 0, "0": 0} {
		if n := a.Near(at(t, typed)); len(n) != 0 {
			t.Errorf("%s nm is near %v", typed, n)
		}
		if m := a.Nearest(at(t, typed)); z != 0 && m.Z != z || len(a.Of(m.Z).Lines) == 0 {
			t.Errorf("nearest to %s nm is one of %d", typed, m.Z)
		}
	}
}

// A letter goes to the line nearest to it, never to one far off or to an element
// with no lines.
func TestTheLettersOfTheSun(t *testing.T) {
	t.Parallel()
	of := []Spectrum{{Z: calcium, Lines: []Line{{At: at(t, "393.3")}, {At: at(t, "393.366")}, {At: at(t, "396.7")}}}, {Z: carbon}}
	a := New(of, []Name{{"K", calcium, at(t, "393.368")}, {"H", calcium, at(t, "396.847")}, {"x", carbon, at(t, "400")}, {"y", oxygen, at(t, "400")}}, testkit.Sources().Spectra.Words)
	if got := written(a.Of(calcium).Lines); !slices.Equal(got, []string{"393.3", "393.366K", "396.7"}) {
		t.Errorf("the letters are at %q", got)
	}
	if of[0].Lines[1].Letter != "" {
		t.Error("the lines given were changed")
	}
	if m := a.Near(at(t, "393.3")); len(m) != 1 || m[0].Off.Float() != 0 {
		t.Errorf("near a line itself is %+v", m)
	}
}
