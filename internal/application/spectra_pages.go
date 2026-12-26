package application

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/figures"

	"inkmatter/internal/domain/spectra"
)

// What the pages of spectra say.
const (
	SpectraTitle = "The light each element gives"
	SpectraAir   = "wavelengths in air"
	MatchTitle   = "Match a line"
	NoLines      = "no lines held"
	NoneSeen     = "none of the lines held can be seen"

	nm = " nm"
)

// How many each page has in both layouts, so that a turn of the tablet keeps the page.
const (
	SpectraEach = 12
	LinesEach   = 60
	MatchesEach = 6
)

// StripLine is a line on a strip: how far across it is, how strong it shows and its
// colour.
type StripLine struct {
	Across, Strength float64
	Hue              spectra.Hue
}

// SpectraRow is an element's strip in the list.
type SpectraRow struct {
	Z    int
	Name string
	Held bool
	Of   []StripLine
}

// SpectraPage is one page of the list of them.
type SpectraPage struct {
	Rows        []SpectraRow
	Page, Pages int
	ByName      bool
}

// SpectraTile is what stands on the subject's tile: a few strips.
type SpectraTile struct{ Strips [][]StripLine }

func (d *Desk) spectraTile() (t SpectraTile) {
	const hydrogen, sodium, mercury = 1, 11, 80
	for _, z := range []int{hydrogen, sodium, mercury} {
		t.Strips = append(t.Strips, stripOf(d.Sources.Spectra.Of(z)))
	}
	return t
}

// AcrossSpectrum is how far a wavelength is along the light we see.
func AcrossSpectrum(at float64) float64 {
	return (at - spectra.Shortest) / (spectra.Longest - spectra.Shortest)
}

// stripOf are the lines we see that are strong enough to be drawn, the faintest
// first so that a stronger one lies over it (FR-140).
func stripOf(of spectra.Spectrum) (out []StripLine) {
	seen := of.Visible()
	most := spectra.Most(seen)
	for _, l := range seen {
		if s := spectra.Strength(l, most); s > 0 {
			at := l.At.Float()
			out = append(out, StripLine{Across: AcrossSpectrum(at), Strength: s, Hue: spectra.HueOf(at)})
		}
	}
	slices.SortStableFunc(out, func(a, b StripLine) int { return cmp.Compare(a.Strength, b.Strength) })
	return out
}

// spectraPaged is how many pages there are of n with each on one and the one asked for,
// held to those.
func spectraPaged(n, each, page int) (at, pages int) {
	pages = max(1, (n+each-1)/each)
	return min(max(0, page), pages-1), pages
}

// spectraOn is the part of all that is on a page.
func spectraOn[T any](all []T, each, page int) []T {
	return all[page*each : min(len(all), (page+1)*each)]
}

// TheSpectra is a page of the list (FR-140): one before the first is the page with
// the element last looked at.
func (d *Desk) TheSpectra(page int) SpectraPage {
	order := d.spectraOrder()
	if page < 0 {
		page = slices.Index(order, d.page.Spectra.Of) / SpectraEach
	}
	p := SpectraPage{ByName: d.page.Spectra.ByName}
	p.Page, p.Pages = spectraPaged(len(order), SpectraEach, page)
	for _, z := range spectraOn(order, SpectraEach, p.Page) {
		of := d.Sources.Spectra.Of(z)
		p.Rows = append(p.Rows, SpectraRow{Z: z, Name: d.Table.Of(z).Name, Held: len(of.Lines) > 0, Of: stripOf(of)})
	}
	return p
}

// StatedLine is a line in figures: Note is its letter in the Sun, alone in the list
// of every line; Value how bright
// it is, empty where its source tells nothing of the kind.
type StatedLine struct {
	At, Note, Value string
	Hue             spectra.Hue
}

func spectrumLine(l spectra.Line, bright bool) StatedLine {
	s := StatedLine{At: l.At.String(), Hue: spectra.HueOf(l.At.Float())}
	s.Note = l.Letter
	if bright {
		s.Value = atlas.NotKnown
		if l.Brightness > 0 {
			s.Value = atlas.Count(l.Brightness)
		}
	}
	return s
}

// GlowBar is a line's brightness on the chart, from 0 to 1 up the whole of it.
type GlowBar struct {
	Across, Up float64
	Hue        spectra.Hue
}

// SpectrumPage is one element's lines (FR-141).
type SpectrumPage struct {
	Name, Symbol string
	Strip        []StripLine
	Bars         []GlowBar
	Steps        int    // tenfold ones up the chart
	Scale        string // what the chart says of itself
	Title, Unit  string
	Lines        []StatedLine
	Words        string
	Note, Short  string // on what is left out; Short is the same on one line
	None         string // in place of all this where no lines are held
	Place        string
	Earlier      bool
	Later        bool
}

