package application_test

import (
	"slices"
	"strings"
	"testing"

	. "inkmatter/internal/application"
	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/spectra"
)

// by atomic number
const (
	litHydrogen = 1
	litHelium   = 2
	litCarbon   = 6
	litOxygen   = 8
	litFluorine = 9
	litNeon     = 10
	litSodium   = 11
	litCalcium  = 20
)

func spectraOpened() desk {
	d := opened()
	d.Show(Spectra)
	return d
}

func typeWave(d desk, typed string) {
	d.ClearWave()
	for _, l := range typed {
		d.TypeWave(string(l), false)
	}
}

// FR-140: twelve strips to a page in either order, each element on one of them.
func TestTheListOfSpectra(t *testing.T) {
	t.Parallel()
	d := spectraOpened()
	same(t, "what the page is", d.Head().Kind, "Measured")
	same(t, "an article about all", d.Article(), "")
	for _, byName := range []bool{false, true} {
		var seen []string
		first := d.TheSpectra(0)
		same(t, "pages", first.Pages, 10)
		same(t, "the order", first.ByName, byName)
		for i := range first.Pages {
			for _, r := range d.TheSpectra(i).Rows {
				seen = append(seen, r.Name)
				same(t, r.Name+"'s lines", r.Held, len(d.Sources.Spectra.Of(r.Z).Lines) > 0)
			}
		}
		same(t, "elements", len(seen), elements.Count)
		same(t, "by name", slices.IsSorted(seen), byName)
		d.SortSpectra()
	}
	of := d.TheSpectra(0).Rows
	same(t, "hydrogen's strip", len(of[litHydrogen-1].Of), 7)
	same(t, "carbon's strip", len(of[litCarbon-1].Of), 0)
	same(t, "oxygen's lines", of[litOxygen-1].Held, false)
	red := of[litHydrogen-1].Of[6]
	if red.Hue != spectra.Red || red.Across < 0.746 || red.Across > 0.747 { // (656.3 - 380) / 370
		t.Errorf("hydrogen's red line is %+v", red)
	}
	last := 0.0
	for _, l := range of[litHelium-1].Of {
		if l.Strength < last || l.Strength > 1 {
			t.Errorf("%+v is drawn after one of strength %v", l, last)
		}
		last = l.Strength
	}
	same(t, "the brightest", last, 1)
	same(t, "a page past the last", d.TheSpectra(99).Page, 9)
	d.OpenSpectrum(litCalcium)
	d.First()
	same(t, "the page with the element last seen", d.TheSpectra(-1).Page, 1)
	d.Show(Front)
	same(t, "strips on the tile", len(d.TheFront().Spectra.Strips), 3)
}

// FR-141: calcium's H and K, its brightness on tenfold steps and its place.
func TestOneSpectrum(t *testing.T) {
	t.Parallel()
	const rows = 10
	d := spectraOpened()
	d.OpenSpectrum(litCalcium)
	p := d.TheSpectrum(rows)
	same(t, "its name", p.Name+", "+p.Symbol, "Calcium, Ca · 20")
	same(t, "its place", p.Place, "20 of 118")
	same(t, "lines in figures", len(p.Lines), rows)
	same(t, "K", p.Lines[0], StatedLine{At: "393.366 nm", Note: "K in the Sun", Value: "42,000", Hue: spectra.Purple})
	same(t, "H", p.Lines[1], StatedLine{At: "396.847 nm", Note: "H in the Sun", Value: "22,000", Hue: spectra.Purple})
	same(t, "tenfold steps", p.Steps, 5)
	for _, b := range p.Bars {
		if b.Up < 0 || b.Up > 1 || b.Across < 0 || b.Across > 1 {
			t.Errorf("%+v leaves the chart", b)
		}
	}
	same(t, "FR-142: a line missing", strings.HasSuffix(p.Note, "One missing here is not one that calcium lacks."), true)
	same(t, "FR-142: on one line", strings.HasSuffix(p.Short, "One missing here is not one that calcium lacks."), true)
	same(t, "its article", d.Article(), "Calcium")
	same(t, "whose lines", strings.Contains(d.Head().Credit, "NBS Monograph 145"), true)
	d.Move(1)
	same(t, "the next", d.TheSpectrum(rows).Name, "Scandium")
	d.SortSpectra()
	d.Move(1)
	same(t, "the next by name", d.TheSpectrum(rows).Name, "Seaborgium")
	d.OpenSpectrum(litHydrogen)
	d.SortSpectra()
	d.Move(-1)
	same(t, "before the first", d.TheSpectrum(rows).Name, "Hydrogen")
	same(t, "nothing before it", d.TheSpectrum(rows).Earlier, false)
	same(t, "what hydrogen's are", d.Head().Kind, "Worked out")
}

