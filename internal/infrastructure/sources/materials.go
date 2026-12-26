package sources

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/facts"
	"inkmatter/internal/domain/figures"
	"inkmatter/internal/domain/materials"
	"inkmatter/internal/domain/passage"
)

// ErrMaterial is a material written down with something its source does not say.
var ErrMaterial = errors.New("not what the source has")

// Said is where something of a material was read: pieces of a page's wikitext,
// each written down as it stands there.
type Said struct {
	Page string
	Says []string
}

// Written is the list of materials as it is kept by hand: what is shown beside the
// words of the source it came from. Pages are the revisions read, Crystals the
// files of the open database by number with their SHA-256.
type Written struct {
	Pages     map[string]int64
	Crystals  map[string]string
	Materials []WrittenMaterial
}

// WrittenMaterial is one of them.
type WrittenMaterial struct {
	Key, Name, Formula, Family, Element string
	Words                               passage.Passage
	// Box is the page whose data box has the figures of other kinds; an element's
	// are its own.
	Box       string
	Structure WrittenStructure
	Figures   []WrittenFigure
}

// WrittenStructure is where its atoms are: Kind is a structure in kinds with Atoms
// the elements in it or else Crystal is a file's number. Apart is how far
// neighbours are in place of the edges.
type WrittenStructure struct {
	Kind, Crystal  string
	Name, Note, By string
	Atoms          []string
	Edge, Edge2    string
	Apart          string
	Times          [3]int
	Joined         bool
	Said
}

// WrittenFigure is one figure.
type WrittenFigure struct {
	Of, Value, Unit, Note string
	Said
}

var (
	families = []string{"metals", "semiconductors", "oxides", "salts", "ceramics", "minerals", "carbon", "plastics"}
	measures = map[string]facts.Kind{
		"density": facts.Density, "hardness": facts.Hardness, "melting": facts.Melting, "conductivity": facts.Conductivity, "gap": facts.Gap, "refraction": facts.Refraction,
		"resistivity": facts.Resistivity, "mobility": facts.Mobility, "stiffness": facts.Stiffness, "absorbs": facts.Absorbs, "absorbs from": facts.AbsorbsFrom, "curie": facts.Curie, "across": facts.Across,
	}
)

// centred are the places of a cell with an atom at each corner and in the middle
// of each face.
var centred = [][3]float64{{0, 0, 0}, {0, .5, .5}, {.5, 0, .5}, {.5, .5, 0}}

// quarters are the middles of the eight smaller cubes of a cell.
var quarters = append(moved(centred, .25), [][3]float64{{.75, .75, .75}, {.75, .25, .25}, {.25, .75, .25}, {.25, .25, .75}}...)

func moved(places [][3]float64, by float64) (out [][3]float64) {
	for _, p := range places {
		out = append(out, [3]float64{p[0] + by, p[1] + by, p[2] + by})
	}
	return out
}

// kinds are the structures whose places follow from their names: for each element
// in turn, where its atoms are.
var kinds = map[string]struct {
	shape  materials.Shape
	places [][][3]float64
}{
	"face-centred":            {materials.Cubic, [][][3]float64{centred}},
	"body-centred":            {materials.Cubic, [][][3]float64{{{0, 0, 0}, {.5, .5, .5}}}},
	"diamond":                 {materials.Cubic, [][][3]float64{append(slices.Clone(centred), moved(centred, .25)...)}},
	"zinc blende":             {materials.Cubic, [][][3]float64{centred, moved(centred, .25)}},
	"halite":                  {materials.Cubic, [][][3]float64{centred, {{.5, 0, 0}, {.5, .5, .5}, {0, 0, .5}, {0, .5, 0}}}},
	"fluorite":                {materials.Cubic, [][][3]float64{centred, quarters}},
	"caesium chloride":        {materials.Cubic, [][][3]float64{{{0, 0, 0}}, {{.5, .5, .5}}}},
	"cuprite":                 {materials.Cubic, [][][3]float64{moved(centred, .25), {{0, 0, 0}, {.5, .5, .5}}}},
	"tungsten carbide":        {materials.Hexagonal, [][][3]float64{{{0, 0, 0}}, {{1. / 3, 2. / 3, .5}}}},
	"diboride":                {materials.Hexagonal, [][][3]float64{{{0, 0, 0}}, {{1. / 3, 2. / 3, .5}, {2. / 3, 1. / 3, .5}}}},
	"body-centred tetragonal": {materials.Tetragonal, [][][3]float64{{{0, 0, 0}, {.5, .5, .5}}}},
	"double close-packed":     {materials.Hexagonal, [][][3]float64{{{0, 0, 0}, {1. / 3, 2. / 3, .25}, {0, 0, .5}, {2. / 3, 1. / 3, .75}}}},
	"close-packed":            {materials.Hexagonal, [][][3]float64{{{0, 0, 0}, {1. / 3, 2. / 3, .5}}}},
	"graphite":                {materials.Hexagonal, [][][3]float64{{{0, 0, 0}, {1. / 3, 2. / 3, 0}, {0, 0, .5}, {2. / 3, 1. / 3, .5}}}},
	"sheet":                   {materials.Sheet, [][][3]float64{{{0, 0, 0}, {1. / 3, 2. / 3, 0}}}},
	"football":                {materials.Molecule, [][][3]float64{{{0, 0, 0}}}},
}

