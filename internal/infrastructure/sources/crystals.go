package sources

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"

	"inkmatter/internal/domain/crystals"
	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/facts"
	"inkmatter/internal/domain/figures"
	"inkmatter/internal/domain/materials"
	"inkmatter/internal/domain/passage"
)

// WrittenCrystals is the list of compositions as it is kept by hand. Pages are the
// revisions read and Files the files of the open database with their SHA-256.
type WrittenCrystals struct {
	Pages        map[string]int64
	Files        map[string]string
	Compositions []WrittenComposition
}

// WrittenComposition is one substance; Weighs is how many atoms of each element
// its formula has.
type WrittenComposition struct {
	Key, Name, Formula, Of string
	Weighs                 string // its formula, plain
	Words                  passage.Passage
	Forms                  []WrittenForm
}

// WrittenForm is one crystal. Its figures are those of the material held under the
// key Held, those of the box of the article Box or Figures. Its atoms are the held
// material's, those of a File or laid by the name of a structure as a material's
// are; one with none of them is not drawn and Why says for what reason.
type WrittenForm struct {
	Key, Name, System, Article string
	Held, Box                  string
	Figures                    []WrittenFigure
	File                       string
	Laid                       *WrittenStructure
	Times                      [3]int
	Metal                      bool
	By, Note, Why              string
	Entry                      string // of the held material's file
}

// Crystals are the compositions written down with the figures and the atoms of
// their forms (FR-160 to FR-162, FR-203).
func Crystals(in WrittenCrystals, held []materials.Material, pages, files map[string]string, table *elements.Table) (out crystals.Atlas, unread, faults error) {
	for _, w := range in.Compositions {
		c := crystals.Composition{Key: w.Key, Name: w.Name, Formula: w.Formula, Of: w.Of, Words: w.Words}
		for _, one := range w.Forms {
			f, passed, err := one.read(w.Weighs, held, pages, files, table)
			if passed != nil {
				unread = errors.Join(unread, fmt.Errorf("%s: %w", one.Name, passed))
			}
			if err != nil {
				faults = errors.Join(faults, fmt.Errorf("%s: %s: %w", w.Name, one.Name, err))
			}
			c.Forms = append(c.Forms, f)
		}
		out.Compositions = append(out.Compositions, c)
	}
	return out, unread, faults
}

// CrystalWords are what is said of each composition, to be held to its article.
func CrystalWords(all crystals.Atlas) map[string]passage.Passage {
	said := map[string]passage.Passage{}
	for _, c := range all.Compositions {
		said[c.Name] = c.Words
	}
	return said
}

func (w WrittenForm) read(formula string, held []materials.Material, pages, files map[string]string, table *elements.Table) (f crystals.Form, unread, err error) {
	f = crystals.Form{Key: w.Key, Name: w.Name, System: w.System, Article: w.Article, By: w.By, Note: w.Note, Metal: w.Metal, Entry: w.Entry}
	var laid materials.Structure
	switch at := slices.IndexFunc(held, func(m materials.Material) bool { return m.Key == w.Held }); {
	case at >= 0:
		f.Figures, laid = slices.Clone(held[at].Figures), held[at].Structure
		f.By, f.Note = cmp.Or(w.By, laid.By), cmp.Or(w.Note, laid.Note)
	case w.Held != "":
		return f, nil, fmt.Errorf("%w: no material %s", ErrMaterial, w.Held)
	case w.Box != "":
		f.Figures, unread = boxed(boxOf(pages[w.Box]))
	}
	f.Figures = slices.DeleteFunc(f.Figures, func(f facts.Fact) bool {
		return f.Of == facts.AlsoCalled || f.Of == facts.Number || f.Of == facts.MolarMass
	})
	for _, g := range w.Figures {
		of, known := measures[g.Of]
		if !known {
			return f, unread, fmt.Errorf("%w: %s", ErrMaterial, g.Of)
		}
		if err := g.holds(pages, g.Value, g.Note); err != nil {
			return f, unread, err
		}
		f.Figures = append(f.Figures, facts.Fact{Of: of, Value: g.Value, Unit: g.Unit, Note: g.Note})
	}
	switch {
	case w.File != "":
		f.Entry = strings.TrimSuffix(w.File, ".cif")
		f.Cell, err = cellOf(files[w.File])
		if err != nil {
			return f, unread, err
		}
		f.Cell.Times = w.Times
	case w.Laid != nil:
		if laid, err = w.Laid.read(pages, nil); err != nil {
			return f, unread, err
		}
		fallthrough
	default:
		switch laid.Shape {
		case materials.Undrawn:
			if w.Why == "" {
				return f, unread, fmt.Errorf("%w: no structure and no reason", ErrMaterial)
			}
			f.Note = w.Why
			return f, unread, nil
		case materials.Sheet, materials.Molecule:
			f.Structure = &laid
			return f, unread, nil
		}
		f.Cell = squared(laid)
	}
	f.Pairs = pairsOf(f.Cell, table)
	return f, unread, w.check(&f, formula, table)
}

