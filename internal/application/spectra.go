package application

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"

	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/spectra"
)

// SpectraView is a page about spectra.
type SpectraView int

const (
	AllSpectra SpectraView = iota
	OneSpectrum
	EveryLine
	MatchLine
	spectraViews
)

// SpectraAt is where the reader is among them: the element last looked at, how the
// list is ordered and the wavelength typed to be matched.
type SpectraAt struct {
	View   SpectraView
	Of     int
	ByName bool
	Typed  string
}

// spectraTopic is the desk as this subject uses it.
type spectraTopic struct{ *Desk }

func (t spectraTopic) Heading() string { return Spectra.String() }

func (t spectraTopic) Basis() string {
	switch {
	case !t.onSpectrum():
		return measured
	case t.spectrum().By == spectra.Unheld: // there is nothing to say it of
		return ""
	case t.spectrum().By == spectra.ByFormula:
		return workedOut
	}
	return measured
}

func (t spectraTopic) Credits() string {
	const words = " Words: Wikipedia, CC BY-SA 4.0."
	switch {
	case !t.onSpectrum():
		return "Lines: NBS Monograph 145. Helium, other gases: NBS, 1960, 1934. Hydrogen is worked out."
	case t.spectrum().By == spectra.Unheld:
		return ""
	}
	return spectraCredits[t.spectrum().By] + words
}

var spectraCredits = [spectra.Sources]string{
	spectra.ByFormula: "Worked out by Rydberg's formula, in air by NBS Monograph 3.",
	spectra.ByArc:     "Lines: Meggers, Corliss and Scribner, NBS Monograph 145.",
	spectra.ByMartin:  "Lines: Martin, NBS, 1960.",
	spectra.ByMeggers: "Lines: Meggers and Humphreys, NBS, 1934.",
}

func (t spectraTopic) Reading() string {
	if !t.onSpectrum() {
		return ""
	}
	return t.Book.Elements[t.lit().Symbol].Article
}

func (t spectraTopic) Mend(p *Page) {
	at := &p.Spectra
	if at.View < 0 || at.View >= spectraViews {
		at.View = AllSpectra
	}
	if !t.Table.Has(at.Of) {
		at.Of = 1
	}
	if !isWave(at.Typed) {
		at.Typed = ""
	}
}

func (t spectraTopic) Enter() { t.page.Spectra.View = AllSpectra }
func (t spectraTopic) Lead()  { t.Enter() }

func (t spectraTopic) Step(n int) {
	order := t.spectraOrder()
	if i := slices.Index(order, t.page.Spectra.Of) + n; i >= 0 && i < len(order) {
		t.page.Spectra.Of = order[i]
	}
}

func (t spectraTopic) Called() string {
	switch t.page.Spectra.View {
	case OneSpectrum:
		return spectrumName(t.lit())
	case EveryLine:
		return "Every line of " + t.lit().Lower()
	case MatchLine:
		if typed := t.page.Spectra.Typed; typed != "" {
			return "Lines near " + typed + " nm"
		}
		return MatchTitle
	}
	return SpectraTitle
}

const spectrumKey = "spectrum-%d"

func (t spectraTopic) Matter() (atlas.Thing, bool) {
	return atlas.Thing{Key: fmt.Sprintf(spectrumKey, t.page.Spectra.Of), Name: spectrumName(t.lit()), Sort: "Spectrum"}, t.onSpectrum() && len(t.spectrum().Lines) > 0
}

func (t spectraTopic) Entries() (out []atlas.Findable[Page]) {
	for _, z := range t.Spectra.Elements() {
		out = append(out, atlas.Findable[Page]{
			Name: spectrumName(t.Table.Of(z)), Under: "Spectrum, " + spectraMany(len(t.Spectra.Of(z).Lines), "line"),
			Page: Page{Subject: Spectra, Spectra: SpectraAt{View: OneSpectrum, Of: z}},
		})
	}
	return out
}

func spectrumName(e elements.Element) string { return e.Name + "'s lines" }

// spectraMany is a count with the word for what is counted.
func spectraMany(n int, word string) string {
	if n != 1 {
		word += "s"
	}
	return atlas.Count(n) + " " + word
}

// onSpectrum reports whether the page showing is of one element.
func (d *Desk) onSpectrum() bool {
	v := d.page.Spectra.View
	return v == OneSpectrum || v == EveryLine
}

// lit is the element whose lines were last looked at.
func (d *Desk) lit() elements.Element      { return d.Table.Of(d.page.Spectra.Of) }
func (d *Desk) spectrum() spectra.Spectrum { return d.Sources.Spectra.Of(d.page.Spectra.Of) }

// spectraOrder are the elements as the list has them.
func (d *Desk) spectraOrder() []int {
	all := slices.Clone(d.Table.All)
	if d.page.Spectra.ByName {
		slices.SortFunc(all, func(a, b elements.Element) int { return cmp.Compare(a.Name, b.Name) })
	}
	out := make([]int, len(all))
	for i, e := range all {
		out[i] = e.Z
	}
	return out
}

// OpenSpectrum shows an element's lines, EveryLineOf all that are held.
func (d *Desk) OpenSpectrum(z int) {
	d.page.Subject = Spectra
	d.page.Spectra.View, d.page.Spectra.Of = OneSpectrum, z
}

func (d *Desk) EveryLineOf() { d.page.Spectra.View = EveryLine }

// MatchALine opens the page a wavelength is typed on (FR-143).
func (d *Desk) MatchALine() { d.page.Spectra.View = MatchLine }

// SortSpectra changes whether the list is by name or by atomic number.
func (d *Desk) SortSpectra() { d.page.Spectra.ByName = !d.page.Spectra.ByName }

// mostWave is the most letters a wavelength may have: more than any held.
const mostWave = 9

// TypeWave adds what a key types to the wavelength, else takes its last letter off.
func (d *Desk) TypeWave(types string, deletes bool) {
	if typed := (Entry{Typed: d.page.Spectra.Typed}).Type(types, deletes).Typed; isWave(typed) {
		d.page.Spectra.Typed = typed
	}
}

// ClearWave takes all of it off.
func (d *Desk) ClearWave() { d.page.Spectra.Typed = "" }

// isWave reports whether typed is a wavelength or the start of one.
func isWave(typed string) bool {
	return len(typed) <= mostWave && strings.Count(typed, ".") <= 1 &&
		!strings.ContainsFunc(typed, func(r rune) bool { return r != '.' && (r < '0' || r > '9') })
}