// Materials are the materials written down, each figure held to its source: pages
// are the wikitexts by title and crystals the files by number.
func Materials(in Written, pages, crystals map[string]string, table *elements.Table) (out []materials.Material, unread, faults error) {
	for _, w := range in.Materials {
		m := materials.Material{Key: w.Key, Name: w.Name, Formula: w.Formula, Element: w.Element, Words: w.Words}
		fault := func(what string, err error) {
			if err != nil {
				faults = errors.Join(faults, fmt.Errorf("%s: %s: %w", w.Name, what, err))
			}
		}
		at := slices.Index(families, w.Family)
		if at < 0 {
			fault(w.Family, ErrMaterial)
		}
		m.Family = materials.Family(at)
		var err error
		m.Structure, err = w.Structure.read(pages, crystals)
		fault("structure", err)
		for _, f := range w.Figures {
			of, known := measures[f.Of]
			if !known {
				fault(f.Of, ErrMaterial)
			}
			fault(f.Of, f.holds(pages, f.Value, f.Note))
			m.Figures = append(m.Figures, facts.Fact{Of: of, Value: f.Value, Unit: f.Unit, Note: f.Note})
		}
		for _, e := range table.All {
			if e.Symbol == w.Element && m.Family != materials.Carbon {
				m = completed(m, ofElement(e))
			}
		}
		if w.Box != "" {
			all, passed := boxed(boxOf(pages[w.Box]))
			if passed != nil {
				unread = errors.Join(unread, fmt.Errorf("%s: %w", w.Name, passed))
			}
			m = completed(m, all)
		}
		out = append(out, m)
	}
	return out, unread, faults
}

// Passages are what is said of the materials with words of their own, by name.
func Passages(of []materials.Material) map[string]passage.Passage {
	said := map[string]passage.Passage{}
	for _, m := range of {
		if m.Element == "" {
			said[m.Name] = m.Words
		}
	}
	return said
}

// numbers in a wikitext or in what is shown; raised ones are powers of ten.
var (
	digits  = regexp.MustCompile(`\d[\d,]*(?:\.\d+)?`)
	powered = regexp.MustCompile(`10([⁰¹²³⁴-⁹]+)`)
)

// bare is a number's digits with neither its point nor the noughts at its ends:
// what is left when only a power of ten may differ.
func bare(number string) string {
	return strings.Trim(strings.NewReplacer(",", "", ".", "").Replace(number), "0")
}

// holds checks that each piece is on the page and that every number shown is in
// one of them.
func (s Said) holds(pages map[string]string, shown ...string) (faults error) {
	page, ok := pages[s.Page]
	if !ok {
		return fmt.Errorf("%w: no page %s", ErrMaterial, s.Page)
	}
	var has []string
	for _, piece := range s.Says {
		if !strings.Contains(page, piece) {
			faults = errors.Join(faults, fmt.Errorf("%w: %s does not say %q", ErrMaterial, s.Page, piece))
		}
		for _, n := range digits.FindAllString(piece, -1) {
			has = append(has, bare(n))
		}
	}
	all := strings.Join(s.Says, " ")
	for _, text := range shown {
		for _, p := range powered.FindAllStringSubmatch(text, -1) {
			if !strings.Contains(all, "e"+figures.Lowered(p[1])) {
				faults = errors.Join(faults, fmt.Errorf("%w: %s", ErrMaterial, p[0]))
			}
		}
		for _, n := range digits.FindAllString(powered.ReplaceAllString(text, ""), -1) {
			if !slices.Contains(has, bare(n)) {
				faults = errors.Join(faults, fmt.Errorf("%w: %s is not in %q", ErrMaterial, n, all))
			}
		}
	}
	return faults
}

func (w WrittenStructure) read(pages, crystals map[string]string) (materials.Structure, error) {
	s := materials.Structure{Name: w.Name, Times: w.Times, Joined: w.Joined, Note: w.Note, By: w.By}
	if w.Crystal != "" {
		err := crystal(crystals[w.Crystal], &s)
		return s, err
	}
	kind, ok := kinds[w.Kind]
	if !ok || len(kind.places) != len(w.Atoms) {
		return s, fmt.Errorf("%w: %s of %v", ErrMaterial, w.Kind, w.Atoms)
	}
	s.Shape = kind.shape
	for i, places := range kind.places {
		for _, at := range places {
			s.Atoms = append(s.Atoms, materials.Atom{Element: w.Atoms[i], At: at})
		}
	}
	if err := w.holds(pages, w.Edge, w.Edge2, w.Apart, w.Note); err != nil {
		return s, err
	}
	for text, into := range map[string]*figures.Decimal{w.Edge: &s.A, w.Edge2: &s.C} {
		if text != "" {
			var err error
			if *into, err = figures.Parse(text); err != nil {
				return s, err
			}
		}
	}
	if w.Apart != "" {
		apart, err := figures.Parse(w.Apart)
		if err != nil {
			return s, err
		}
		s.A = apart
		if s.Shape == materials.Sheet { // whose edge joins every second atom
			s.A = figures.Near(apart.Float()*math.Sqrt(3), apart.Count())
		}
	}
	return s, nil
}

