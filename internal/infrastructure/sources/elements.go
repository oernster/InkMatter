package sources

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"inkmatter/internal/domain/elements"

	"remarkablepro-common/infrastructure/wikibox"
)

// The pages the figures of the elements are on besides each one's own box.
const (
	WeightsPage  = "Template:Infobox element/symbol-to-saw/standard"
	ConfigsPage  = "Template:Infobox element/symbol-to-electron-configuration"
	GuessesPage  = "Template:Infobox element/symbol-to-electron-configuration/comment"
	StatesPage   = "Template:Element-symbol-to-oxidation-state-data"
	PhasesPage   = "Template:Infobox element/symbol-to-phase"
	AffinityPage = "Electron affinity (data page)"
	boxPages     = "Template:Infobox "
	ordinarily   = "at 20 °C"
	nearly       = "near room temperature"
	standard     = "at 0 °C and 101.325 kPa"
	toKilograms  = 3 // powers of ten from grams in a cubic centimetre to kilograms in a cubic metre
)

// simple are the figures a box gives under one name, with where it may remark on
// each.
var simple = []struct {
	of      elements.Property
	key     string
	remarks []string
}{
	{elements.Negativity, "electronegativity", []string{"electronegativity comment"}},
	{elements.Ionisation, "ionization energy 1", []string{"ionization energy comment", "ionization energies comment", "ionization energy 1 comment"}},
	{elements.Radius, "covalent radius", []string{"covalent radius comment"}},
	{elements.Melting, "melting point K", []string{"melting point comment"}},
	{elements.Boiling, "boiling point K", []string{"boiling point comment"}},
	{elements.Conductivity, "thermal conductivity", []string{"thermal conductivity comment"}},
}

// Elements makes the elements from the pages at their revisions.
func Elements(pages map[string]string) ([]elements.Element, error) {
	var (
		out    []elements.Element
		faults error
	)
	for title, text := range pages {
		if !strings.HasPrefix(title, boxPages) || strings.Contains(title, "/") {
			continue
		}
		e, err := element(box(text))
		if err != nil {
			faults = errors.Join(faults, fmt.Errorf("%s: %w", title, err))
		}
		out = append(out, e)
	}
	slices.SortFunc(out, func(a, b elements.Element) int { return a.Z - b.Z })
	if faults != nil {
		return nil, faults
	}
	for i, e := range out {
		if e.Z != i+1 {
			return nil, fmt.Errorf("%w: element %d is not there", ErrSource, i+1)
		}
	}
	if len(out) != elements.Count {
		return nil, fmt.Errorf("%w: %d elements", ErrSource, len(out))
	}
	weights, configs, guesses, states := bySymbol(pages[WeightsPage]), bySymbol(pages[ConfigsPage]), bySymbol(pages[GuessesPage]), bySymbol(pages[StatesPage])
	phases, affinities := phases(pages[PhasesPage]), affinities(pages[AffinityPage])
	for i := range out {
		e := &out[i]
		var err error
		if e.Figures[elements.Weight], err = weight(weights[e.Symbol]); err != nil {
			faults = errors.Join(faults, fmt.Errorf("%s: %w", e.Name, err))
		}
		if e.Config = strings.ReplaceAll(configs[e.Symbol], "\n", " "); e.Config == "" {
			faults = errors.Join(faults, fmt.Errorf("%s: %w: no configuration", e.Name, ErrSource))
		}
		e.Guessed = doubt(guesses[e.Symbol]) != ""
		e.States = states[e.Symbol]
		if a, has := affinities[e.Z]; has {
			if e.Figures[elements.Affinity], err = figure(a[0], a[1], 0); err != nil {
				faults = errors.Join(faults, fmt.Errorf("%s: %w", e.Name, err))
			}
		}
		if p := phases[e.Symbol]; !e.Figures[elements.State].Known() && slices.Contains(elements.Phases, p) {
			e.Figures[elements.State].Text = p
		}
		if e.Figures[elements.Density], err = density(*e, box(pages[boxPages+e.Lower()])); err != nil {
			faults = errors.Join(faults, fmt.Errorf("%s: %w", e.Name, err))
		}
	}
	return out, faults
}