// TheSpectrum is that of the element chosen with n lines in figures.
func (d *Desk) TheSpectrum(n int) SpectrumPage {
	e, of, order := d.lit(), d.spectrum(), d.spectraOrder()
	i := slices.Index(order, e.Z)
	p := SpectrumPage{
		Name: e.Name, Symbol: fmt.Sprintf("%s · %d", e.Symbol, e.Z), Words: d.Sources.Spectra.Words.Text(),
		Place: fmt.Sprintf("%d of %d", i+1, len(order)), Earlier: i > 0, Later: i < len(order)-1,
	}
	if len(of.Lines) == 0 {
		p.None = spectraNone(e.Z, e.Lower())
		return p
	}
	seen := of.Visible()
	most := spectra.Most(seen)
	p.Strip = stripOf(of)
	p.Unit = spectraUnits[of.By]
	bright := spectra.Most(of.Lines) > 0
	switch {
	case len(seen) == 0:
		seen = of.Lines
		p.Title, p.Scale = "The brightest held, none visible", "None of the lines held can be seen, so none is drawn."
	case !bright && len(seen) > n:
		p.Title = fmt.Sprintf("The first %d of its %d visible lines", n, len(seen))
	case !bright:
		p.Title = "Its visible lines"
	default:
		p.Title = "Its brightest visible lines"
	}
	if !bright {
		p.Scale = "No brightness is given, so all are drawn alike."
	}
	for _, l := range spectra.Brightest(seen, n) {
		s := spectrumLine(l, bright)
		s.At += nm
		if s.Note != "" {
			s.Note += " in the Sun"
		}
		p.Lines = append(p.Lines, s)
	}
	if most > 0 {
		p.Steps = max(1, int(math.Ceil(math.Log10(float64(most)))))
		p.Scale = "taller is brighter: each grey line is ten times the one under it"
		for _, l := range of.Visible() {
			if l.Brightness > 0 {
				at := l.At.Float()
				p.Bars = append(p.Bars, GlowBar{Across: AcrossSpectrum(at), Up: math.Log10(float64(l.Brightness)) / float64(p.Steps), Hue: spectra.HueOf(at)})
			}
		}
	}
	p.Note, p.Short = spectraLeftOut(of.By, e.Lower())
	return p
}

// spectraUnits are what each source's brightness is of.
var spectraUnits = [spectra.Sources]string{spectra.ByArc: "brightness in a copper arc", spectra.ByMartin: "brightness on the paper's own scale"}

// spectraNone says why there are none of an element.
func spectraNone(z int, name string) string {
	const nitrogen, oxygen = 7, 8
	why := "the tables the atlas is made from do not have it."
	if z == nitrogen || z == oxygen {
		why = "the tables found for it may not be passed on."
	}
	return "No lines of " + name + " are held: " + why + " That does not mean that it gives none."
}

// spectraLeftOut says what a spectrum does not have, at length and on one line (FR-142).
func spectraLeftOut(by spectra.Source, name string) (long, short string) {
	switch by {
	case spectra.ByFormula:
		short = "These end on the second level, from the third to the ninth. Others of " + name + " cannot be seen."
		return "These are the lines of electrons that end on the second level, from the third to the ninth. Others of " + name + " cannot be seen.", short
	case spectra.ByMeggers:
		short = "The paper measured lines it chose. One missing here is not one that " + name + " lacks."
		return short, short
	case spectra.ByMartin:
		short = "Held from 261 to 900 nm. One missing here is not one that " + name + " lacks."
		return short, short
	}
	short = "Lines that could not be checked are left out. One missing here is not one that " + name + " lacks."
	return "The lines were read from scanned pages. Each was found in both of the book's tables or read alike twice and as its own energy levels have it. " + short, short
}

// HuePage is where a hue starts among the pages of every line.
type HuePage struct {
	Hue  spectra.Hue
	Name string
	Page int
	On   bool // it is on the page showing
}

// LinesPage is a page of every line of an element (FR-141).
type LinesPage struct {
	Name, Symbol, Under string
	Lines               []StatedLine
	Hues                []HuePage
	Page, Pages         int
}

// spectraHues are what each colour is called.
var spectraHues = [spectra.Hues]string{"Ultraviolet", "Purple", "Blue", "Cyan", "Green", "Yellow", "Orange", "Red", "Infrared"}

// TheLines is a page of every line of the element chosen.
func (d *Desk) TheLines(page int) LinesPage {
	e, of := d.lit(), d.spectrum()
	p := LinesPage{Name: e.Name, Symbol: fmt.Sprintf("%s · %d", e.Symbol, e.Z), Under: spectraMany(len(of.Lines), "line") + ", nm in air"}
	bright := spectra.Most(of.Lines) > 0
	if bright {
		p.Under += "; " + spectraUnits[of.By]
	}
	if slices.ContainsFunc(of.Lines, func(l spectra.Line) bool { return l.Letter != "" }) {
		p.Under += "; a letter is its name in the Sun"
	}
	p.Page, p.Pages = spectraPaged(len(of.Lines), LinesEach, page)
	for _, l := range spectraOn(of.Lines, LinesEach, p.Page) {
		p.Lines = append(p.Lines, spectrumLine(l, bright))
	}
	last := spectra.Hue(-1)
	for i, l := range of.Lines {
		if h := spectra.HueOf(l.At.Float()); h != last {
			on := slices.ContainsFunc(p.Lines, func(s StatedLine) bool { return s.Hue == h })
			p.Hues = append(p.Hues, HuePage{Hue: h, Name: spectraHues[h], Page: i / LinesEach, On: on})
			last = h
		}
	}
	return p
}