// What a page says where a source tells less.
func TestSpectraWithLessTold(t *testing.T) {
	t.Parallel()
	const rows = 10
	d := spectraOpened()
	for z, want := range map[int][2]string{
		litHydrogen: {"Its visible lines", "No brightness is given, so all are drawn alike."},
		litNeon:     {"The first 10 of its 148 visible lines", "No brightness is given, so all are drawn alike."},
		litCarbon:   {"The brightest held, none visible", "None of the lines held can be seen, so none is drawn."},
		litHelium:   {"Its brightest visible lines", "taller is brighter: each grey line is ten times the one under it"},
	} {
		d.OpenSpectrum(z)
		p := d.TheSpectrum(rows)
		same(t, p.Name+"'s heading", p.Title, want[0])
		same(t, p.Name+"'s chart", p.Scale, want[1])
		same(t, p.Name+" has a note", p.Note != "" && p.Short != "" && p.None == "", true)
	}
	for z, why := range map[int]string{litOxygen: "may not be passed on", litFluorine: "do not have it"} {
		d.OpenSpectrum(z)
		p := d.TheSpectrum(rows)
		same(t, "why there are none", strings.Contains(p.None, why), true)
		same(t, "none in figures", len(p.Lines), 0)
		same(t, "a credit", d.Head().Credit, "")
		same(t, "a word for what it is", d.Head().Kind, "")
		same(t, "a notebook of none", d.NotesLabel() != "", false)
	}
}

// FR-141: every line held is on one page, those out of sight with them; a colour
// leads to where it starts. A brightness not read twice alike is not known.
func TestEveryLine(t *testing.T) {
	t.Parallel()
	d := spectraOpened()
	for _, z := range d.Sources.Spectra.Elements() {
		d.OpenSpectrum(z)
		d.EveryLineOf()
		var all []StatedLine
		first := d.TheLines(0)
		for i := range first.Pages {
			all = append(all, d.TheLines(i).Lines...)
		}
		held := d.Sources.Spectra.Of(z).Lines
		same(t, first.Name, len(all), len(held))
		for i, l := range all {
			if l.At != held[i].At.String() || l.Value == "0" || held[i].Brightness == 0 && l.Value != "" && l.Value != "not known" {
				t.Errorf("%s: %+v is stated of %+v", first.Name, l, held[i])
			}
		}
		for _, h := range first.Hues {
			on := d.TheLines(h.Page)
			if !slices.ContainsFunc(on.Lines, func(l StatedLine) bool { return l.Hue == h.Hue }) {
				t.Errorf("%s: no %s on page %d", first.Name, h.Name, h.Page)
			}
			if h.Page > 0 && slices.ContainsFunc(d.TheLines(h.Page-1).Lines, func(l StatedLine) bool { return l.Hue == h.Hue }) {
				t.Errorf("%s: %s starts before page %d", first.Name, h.Name, h.Page)
			}
		}
	}
	d.OpenSpectrum(litCalcium)
	d.EveryLineOf()
	p := d.TheLines(0)
	same(t, "the first", p.Lines[0].Hue, spectra.Ultraviolet)
	same(t, "the page is on it", p.Hues[0].On, true)
	same(t, "its unit", strings.HasSuffix(p.Under, " nm in air; brightness in a copper arc; a letter is its name in the Sun"), true)
	d.OpenSpectrum(litNeon)
	same(t, "none for neon", strings.HasSuffix(d.TheLines(0).Under, " lines, nm in air"), true)
}

