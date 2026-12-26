package sources

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/domain/figures"

	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/superconductors"
	"remarkablepro-common/domain/passage"
)

// SuperConAddress is where NIMS serves the oxides and metals of its SuperCon
// Datasheet of 22 March 2024, doi 10.48505/nims.4487, under CC BY 4.0.
const SuperConAddress = "https://mdr.nims.go.jp/filesets/2347b413-9c15-43b7-90e6-41fe9243b1a5/download"

// The columns read out of the table, by the short names of its second line.
const (
	superFormula = "element"
	superYear    = "year"
	superKelvin  = "tc"
	superField   = "hc2zero" // at 0 K, of many crystals
	superUnit    = "uhc2"
	superBuilt   = "str3"
	superTesla   = "T" // the one unit of a field that is read
	superHeads   = 2   // lines before the first report
	// superNoCrystal stands where a structure would, for a sample with none.
	superNoCrystal = "AMOR"
)

// SuperReport is a line of the table: how much of each element is in the sample, as
// written, with what was reported of it. Year is 0 and Built empty where the table
// has none; Field is so where it has none in tesla.
type SuperReport struct {
	Holds  map[string]string
	Year   int
	Kelvin figures.Decimal
	Field  figures.Decimal
	Built  string
}

var superPart = regexp.MustCompile(`([A-Z][a-z]?)((?:\d*\.?\d+)?(?:[+-][A-Za-z0-9.]+)?)`)

// superHolds is how much of each element a formula has, 1 where it does not say.
// Oz and OX are oxygen with nobody knowing how much; D is heavy hydrogen; any
// other letters that name no element stand for a part of the formula and are
// passed over.
func superHolds(formula string, table *elements.Table) map[string]string {
	const oxygen, hydrogen, deuterium = "O", "H", "D"
	named := func(symbol string) bool {
		return slices.ContainsFunc(table.All, func(e elements.Element) bool { return e.Symbol == symbol })
	}
	out := map[string]string{}
	for _, m := range superPart.FindAllStringSubmatch(formula, -1) {
		symbol, amount := m[1], m[2]
		switch {
		case symbol == deuterium:
			symbol = hydrogen
		case named(symbol):
		case strings.HasPrefix(symbol, oxygen):
			symbol, amount = oxygen, symbol[len(oxygen):]
		default:
			continue
		}
		out[symbol] += cmp.Or(amount, "1")
	}
	return out
}

// superFamily is the family of a sample by what is in it.
func superFamily(holds map[string]string) superconductors.Family {
	has := func(symbol string) bool { return holds[symbol] != "" }
	switch {
	case has("Cu") && has("O"):
		return superconductors.Cuprate
	case has("Fe") && (has("As") || has("Se") || has("P") || has("Te")):
		return superconductors.Iron
	case has("H") && !has("O") && !has("C"):
		return superconductors.Hydride
	}
	return superconductors.Other
}

// ReadSuperCon reads the lines of the table that say where a resistance goes.
func ReadSuperCon(raw []byte, table *elements.Table) (out []SuperReport, err error) {
	lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
	if len(lines) <= superHeads {
		return nil, fmt.Errorf("%w: SuperCon has %d lines", ErrSource, len(lines))
	}
	at := map[string]int{}
	for i, name := range strings.Split(lines[superHeads-1], "\t") {
		at[name] = i
	}
	last := 0
	for _, name := range []string{superFormula, superYear, superKelvin, superField, superUnit, superBuilt} {
		i, has := at[name]
		if !has {
			err = errors.Join(err, fmt.Errorf("%w: SuperCon has no column %s", ErrSource, name))
		}
		last = max(last, i)
	}
	if err != nil {
		return nil, err
	}
	for n, line := range lines[superHeads:] {
		cells := strings.Split(line, "\t")
		if len(cells) <= last || strings.TrimSpace(cells[at[superKelvin]]) == "" {
			continue // the rest of a broken line, else a sample that kept its resistance
		}
		text := func(name string) string { return strings.TrimSpace(cells[at[name]]) }
		r := SuperReport{Holds: superHolds(text(superFormula), table), Built: text(superBuilt)}
		read := func(name string, into *figures.Decimal) {
			d, fault := figures.Parse(text(name))
			if fault != nil || d.Digits < 0 {
				err = errors.Join(err, fmt.Errorf("%w: SuperCon's line %d has %s %q", ErrSource, n+superHeads+1, name, text(name)))
			}
			*into = d
		}
		read(superKelvin, &r.Kelvin)
		if text(superField) != "" && text(superUnit) == superTesla {
			read(superField, &r.Field)
		}
		if year := text(superYear); year != "" {
			if r.Year, _ = strconv.Atoi(year); r.Year == 0 {
				err = errors.Join(err, fmt.Errorf("%w: SuperCon's line %d is of the year %q", ErrSource, n+superHeads+1, year))
			}
		}
		out = append(out, r)
	}
	return out, err
}

// WrittenSuperconductors is the list as it is kept by hand. Built is how the table's
// names of structures are worded.
type WrittenSuperconductors struct {
	Pages           map[string]int64
	Built           map[string]string
	Superconductors []WrittenSuperconductor
}

// WrittenSuperconductor is one of them: Of are its formulas in the table, an
// amount * being any.
type WrittenSuperconductor struct {
	Key, Name, Formula, Family string
	Kelvin, Pressure           string
	Retracted                  int
	Of                         []string
	Loose, Element, Material   string
	Words                      passage.Passage
	Said
}