// free is what the open database writes over a file that anybody may use; some
// others say that they are for scientists alone (REQUIREMENTS.md OQ-3).
const free = "All data on this site have been placed in the public domain by the\n# contributors."

var (
	narrower = regexp.MustCompile(`(?i)scientific\s+(#\s*)?community`)
	field    = regexp.MustCompile(`(?m)^(_\S+)[ \t]+(\S+)`)
	turned   = regexp.MustCompile(`(?m)^ *([-+xyz/0-9]+,[-+xyz/0-9]+,[-+xyz/0-9]+)\s*$`)
	atom     = regexp.MustCompile(`(?m)^([A-Z][a-z]?)\d*\s+[A-Z][a-z]?\d?[-+]\d?(?:\s+\d+\s+[a-z])?\s+([-.\d/]+)\s+([-.\d/]+)\s+([-.\d/]+)\s`)
	part     = regexp.MustCompile(`([-+]?)([xyz]|\d+/\d+|\d+)`)
	loose    = regexp.MustCompile(`\(\d+\)`) // how far off the last digits may be
)

// crystal reads a file of the open database: its edges and every place its atoms
// have by its symmetry.
func crystal(file string, s *materials.Structure) error {
	file = loose.ReplaceAllString(strings.ReplaceAll(file, "\r", ""), "")
	if !strings.Contains(file, free) || narrower.MatchString(file) {
		return fmt.Errorf("%w: a crystal's file that is not free to use", ErrMaterial)
	}
	has := map[string]string{}
	for _, m := range field.FindAllStringSubmatch(file, -1) {
		has[m[1]] = m[2]
	}
	if has["_cell_angle_gamma"] != "120" || has["_cell_length_a"] != has["_cell_length_b"] {
		return fmt.Errorf("%w: a cell that is not hexagonal", ErrMaterial)
	}
	s.Shape = materials.Hexagonal
	for name, into := range map[string]*figures.Decimal{"_cell_length_a": &s.A, "_cell_length_c": &s.C} {
		of, err := figures.Parse(has[name])
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		*into = of.Shift(2) // ångströms to picometres
	}
	ways := turned.FindAllStringSubmatch(file, -1)
	for _, a := range atom.FindAllStringSubmatch(file, -1) {
		if a[1] == "H" {
			continue
		}
		var at [3]float64
		for i, text := range a[2:] {
			at[i] = parted(text)
		}
		for _, way := range ways {
			place := at
			for i, sum := range strings.Split(way[1], ",") {
				place[i] = wrapped(added(sum, at))
			}
			if !slices.ContainsFunc(s.Atoms, func(b materials.Atom) bool { return b.Element == a[1] && same(b.At, place) }) {
				s.Atoms = append(s.Atoms, materials.Atom{Element: a[1], At: place})
			}
		}
	}
	if len(s.Atoms) == 0 {
		return fmt.Errorf("%w: a crystal with no atoms", ErrMaterial)
	}
	slices.SortStableFunc(s.Atoms, func(a, b materials.Atom) int { return strings.Compare(a.Element, b.Element) })
	return nil
}

// parted is a number that may be written as a fraction.
func parted(text string) float64 {
	over, under, ok := strings.Cut(text, "/")
	a, _ := strconv.ParseFloat(over, 64)
	if ok {
		b, _ := strconv.ParseFloat(under, 64)
		return a / b
	}
	return a
}

// added is a sum such as -x+y+1/3 at a place.
func added(sum string, at [3]float64) (total float64) {
	for _, m := range part.FindAllStringSubmatch(sum, -1) {
		v := 0.0
		if i := strings.Index("xyz", m[2]); i >= 0 {
			v = at[i]
		} else {
			v = parted(m[2])
		}
		if m[1] == "-" {
			v = -v
		}
		total += v
	}
	return total
}

const hair = 1e-3 // how alike two places are that a file writes to four digits

// wrapped is a part of an edge brought between 0 and 1.
func wrapped(v float64) float64 {
	v -= math.Floor(v)
	if 1-v < hair {
		return 0
	}
	return v
}

func same(a, b [3]float64) bool {
	for i := range a {
		if d := math.Abs(a[i] - b[i]); d > hair && 1-d > hair {
			return false
		}
	}
	return true
}