// FR-143: 589.0 nm lists sodium. FR-144: where nothing is near, the nearest is named.
func TestMatchingALine(t *testing.T) {
	t.Parallel()
	d := spectraOpened()
	d.MatchALine()
	same(t, "nothing typed", d.TheMatches(0).Says, "Type one to see whose line it may be.")
	same(t, "its name", d.Head().Kind, "Measured")
	typeWave(d, "589.0")
	p := d.TheMatches(0)
	same(t, "what is typed", p.Typed, "589.0")
	same(t, "how many", p.Says, "20 elements have a line within 0.5 nm")
	same(t, "sodium", p.Rows[0], MatchRow{Z: litSodium, Name: "Sodium", At: "588.995 nm, brightness 20,000", Off: "0.005 nm shorter", Hue: spectra.Yellow})
	same(t, "a longer one", strings.HasSuffix(p.Rows[1].Off, " nm longer"), true)
	n := 0
	for i := range p.Pages {
		n += len(d.TheMatches(i).Rows)
	}
	same(t, "over the pages", n, 20)
	typeWave(d, "588.995")
	same(t, "just a line", d.TheMatches(0).Rows[0].Off, "just this")
	typeWave(d, "862.4")
	same(t, "one alone", d.TheMatches(0).Says, "One element has a line within 0.5 nm")
	typeWave(d, "1150")
	p = d.TheMatches(0)
	same(t, "none", p.None, "No line is held within 0.5 nm of 1150 nm. The nearest is one of lanthanum.")
	same(t, "the nearest", len(p.Rows), 1)
	same(t, "how far", p.Rows[0].Off, "162.527 nm shorter")

	d.TypeWave("", true)
	same(t, "a letter off", d.Page().Spectra.Typed, "115")
	typeWave(d, "5.8.9x1234567")
	same(t, "only what a wavelength has", d.Page().Spectra.Typed, "5.8912345")
}

// FR-011, FR-013 to FR-015: pages of spectra are kept, found and written about.
func TestSpectraAreKeptAndFound(t *testing.T) {
	t.Parallel()
	bad := opened(Page{Subject: Spectra, Spectra: SpectraAt{View: 9, Of: 200, Typed: "12a"}}, Page{Subject: Spectra, Spectra: SpectraAt{View: -1, Of: -4, Typed: "1234567890"}})
	for i := range 2 {
		bad.Return(i)
		same(t, "a place that is none", bad.Page().Spectra, SpectraAt{Of: 1})
	}
	d := spectraOpened()
	names := []string{SpectraTitle}
	d.Keep()
	d.OpenSpectrum(litCalcium)
	names = append(names, "Calcium's lines")
	d.Keep()
	same(t, "a notebook", d.NotesLabel() != "", true)
	d.EveryLineOf()
	names = append(names, "Every line of calcium")
	d.Keep()
	d.MatchALine()
	names = append(names, MatchTitle)
	d.Keep()
	typeWave(d, "589")
	names = append(names, "Lines near 589 nm")
	d.Keep()
	rowsKept, _ := d.Bookmarks()
	var kept []string
	for _, r := range rowsKept {
		kept = append(kept, r.Name)
	}
	slices.Sort(kept)
	slices.Sort(names)
	if !slices.Equal(kept, names) {
		t.Errorf("kept are %q", kept)
	}
	found := d.Find("calcium's lines").Rows
	if len(found) != 1 || found[0].Name != "Calcium's lines" {
		t.Fatalf("found are %+v", found)
	}
	d.Look(found[0].At)
	same(t, "the page found", d.Page().Spectra, SpectraAt{View: OneSpectrum, Of: litCalcium})
}