// element is what a box alone tells of an element.
func element(b map[string]string) (e elements.Element, err error) {
	if e.Z, err = strconv.Atoi(b["number"]); err != nil || e.Z < 1 || e.Z > elements.Count || b["name"] == "" {
		return e, fmt.Errorf("%w: a box of element %q", ErrSource, b["number"])
	}
	e.Symbol, e.Name = b["symbol"], strings.ToUpper(b["name"][:1])+b["name"][1:]
	for _, s := range simple {
		remark := ""
		for _, r := range s.remarks {
			remark += b[r]
		}
		if e.Figures[s.of], err = figure(b[s.key], remark, 0); err != nil {
			return e, fmt.Errorf("%s: %w", s.key, err)
		}
	}
	if e.Sublimes, err = figure(b["sublimation point K"], b["sublimation point comment"], 0); err != nil {
		return e, err
	}
	if p := b["phase"]; slices.Contains(elements.Phases, p) {
		e.Figures[elements.State] = elements.Value{Text: p, Said: doubt(b["phase comment"])}
	}
	found := b["discovery date"]
	if m := history.FindStringSubmatch(b["history comment"]); found == "" && m != nil && strings.HasPrefix(b["history comment label"], "Discover") {
		found = m[1]
	}
	if e.Figures[elements.Year], err = year(found); err != nil {
		return e, err
	}
	e.More, err = further(b)
	return e, err
}

// history is a year in brackets at the end of a remark.
var history = regexp.MustCompile(`\((\d{4})\)$`)

// density is the density of an element, which a box gives for a gas at standard
// conditions and for the rest at 20 °C or near it.
func density(e elements.Element, b map[string]string) (elements.Value, error) {
	for _, d := range []struct {
		key, when string
		shift     int
		holds     bool
	}{
		{"density gplstp", standard, 0, e.Figures[elements.State].Text == elements.Phases[len(elements.Phases)-1]},
		{"density", ordinarily, toKilograms, strings.Contains(b["density conditions"], "20")},
		{"density gpcm3nrt", nearly, toKilograms, true},
	} {
		if !d.holds {
			continue
		}
		v, err := figure(b[d.key], b[d.key+" comment"], d.shift)
		if err != nil || v.Known() {
			v.When = d.when
			return v, err
		}
	}
	return elements.Value{}, nil
}

// weight reads a standard atomic weight, which is an interval for an element
// whose make-up varies from place to place.
func weight(text string) (elements.Value, error) {
	if inner, is := strings.CutPrefix(text, "["); is {
		text = strings.Replace(strings.TrimSuffix(inner, "]"), ", ", "\u2013", 1)
	}
	return figure(text, "", 0)
}

// phased is a line of the template that gives each element its state.
var phased = regexp.MustCompile(`(?m)^((?: *\| *[A-Z][a-z]?)+) *= *([a-z]+)`)

func phases(wikitext string) map[string]string {
	out := map[string]string{}
	for _, m := range phased.FindAllStringSubmatch(wikitext, -1) {
		for _, symbol := range strings.Split(m[1], "|") {
			out[strings.TrimSpace(symbol)] = m[2]
		}
	}
	return out
}

// The table of electron affinities ends where that of the molecules starts. A row
// starts with the atomic number; its second figure is in kilojoules a mole and a
// remark on it is what is left.
var (
	rows   = regexp.MustCompile(`(?m)^\|-.*$`)
	first  = regexp.MustCompile(`^\s*\|\s*(\d+)`)
	inRows = regexp.MustCompile(`data-sort-value="[^"]*" *\|([^|]*)\|\|`)
)

const molecules = "Molecules"

// affinities are the electron affinity of each element by its atomic number with
// what is said of it. Of several isotopes the first counts.
func affinities(wikitext string) map[int][2]string {
	out := map[int][2]string{}
	wikitext, _, _ = strings.Cut(wikibox.Unnoted(wikitext), molecules)
	for _, row := range rows.Split(wikitext, -1) {
		m := first.FindStringSubmatch(row)
		if m == nil {
			continue
		}
		z, _ := strconv.Atoi(m[1])
		cells := inRows.FindAllStringSubmatchIndex(row, -1)
		if _, has := out[z]; has || len(cells) < 2 {
			continue
		}
		c := cells[1]
		out[z] = [2]string{strings.TrimSpace(row[c[2]:c[3]]), row[c[1]:]}
	}
	return out
}
