package sources

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"

	"remarkablepro-common/domain/figures"
	"remarkablepro-common/domain/solid"
	"remarkablepro-common/infrastructure/cif"

	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/facts"
	"inkmatter/internal/domain/materials"
	"remarkablepro-common/domain/passage"
	"remarkablepro-common/infrastructure/wikibox"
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
	shape  solid.Shape
	places [][][3]float64
}{
	"face-centred":            {solid.Cubic, [][][3]float64{centred}},
	"body-centred":            {solid.Cubic, [][][3]float64{{{0, 0, 0}, {.5, .5, .5}}}},
	"diamond":                 {solid.Cubic, [][][3]float64{append(slices.Clone(centred), moved(centred, .25)...)}},
	"zinc blende":             {solid.Cubic, [][][3]float64{centred, moved(centred, .25)}},
	"halite":                  {solid.Cubic, [][][3]float64{centred, {{.5, 0, 0}, {.5, .5, .5}, {0, 0, .5}, {0, .5, 0}}}},
	"fluorite":                {solid.Cubic, [][][3]float64{centred, quarters}},
	"caesium chloride":        {solid.Cubic, [][][3]float64{{{0, 0, 0}}, {{.5, .5, .5}}}},
	"cuprite":                 {solid.Cubic, [][][3]float64{moved(centred, .25), {{0, 0, 0}, {.5, .5, .5}}}},
	"tungsten carbide":        {solid.Hexagonal, [][][3]float64{{{0, 0, 0}}, {{1. / 3, 2. / 3, .5}}}},
	"diboride":                {solid.Hexagonal, [][][3]float64{{{0, 0, 0}}, {{1. / 3, 2. / 3, .5}, {2. / 3, 1. / 3, .5}}}},
	"body-centred tetragonal": {solid.Tetragonal, [][][3]float64{{{0, 0, 0}, {.5, .5, .5}}}},
	"double close-packed":     {solid.Hexagonal, [][][3]float64{{{0, 0, 0}, {1. / 3, 2. / 3, .25}, {0, 0, .5}, {2. / 3, 1. / 3, .75}}}},
	"close-packed":            {solid.Hexagonal, [][][3]float64{{{0, 0, 0}, {1. / 3, 2. / 3, .5}}}},
	"graphite":                {solid.Hexagonal, [][][3]float64{{{0, 0, 0}, {1. / 3, 2. / 3, 0}, {0, 0, .5}, {2. / 3, 1. / 3, .5}}}},
	"sheet":                   {solid.Sheet, [][][3]float64{{{0, 0, 0}, {1. / 3, 2. / 3, 0}}}},
	"football":                {solid.Molecule, [][][3]float64{{{0, 0, 0}}}},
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
			all, passed := boxed(wikibox.Material(pages[w.Box]))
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

func (w WrittenStructure) read(pages, crystals map[string]string) (solid.Structure, error) {
	s := solid.Structure{Name: w.Name, Times: w.Times, Joined: w.Joined, Note: w.Note, By: w.By}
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
			s.Atoms = append(s.Atoms, solid.Atom{Element: w.Atoms[i], At: at})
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
		if s.Shape == solid.Sheet { // whose edge joins every second atom
			s.A = figures.Near(apart.Float()*math.Sqrt(3), apart.Count())
		}
	}
	return s, nil
}

// crystal reads a file of the open database whose cell is hexagonal, without its
// hydrogen (C-8).
func crystal(file string, s *solid.Structure) error {
	c, err := cellOf(file, hydrogen)
	if err != nil {
		return err
	}
	if c.System() != solid.HexagonalCell {
		return fmt.Errorf("%w: a cell that is not hexagonal", ErrMaterial)
	}
	s.Shape, s.A, s.C, s.Atoms = solid.Hexagonal, c.Edges[0], c.Edges[2], c.Atoms
	return nil
}

const hydrogen = "H"

// cellOf is the cell of a file of the open database but for the atoms of an element
// left out. One whose places are filled in part is refused, since no page shows how
// full a place is.
func cellOf(file, out string) (*solid.Cell, error) {
	e, err := cif.Read(file)
	if err != nil {
		return nil, errors.Join(ErrMaterial, err)
	}
	c := e.Cell
	c.Atoms = slices.DeleteFunc(c.Atoms, func(a solid.Atom) bool { return a.Element == out })
	for _, a := range c.Atoms {
		if a.Fills() != 1 {
			return nil, fmt.Errorf("%w: %s fills %v of a place", ErrMaterial, a.Element, a.Part)
		}
	}
	return &c, nil
}