var superFamilies = []string{"cuprate", "iron", "hydride", "other"}

// superAmount is an element of a formula in Of.
var superAmount = regexp.MustCompile(`([A-Z][a-z]?)([\d.]+|\*)`)

// superMatches reports whether a sample is what a formula says.
func superMatches(formula string, holds map[string]string) bool {
	parts := superAmount.FindAllStringSubmatch(formula, -1)
	for _, p := range parts {
		if amount := holds[p[1]]; amount == "" || p[2] != "*" && p[2] != amount {
			return false
		}
	}
	return len(parts) == len(holds)
}

// ReadRange reads a figure or two with to between them.
func ReadRange(text string) (low, high figures.Decimal, err error) {
	first, second, two := strings.Cut(text, " to ")
	low, err = figures.Parse(first)
	if err != nil || !two {
		return low, low, err
	}
	high, err = figures.Parse(second)
	return low, high, err
}

// Superconductors are those written down, each figure held to its page, with their
// reports out of the table and all of its reports by year. A claim withdrawn takes its
// own reports of the year it was made, which are kept from every other's.
func Superconductors(in WrittenSuperconductors, pages map[string]string, table []SuperReport) (out superconductors.Atlas, faults error) {
	gone := map[int]bool{} // the lines of claims withdrawn
	take := func(w WrittenSuperconductor) (of []SuperReport) {
		for i, r := range table {
			mine := slices.ContainsFunc(w.Of, func(f string) bool { return superMatches(f, r.Holds) })
			if !mine || r.Kelvin.Digits == 0 || gone[i] || w.Retracted != 0 && r.Year != w.Retracted {
				continue
			}
			gone[i] = w.Retracted != 0
			of = append(of, r)
		}
		return of
	}
	order := slices.Clone(in.Superconductors)
	slices.SortStableFunc(order, func(a, b WrittenSuperconductor) int { return cmp.Compare(b.Retracted, a.Retracted) })
	for _, w := range order {
		o := superconductors.One{Key: w.Key, Name: w.Name, Formula: w.Formula, Pressure: w.Pressure, Retracted: w.Retracted, Loose: w.Loose,
			Element: w.Element, Material: w.Material, Words: w.Words}
		fault := w.holds(pages, w.Kelvin, w.Pressure)
		if at := slices.Index(superFamilies, w.Family); at >= 0 {
			o.Family = superconductors.Family(at)
		} else {
			fault = errors.Join(fault, fmt.Errorf("%w: a family called %q", ErrMaterial, w.Family))
		}
		var err error
		o.Low, o.High, err = ReadRange(w.Kelvin)
		of := take(w)
		if len(w.Of) > 0 && len(of) == 0 {
			err = errors.Join(err, fmt.Errorf("%w: the table has no %v", ErrMaterial, w.Of))
		}
		if fault = errors.Join(fault, err, reported(&o, of, in.Built)); fault != nil {
			faults = errors.Join(faults, fmt.Errorf("%s: %w", w.Name, fault))
		}
		out.All = append(out.All, o)
	}
	type sample struct {
		year   int
		family superconductors.Family
	}
	years := map[sample][]float64{}
	for i, r := range table {
		switch {
		case r.Kelvin.Digits == 0:
			out.Zero++
		case r.Year == 0:
			out.Undated++
		case !gone[i]:
			of := sample{r.Year, superFamily(r.Holds)}
			years[of] = append(years[of], r.Kelvin.Float())
		}
	}
	for of, kelvin := range years {
		slices.Sort(kelvin)
		out.Years = append(out.Years, superconductors.Year{Year: of.year, Family: of.family, Kelvin: kelvin})
	}
	slices.SortFunc(out.Years, func(a, b superconductors.Year) int {
		return cmp.Or(cmp.Compare(a.Year, b.Year), cmp.Compare(a.Family, b.Family))
	})
	return out, faults
}

// SuperPassages is what is said of the superconductors with words of their own, each
// passage once.
func SuperPassages(of superconductors.Atlas) map[string]passage.Passage {
	said := map[string]passage.Passage{}
	for _, o := range of.All {
		if o.Words.Article != "" {
			said[o.Words.Article+": "+o.Words.Text()] = o.Words
		}
	}
	return said
}

// reported gives a superconductor its reports, its fields and its structure.
func reported(o *superconductors.One, of []SuperReport, built map[string]string) error {
	many := map[string]int{}
	for _, r := range of {
		o.Reports = append(o.Reports, superconductors.Report{Year: r.Year, Kelvin: r.Kelvin})
		if r.Field.Digits > 0 {
			o.Fields = append(o.Fields, r.Field)
		}
		if r.Built != "" && r.Built != superNoCrystal {
			many[r.Built]++
		}
	}
	bySize := func(a, b figures.Decimal) int { return cmp.Compare(a.Float(), b.Float()) }
	slices.SortStableFunc(o.Reports, func(a, b superconductors.Report) int {
		return cmp.Or(bySize(a.Kelvin, b.Kelvin), cmp.Compare(a.Year, b.Year))
	})
	slices.SortStableFunc(o.Fields, bySize)
	if len(many) == 0 {
		return nil
	}
	names := slices.Sorted(maps.Keys(many))
	most := slices.MaxFunc(names, func(a, b string) int { return cmp.Or(cmp.Compare(many[a], many[b]), cmp.Compare(b, a)) })
	if o.Built = built[most]; o.Built == "" {
		return fmt.Errorf("%w: no words for a structure called %q", ErrMaterial, most)
	}
	return nil
}