// MatchRow is an element with a line near the wavelength typed.
type MatchRow struct {
	Z             int
	Name, At, Off string
	Hue           spectra.Hue
}

// MatchPage is where a wavelength is typed, with a page of the elements it may be
// of (FR-143). None is said where there are none, over the nearest there is (FR-144).
type MatchPage struct {
	Title, Typed, Unit string
	Range              string
	Says, None         string
	Rows               []MatchRow
	Page, Pages        int
}

// TheMatches is that of the wavelength typed.
func (d *Desk) TheMatches(page int) MatchPage {
	p := MatchPage{Title: MatchTitle, Typed: d.page.Spectra.Typed, Unit: "nm", Pages: 1,
		Range: fmt.Sprintf("A wavelength in air. What we see is from %d to %d nm.", spectra.Shortest, spectra.Longest)}
	at, err := figures.Parse(p.Typed)
	if err != nil {
		p.Says = "Type one to see whose line it may be."
		return p
	}
	all := d.Sources.Spectra.Near(at)
	if len(all) == 0 {
		m := d.Sources.Spectra.Nearest(at)
		p.None = fmt.Sprintf("No line is held within %v nm of %s nm. The nearest is one of %s.", spectra.Within, p.Typed, d.Table.Of(m.Z).Lower())
		p.Rows = []MatchRow{d.matchRow(m)}
		return p
	}
	p.Says = "One element has a line within"
	if len(all) > 1 {
		p.Says = atlas.Count(len(all)) + " elements have a line within"
	}
	p.Says += fmt.Sprintf(" %v nm", spectra.Within)
	p.Page, p.Pages = spectraPaged(len(all), MatchesEach, page)
	for _, m := range spectraOn(all, MatchesEach, p.Page) {
		p.Rows = append(p.Rows, d.matchRow(m))
	}
	return p
}

func (d *Desk) matchRow(m spectra.Match) MatchRow {
	r := MatchRow{Z: m.Z, Name: d.Table.Of(m.Z).Name, At: m.Line.At.String() + nm, Hue: spectra.HueOf(m.Line.At.Float())}
	if m.Line.Brightness > 0 {
		r.At += ", brightness " + atlas.Count(m.Line.Brightness)
	}
	switch off := m.Off; {
	case off.Digits == 0:
		r.Off = "just this"
	case off.Digits < 0:
		off.Digits = -off.Digits
		r.Off = off.String() + " nm shorter"
	default:
		r.Off = off.String() + " nm longer"
	}
	return r
}

func (t spectraTopic) Behind() (heading string, words []string) {
	held, lines := t.Spectra.Elements(), 0
	for _, z := range held {
		lines += len(t.Spectra.Of(z).Lines)
	}
	return "Spectra: measured (hydrogen's worked out)", []string{
		fmt.Sprintf("%s lines of %d elements are held. The wavelengths are those in air, as each source writes them.", atlas.Count(lines), len(held)),
		"Most are from W. F. Meggers, C. H. Corliss and B. F. Scribner, Tables of Spectral-Line Intensities, NBS Monograph 145, 1975, a work of the United States government. Its brightness is the power given off by a copper arc with one atom of the element among a thousand. It is on one scale for every element, to two figures; it may be off by a quarter.",
		"That book was read from scanned pages. It prints each line in two tables. A line is held when it was found in both or when it was read alike twice and is as the atom's own energy levels have it. The rest are left out, so a line missing here is not one the element lacks. A brightness not read twice alike is not known. Bands that belong to an oxide are left out too.",
		"Helium: W. C. Martin, Journal of Research of the National Bureau of Standards 64A, 19, 1960, whose brightness is on a scale of its own. Neon, argon, krypton and xenon: W. F. Meggers and C. J. Humphreys, the same journal 13, 293, 1934, which gives no brightness and measured only lines it chose.",
		"Hydrogen's lines are worked out by Rydberg's formula from the constants of CODATA 2022 as Wikipedia gives them, then turned to air by B. Edlén's formula of 1953 as printed in NBS Monograph 3. They are given to a tenth of a nanometre since the formula leaves out the finer splitting.",
		"The lines of oxygen and nitrogen are left out: the tables found for them may not be passed on. The other elements with no lines are in none of these sources.",
		fmt.Sprintf("On a strip a wider line is a brighter one. A line under a thousandth as bright as the element's brightest visible one is not drawn; Every line has it. Each has the pure colour nearest to its own: the true ones run into each other. The colours change at the wavelengths Wikipedia gives, seen from %d to %d nm.", spectra.Shortest, spectra.Longest),
		"A letter in the Sun is the name J. von Fraunhofer's dark line at that wavelength has, as Wikipedia lists them.",
		fromWords,
	}
}
