// Package spectra holds the lines each element gives and what lies near a wavelength.
// Every wavelength is in air, in nanometres.
package spectra

import (
	"cmp"
	"math"
	"slices"

	"remarkablepro-common/domain/figures"

	"remarkablepro-common/domain/passage"
)

// Source is where an element's lines are from.
type Source int

const (
	Unheld    Source = iota // no lines are held
	ByFormula               // hydrogen's, worked out here
	ByArc                   // NBS Monograph 145: 0.1 atomic percent of the element in a copper arc
	ByMartin                // helium's, Journal of Research of the NBS 64A, 19
	ByMeggers               // the other noble gases', Journal of Research of the NBS 13, 293
	Sources
)

// Line is one line of an element.
type Line struct {
	At figures.Decimal // its wavelength as its source writes it
	// Brightness is on its source's own scale; 0 is one not known.
	Brightness int
	// Letter is the one it has among the dark lines of the Sun; empty for none.
	Letter string
}

// Spectrum is an element's lines from the shortest wavelength to the longest.
type Spectrum struct {
	Z     int
	By    Source
	Lines []Line
}

// Name is the letter of a dark line of the Sun with the element it belongs to.
type Name struct {
	Letter string
	Z      int
	At     figures.Decimal
}

// Atlas is all that is built in of them, by atomic number. Words are what is said
// of how the lines come about.
type Atlas struct {
	of    map[int]Spectrum
	Words passage.Passage
}

// nameWithin is how near a named line must be to the wavelength of its name: that
// of hydrogen is given to a tenth, short of finer splitting.
const nameWithin = 0.06

// New is the atlas of some spectra with hydrogen's and the names of their lines.
func New(all []Spectrum, names []Name, words passage.Passage) Atlas {
	a := Atlas{of: map[int]Spectrum{}, Words: words}
	for _, s := range append([]Spectrum{Hydrogen()}, all...) {
		s.Lines = slices.Clone(s.Lines)
		a.of[s.Z] = s
	}
	for _, n := range names {
		lines := a.of[n.Z].Lines
		if i := nearest(lines, n.At); i >= 0 && apart(lines[i].At, n.At) <= nameWithin {
			lines[i].Letter = n.Letter
		}
	}
	return a
}

// Of is the spectrum of the element with z protons; one with no lines when none
// are held.
func (a Atlas) Of(z int) Spectrum {
	if s, ok := a.of[z]; ok {
		return s
	}
	return Spectrum{Z: z}
}

// Elements are those with lines held, by atomic number.
func (a Atlas) Elements() (out []int) {
	for z := range a.of {
		out = append(out, z)
	}
	slices.Sort(out)
	return out
}

// Visible are the lines from the shortest wavelength seen to the longest.
func (s Spectrum) Visible() []Line {
	from, _ := slices.BinarySearchFunc(s.Lines, Shortest, compared)
	to, on := slices.BinarySearchFunc(s.Lines, Longest, compared)
	if on {
		to++
	}
	return s.Lines[from:to]
}

func compared(l Line, at float64) int { return cmp.Compare(l.At.Float(), at) }

// Most is the brightness of the brightest of some lines; 0 when none is known.
func Most(lines []Line) (most int) {
	for _, l := range lines {
		most = max(most, l.Brightness)
	}
	return most
}

// Brightest are the n brightest of some lines in the order of their wavelengths,
// the first n where no brightness is known.
func Brightest(lines []Line, n int) []Line {
	out := slices.Clone(lines)
	slices.SortStableFunc(out, func(a, b Line) int { return b.Brightness - a.Brightness })
	out = out[:min(n, len(out))]
	slices.SortStableFunc(out, func(a, b Line) int { return cmp.Compare(a.At.Float(), b.At.Float()) })
	return out
}

// Steps are the tenfold steps of brightness that a strip has room for.
const Steps = 3

// Strength is how strong a line shows beside the brightest, of brightness most: 1
// for that one and nothing for one a thousandth as bright. It falls evenly with each
// tenfold step. One whose brightness is not known shows as the faintest do.
func Strength(l Line, most int) float64 {
	const faint = 0.01
	if l.Brightness == 0 {
		return faint
	}
	return max(0, 1+math.Log10(float64(l.Brightness)/float64(most))/Steps)
}

// Match is an element's line nearest to a wavelength, Off how far from it.
type Match struct {
	Z    int
	Line Line
	Off  figures.Decimal // above nothing for a longer wavelength
}

// Within is how near a line must be to match, in nanometres.
const Within = 0.5

// Near are the elements with a line within that of a wavelength, the nearest
// first (FR-143).
func (a Atlas) Near(at figures.Decimal) []Match {
	return slices.DeleteFunc(a.matches(at), func(m Match) bool { return m.apart() > Within })
}

// Nearest is the line held nearest to a wavelength (FR-144).
func (a Atlas) Nearest(at figures.Decimal) Match { return a.matches(at)[0] }

// matches are every element's line nearest to a wavelength, the nearest first.
func (a Atlas) matches(at figures.Decimal) (out []Match) {
	for _, z := range a.Elements() {
		lines := a.of[z].Lines
		if i := nearest(lines, at); i >= 0 {
			out = append(out, Match{Z: z, Line: lines[i], Off: lines[i].At.Less(at)})
		}
	}
	slices.SortStableFunc(out, func(a, b Match) int { return cmp.Compare(a.apart(), b.apart()) })
	return out
}

func (m Match) apart() float64 { return math.Abs(m.Off.Float()) }

// apart is how far two wavelengths are from each other.
func apart(a, b figures.Decimal) float64 { return math.Abs(a.Less(b).Float()) }

// nearest is the place of the line nearest to a wavelength, the shorter of two as
// near; -1 when there are no lines.
func nearest(lines []Line, at figures.Decimal) int {
	i, _ := slices.BinarySearchFunc(lines, at.Float(), compared)
	if i == len(lines) || i > 0 && apart(lines[i-1].At, at) <= apart(lines[i].At, at) {
		i--
	}
	return i
}