// squared is a structure's cell with all its edges and angles written out.
func squared(s materials.Structure) *crystals.Cell {
	right, wide := figures.Decimal{Digits: 90}, figures.Decimal{Digits: 120}
	c := crystals.Cell{Edges: [3]figures.Decimal{s.A, s.A, s.C}, Angles: [3]figures.Decimal{right, right, right}, Atoms: s.Atoms, Times: s.Times}
	switch s.Shape {
	case materials.Cubic:
		c.Edges[2] = s.A
	case materials.Hexagonal:
		c.Angles[2] = wide
	}
	return &c
}

// pairsOf are the elements of a cell that are joined: two that give their electrons are not and a
// non-metal is to its like only where the two are a pair, as sulfur in pyrite.
func pairsOf(c *crystals.Cell, table *elements.Table) (out []crystals.Pair) {
	const loose = 1.2 // times the covalent radii, that a stretched join is still one
	radius := map[string]float64{}
	var all []string
	for _, a := range c.Atoms {
		if _, has := radius[a.Element]; has {
			continue
		}
		for _, e := range table.All {
			if e.Symbol == a.Element {
				r, _ := figures.Parse(firstNumber.FindString(e.Figures[elements.Radius].Text))
				radius[a.Element] = r.Float()
			}
		}
		all = append(all, a.Element)
	}
	slices.Sort(all)
	for i, a := range all {
		for _, b := range all[i:] {
			if a != b || len(all) == 1 || a == "S" {
				if positive[a] && positive[b] && len(all) > 1 || a != b && carbonate[a] && carbonate[b] {
					continue
				}
				out = append(out, crystals.Pair{A: a, B: b, Within: math.Round((radius[a] + radius[b]) * loose)})
			}
		}
	}
	return out
}

// positive are the elements of the compositions that stand apart from one another
// with the others between; carbonate the two that stand near each other
// in calcite with an oxygen between.
var (
	positive    = map[string]bool{"Al": true, "Si": true, "Ti": true, "Ca": true, "Fe": true, "Zn": true, "Sn": true}
	carbonate   = map[string]bool{"C": true, "Ca": true}
	firstNumber = regexp.MustCompile(`\d+(?:\.\d+)?`)
)

// check holds a form's cell to its formula, its system and its density (FR-203).
func (w WrittenForm) check(f *crystals.Form, formula string, table *elements.Table) error {
	want, has := parsed(formula), map[string]int{}
	grams := 0.0
	for _, a := range f.Cell.Atoms {
		has[a.Element]++
		for _, e := range table.All {
			if e.Symbol == a.Element {
				grams += middle(e.Figures[elements.Weight])
			}
		}
	}
	per := 0
	for e, n := range want {
		if per == 0 {
			per = has[e] / n
		}
		if has[e] != per*n || per == 0 {
			return fmt.Errorf("%w: %v to a cell of %s", ErrMaterial, has, formula)
		}
	}
	if len(has) != len(want) {
		return fmt.Errorf("%w: %v to a cell of %s", ErrMaterial, has, formula)
	}
	if got := systemOf(f.Cell); !strings.HasPrefix(w.System, got) && (got != "hexagonal" || w.System != "trigonal") {
		return fmt.Errorf("%w: a %s cell, not %s", ErrMaterial, got, w.System)
	}
	// Grams in a mole over the cube of picometres: Avogadro's number is exact.
	const toKilograms = 1e-3 / 6.02214076e23 / 1e-36
	dense := grams * toKilograms / f.Cell.Volume()
	least, most := 0.0, 0.0
	if d, ok := facts.Find(f.Figures, facts.Density); ok {
		least, most = ends(d)
	} else if w.Laid == nil { // a cell laid from an article's own edges is that article's
		return fmt.Errorf("%w: no density to hold it to, it has %.0f", ErrMaterial, dense)
	}
	if most > 0 && (dense < least*(1-nearby) || dense > most*(1+nearby)) {
		return fmt.Errorf("%w: its cell weighs %.0f kg/m³, not %.0f to %.0f", ErrMaterial, dense, least, most)
	}
	return nil
}

// systemOf is the system the edges and the angles of a cell allow.
func systemOf(c *crystals.Cell) string {
	alike := func(a, b figures.Decimal) bool { return math.Abs(a.Float()-b.Float()) < hair*b.Float() }
	right, wide := figures.Decimal{Digits: 90}, figures.Decimal{Digits: 120}
	level := alike(c.Angles[0], right) && alike(c.Angles[1], right)
	square := alike(c.Edges[0], c.Edges[1])
	switch {
	case level && square && alike(c.Angles[2], wide):
		return "hexagonal"
	case level && alike(c.Angles[2], right) && square && alike(c.Edges[1], c.Edges[2]):
		return "cubic"
	case level && alike(c.Angles[2], right) && square:
		return "tetragonal"
	case level && alike(c.Angles[2], right):
		return "orthorhombic"
	}
	return "triclinic"
}
