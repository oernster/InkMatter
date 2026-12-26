package application

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/solid"

	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/facts"
	"inkmatter/internal/domain/materials"
	"remarkablepro-common/domain/passage"
)

// MaterialsView is a page about the materials.
type MaterialsView int

const (
	AllMaterials MaterialsView = iota
	OneMaterial
	TwoMaterials
	OneFamily
	RankedMaterials
	AllOfMaterial
	materialsViews
)

// MaterialsAt is where the reader is among the materials: the one chosen and
// the one beside it when two are compared, the family whose list was opened and what
// the materials are ranked by, all of them where Whole says so.
type MaterialsAt struct {
	View     MaterialsView
	Of, Also int
	Family   materials.Family
	Whole    bool
	By       facts.Kind
}

// usableMaterials is p with whatever does not hold put back to the start.
func (d *Desk) usableMaterials(p MaterialsAt) MaterialsAt {
	if _, ranked := rankedIn[p.By]; !ranked || p.Family < 0 || p.Family >= materials.Families || p.Of < 0 || p.Of >= len(d.Materials) || p.Also < 0 || p.Also >= len(d.Materials) || p.View < 0 || p.View >= materialsViews {
		return MaterialsAt{}
	}
	return p
}

func (d *Desk) material() *materials.Material { return &d.Materials[d.page.Materials.Of] }

// wordsOf are what is said of a material: its element's when it is of one.
func (d *Desk) wordsOf(m *materials.Material) passage.Passage {
	if m.Element != "" {
		return d.Book.Elements[m.Element]
	}
	return m.Words
}

// Solid is a material ready to be drawn.
type Solid struct {
	At            int
	Name, Formula string
	Shape         solid.Shape
	Model         solid.Model
}

func (d *Desk) solid(i int) Solid {
	m := &d.Materials[i]
	return Solid{At: i, Name: m.Name, Formula: m.Formula, Shape: m.Structure.Shape, Model: m.Structure.Model()}
}

// within is a material's name inside a sentence.
func within(m *materials.Material) string {
	if strings.HasPrefix(m.Name, "C₆₀") {
		return m.Name
	}
	return strings.ToLower(m.Name[:1]) + m.Name[1:]
}

// OpenMaterial shows a material's own page.
func (d *Desk) OpenMaterial(i int) {
	d.page.Subject, d.page.Materials.Of, d.page.Materials.View = Materials, i, OneMaterial
}

// BesideMaterial puts a material in one of the two places of a comparison.
func (d *Desk) BesideMaterial(which, i int) {
	at := &d.page.Materials
	if which == 0 {
		at.Of = i
	} else {
		at.Also = i
	}
	at.View = TwoMaterials
}

// AtomKind is an element among the atoms drawn, by its symbol and name.
type AtomKind struct{ Symbol, Name string }

// MaterialPage is one material (FR-080 to FR-083).
type MaterialPage struct {
	Solid
	Words          string
	Built, Rows    []atlas.Row // its structure and what was measured of it
	Atoms          []AtomKind
	Note           string // of the drawing
	Lacks          string // conditions its sources leave out
	Drawn          bool   // its atoms are
	Place          string
	Earlier, Later bool
}

const (
	ballsNote   = "The balls show where the atoms are, not how big they are."
	undrawnNote = "No published structure of it was checked, so its atoms are not drawn."
	lacksNote   = "Where no condition stands beside a figure, its source gives none."
)

// TheMaterial is the page of the material chosen.
func (d *Desk) TheMaterial() MaterialPage {
	i, m := d.page.Materials.Of, d.material()
	of := d.families[m.Family]
	in := slices.Index(of, i)
	page := MaterialPage{
		Solid: d.solid(i), Words: d.wordsOf(m).Text(), Built: d.structure(m), Note: ballsNote,
		Place: fmt.Sprintf("%d of %d", in+1, len(of)), Earlier: in > 0, Later: in < len(of)-1, Drawn: m.Structure.Shape != solid.Undrawn,
	}
	if !page.Drawn {
		page.Note = undrawnNote
	}
	for _, f := range foremost(m.Figures) {
		page.Rows = append(page.Rows, stated(f))
		if f.Note == "" {
			page.Lacks = lacksNote
		}
	}
	for _, s := range d.madeOf(m) {
		page.Atoms = append(page.Atoms, AtomKind{s, d.elementCalled(s).Name})
	}
	if m.Formula == iceFormula && m.Structure.Shape == solid.Hexagonal {
		page.Note += " Only the oxygens are drawn: a hydrogen lies between each two, in one of two places."
	}
	return page
}

const iceFormula = "H₂O"

// madeOf are the symbols of the elements drawn, each once.
func (d *Desk) madeOf(m *materials.Material) (out []string) {
	for _, a := range m.Structure.Atoms {
		if len(out) == 0 || out[len(out)-1] != a.Element {
			out = append(out, a.Element)
		}
	}
	return out
}

func (d *Desk) elementCalled(symbol string) elements.Element {
	z := 1
	for d.Table.Of(z).Symbol != symbol {
		z++
	}
	return d.Table.Of(z)
}

const picometres = " pm"

// structure says what repeats and how often.
func (d *Desk) structure(m *materials.Material) []atlas.Row {
	s := &m.Structure
	if s.Shape == solid.Undrawn {
		return builtAs(m)
	}
	edge := atlas.Row{Label: "Edge", Note: s.Note, Value: d.repeats(m)}
	made := fmt.Sprintf("%s, %d atoms to a cell", s.Name, len(s.Atoms))
	switch s.Shape {
	case solid.Cubic:
		edge.Value += ", all alike"
	case solid.Hexagonal, solid.Tetragonal:
		edge.Label = "Edges"
		if m.Formula == iceFormula {
			made = fmt.Sprintf("%s, %d molecules to a cell", s.Name, len(s.Atoms))
		}
	case solid.Sheet:
		edge.Label = "Repeats every"
		made = "a sheet one atom thick"
	case solid.Molecule:
		edge.Label = "Neighbours apart"
		made = fmt.Sprintf("a molecule of %d atoms", len(s.Model().Balls))
	}
	edge.Short = edge.Value
	return []atlas.Row{edge, atlas.Plain("Built as", made)}
}

// longestBuilt is the longest name of a structure, in letters, a first page has.
const longestBuilt = 60

// builtAs is what a source calls the structure of a material whose atoms are not
// drawn; one too long for a line is on the page of every figure.
func builtAs(m *materials.Material) []atlas.Row {
	f, ok := facts.Find(m.Figures, facts.Built)
	if !ok || utf8.RuneCountInString(f.Value) > longestBuilt {
		return nil
	}
	return []atlas.Row{stated(f)}
}

// repeats is how often a structure does, along each edge that differs.
func (d *Desk) repeats(m *materials.Material) string {
	s := &m.Structure
	switch s.Shape {
	case solid.Cubic:
		return s.A.String() + picometres
	case solid.Hexagonal, solid.Tetragonal:
		return s.A.String() + " and " + s.C.String() + picometres
	}
	return "about " + s.A.String() + picometres
}
