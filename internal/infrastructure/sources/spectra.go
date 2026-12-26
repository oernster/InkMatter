package sources

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/domain/figures"

	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/spectra"
	"remarkablepro-common/domain/passage"
)

// ErrSpectra is a file of lines that is not as it should be.
var ErrSpectra = errors.New("not the lines of the elements")

const (
	spectraNote   = "#"
	spectraOut    = "[out]" // read and not confirmed
	toNanometres  = -1      // powers of ten from an angstrom
	mostBright    = 100000
	mostFigures   = 2 // that a brightness is given to
	spectraNoneIs = "-"
)

// spectraParts are the headings of the file's parts of lines held.
var spectraParts = map[string]spectra.Source{"[arc]": spectra.ByArc, "[helium]": spectra.ByMartin, "[noble]": spectra.ByMeggers}

// SpectraRead are the lines of a file, with those it names as not confirmed.
type SpectraRead struct{ Held, Out []spectra.Spectrum }

// ReadSpectra reads the file kept beside packmatter: notes, then parts of rows that
// are each an element's symbol with some of its lines. It refuses an element not
// known or in two parts, a line out of order or twice there, a brightness that no
// source could give and a line both held and left out (FR-142).
func ReadSpectra(text string, of []elements.Element) (SpectraRead, error) {
	z := map[string]int{}
	for _, e := range of {
		z[e.Symbol] = e.Z
	}
	held, out := map[int]*spectra.Spectrum{}, map[int]*spectra.Spectrum{}
	var into map[int]*spectra.Spectrum
	var by spectra.Source
	for i, row := range strings.Split(text, "\n") {
		words := strings.Fields(row)
		if len(words) == 0 || strings.HasPrefix(row, spectraNote) {
			continue
		}
		var err error
		if source, ok := spectraParts[row]; ok {
			into, by = held, source
		} else if row == spectraOut {
			into, by = out, spectra.Unheld
		} else {
			err = spectraRow(into, by, z[words[0]], words[1:])
		}
		if err != nil {
			return SpectraRead{}, fmt.Errorf("%w: row %d: %w", ErrSpectra, i+1, err)
		}
	}
	if len(held) == 0 {
		return SpectraRead{}, fmt.Errorf("%w: none are held", ErrSpectra)
	}
	for z, left := range out {
		if s := held[z]; s != nil {
			for _, l := range left.Lines {
				if slices.ContainsFunc(s.Lines, func(h spectra.Line) bool { return h.At == l.At }) {
					return SpectraRead{}, fmt.Errorf("%w: %v of element %d is held and left out", ErrSpectra, l.At, z)
				}
			}
		}
	}
	return SpectraRead{Held: inOrder(held), Out: inOrder(out)}, nil
}

func inOrder(of map[int]*spectra.Spectrum) (out []spectra.Spectrum) {
	for _, z := range slices.Sorted(maps.Keys(of)) {
		out = append(out, *of[z])
	}
	return out
}

// spectraRow adds one row's lines to its element's.
func spectraRow(into map[int]*spectra.Spectrum, by spectra.Source, z int, lines []string) error {
	if into == nil || z == 0 {
		return errors.New("of no part or of no element")
	}
	s := into[z]
	if s == nil {
		s = &spectra.Spectrum{Z: z, By: by}
		into[z] = s
	}
	if s.By != by {
		return errors.New("its element has another part")
	}
	for _, words := range lines {
		at, bright, given := strings.Cut(words, ":")
		l := spectra.Line{}
		angstroms, err := figures.Parse(at)
		if err != nil {
			return fmt.Errorf("%s: %w", words, err)
		}
		l.At = angstroms.Shift(toNanometres)
		if given != (by != spectra.Unheld) {
			return fmt.Errorf("%s: a brightness or a dash goes with a line held", words)
		}
		if given && bright != spectraNoneIs {
			l.Brightness, err = strconv.Atoi(bright)
			if err != nil || l.Brightness < 1 || l.Brightness > mostBright || len(strings.TrimRight(bright, "0")) > mostFigures {
				return fmt.Errorf("%s: no such brightness", words)
			}
		}
		if n := len(s.Lines); n > 0 && s.Lines[n-1].At.Float() >= l.At.Float() {
			return fmt.Errorf("%s: out of order", words)
		}
		s.Lines = append(s.Lines, l)
	}
	return nil
}

// SpectraWords are what is said of how the lines come about, whole sentences of their
// article under SpectraKey.
var SpectraWords = map[string]passage.Passage{SpectraKey: {
	Article: "Emission spectrum", Revision: 1393142104, Sentences: []string{
		"Each element's emission spectrum is unique.",
		"When the electrons in the atom are excited, for example by being heated, the additional energy pushes the electrons to higher energy orbitals.",
		"When the electrons fall back down and leave the excited state, energy is re-emitted in the form of a photon.",
	},
}}

const SpectraKey = "spectra"

// SunPage is the article whose table names the dark lines of the Sun.
const SunPage = "Fraunhofer lines"

// A row of that table: the letter, the element and the wavelength.
var (
	sunRow    = regexp.MustCompile(`(?m)^\| *(\S.*?) *\|\| *(\S.*?) *\|\| *(\d+\.\d+) *$`)
	sunLink   = regexp.MustCompile(`\[\[(?:[^\]|]*\|)?(.*?)\]\]`)
	sunLow    = regexp.MustCompile(`\{\{sub\|(\d)\}\}`)
	sunMarks  = regexp.MustCompile(`\{\{su[bp]\|.*\}\}`)
	sunLetter = regexp.MustCompile(`^\S+`)
)

// SunNames reads the letters of the Sun's lines that belong to an element's atoms;
// those of the air's oxygen are its molecules'.
func SunNames(text string, of []elements.Element) (out []spectra.Name, err error) {
	const low = '₀'
	for _, m := range sunRow.FindAllStringSubmatch(text, -1) {
		of0 := sunMarks.ReplaceAllString(sunLink.ReplaceAllString(m[2], "$1"), "")
		i := slices.IndexFunc(of, func(e elements.Element) bool { return e.Symbol == of0 })
		if i < 0 {
			return nil, fmt.Errorf("%w: %s of the Sun is of %q", ErrSpectra, m[1], of0)
		}
		if of0 == "O" {
			continue
		}
		at, err := figures.Parse(m[3])
		if err != nil {
			return nil, err
		}
		letter := sunLow.ReplaceAllStringFunc(m[1], func(s string) string { return string(low + rune(sunLow.FindStringSubmatch(s)[1][0]-'0')) })
		out = append(out, spectra.Name{Letter: sunLetter.FindString(letter), Z: of[i].Z, At: at})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%w: the Sun's have no letters", ErrSpectra)
	}
	return out, nil
}
