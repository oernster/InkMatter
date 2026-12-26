package application

import (
	"fmt"
	"strings"

	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/materials"
	"inkmatter/internal/domain/passage"
)

// MaterialsView is a page about the materials.
type MaterialsView int

const (
	AllMaterials MaterialsView = iota
	OneMaterial
	TwoMaterials
	materialsViews
)

// MaterialsAt is where the reader is among the materials: the one chosen and
// the one beside it when two are compared.
type MaterialsAt struct {
	View     MaterialsView
	Of, Also int
}

// usableMaterials is p with whatever does not hold put back to the start.
func (d *Desk) usableMaterials(p MaterialsAt) MaterialsAt {
	if p.Of < 0 || p.Of >= len(d.Materials) || p.Also < 0 || p.Also >= len(d.Materials) || p.View < 0 || p.View >= materialsViews {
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
	Shape         materials.Shape
	Model         materials.Model
}

func (d *Desk) solid(i int) Solid {
	m := &d.Materials[i]
	return Solid{At: i, Name: m.Name, Formula: m.Formula, Shape: m.Structure.Shape, Model: m.Structure.Model()}
}

// Shelf is a family of materials.
type Shelf struct {
	Name string
	Of   []Solid
}

// FamilyNames are what the families are called.
var FamilyNames = [materials.Families]string{"Carbon", "Semiconductors", "Metals", "Compounds"}

// ShelvesPage is the page of every material. Asks is a question the next one
// tapped answers.
type ShelvesPage struct {
	Shelves []Shelf
	Asks    string
}

// Shelves are the materials by family (FR-080).
func (d *Desk) Shelves() (page ShelvesPage) {
	for f, name := range FamilyNames {
		s := Shelf{Name: name}
		for i, m := range d.Materials {
			if m.Family == materials.Family(f) {
				s.Of = append(s.Of, d.solid(i))
			}
		}
		page.Shelves = append(page.Shelves, s)
	}
	return page
}

// ShelvesAsking are the materials with the question whose place the next one
// tapped takes: 0 for the first of two and 1 for the second.
func (d *Desk) ShelvesAsking(which int) ShelvesPage {
	at := d.page.Materials
	other := at.Of
	if which == 0 {
		other = at.Also
	}
	page := d.Shelves()
	page.Asks = "Which material beside " + within(&d.Materials[other]) + "?"
	return page
}

// within is a material's name inside a sentence.
func within(m *materials.Material) string {
	if strings.HasPrefix(m.Name, "C₆₀") {
		return m.Name
	}
	return strings.ToLower(m.Name)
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

// measures are how each is written.
var measures = [materials.Measures]string{
	materials.Density: "Density", materials.Hardness: "Hardness", materials.Melting: "Melts at", materials.Conductivity: "Conducts heat",
	materials.Gap: "Band gap", materials.Refraction: "Bends light", materials.Resistivity: "Resistivity", materials.Mobility: "Electrons' mobility",
	materials.Stiffness: "Stiffness", materials.Absorbs: "Takes up light", materials.AbsorbsFrom: "Takes up light from", materials.Curie: "Magnetic below", materials.Across: "Across",
}

func quantity(f materials.Figure) string { return strings.TrimSpace(f.Value + " " + f.Unit) }

// AtomKind is an element among the atoms drawn, by its symbol and name.
type AtomKind struct{ Symbol, Name string }

// MaterialPage is one material (FR-080 to FR-083).
type MaterialPage struct {
	Solid
	Words          string
	Built, Rows    []Row // its structure and what was measured of it
	Atoms          []AtomKind
	Note           string // of the drawing
	Lacks          string // conditions its sources leave out
	Place          string
	Earlier, Later bool
}

const (
	ballsNote = "The balls show where the atoms are, not how big they are."
	lacksNote = "Where no condition stands beside a figure, its source gives none."
)

// TheMaterial is the page of the material chosen.
func (d *Desk) TheMaterial() MaterialPage {
	i, m := d.page.Materials.Of, d.material()
	page := MaterialPage{
		Solid: d.solid(i), Words: d.wordsOf(m).Text(), Built: d.structure(m), Note: ballsNote,
		Place: fmt.Sprintf("%d of %d", i+1, len(d.Materials)), Earlier: i > 0, Later: i < len(d.Materials)-1,
	}
	for _, f := range m.Figures {
		page.Rows = append(page.Rows, Row{Label: measures[f.Of], Note: f.Note, Value: quantity(f), Short: quantity(f)})
		if f.Note == "" {
			page.Lacks = lacksNote
		}
	}
	for _, s := range d.madeOf(m) {
		page.Atoms = append(page.Atoms, AtomKind{s, d.elementCalled(s).Name})
	}
	if m.Formula == iceFormula && m.Structure.Shape == materials.Hexagonal {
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
func (d *Desk) structure(m *materials.Material) []Row {
	s := &m.Structure
	edge := Row{Label: "Edge", Note: s.Note, Value: d.repeats(m)}
	made := fmt.Sprintf("%s, %d atoms to a cell", s.Name, len(s.Atoms))
	switch s.Shape {
	case materials.Cubic:
		edge.Value += ", all alike"
	case materials.Hexagonal:
		edge.Label = "Edges"
		if m.Formula == iceFormula {
			made = fmt.Sprintf("%s, %d molecules to a cell", s.Name, len(s.Atoms))
		}
	case materials.Sheet:
		edge.Label = "Repeats every"
		made = "a sheet one atom thick"
	case materials.Molecule:
		edge.Label = "Neighbours apart"
		made = fmt.Sprintf("a molecule of %d atoms", len(s.Model().Balls))
	}
	edge.Short = edge.Value
	return []Row{edge, row("Built as", made)}
}

// repeats is how often a structure does, along each edge that differs.
func (d *Desk) repeats(m *materials.Material) string {
	s := &m.Structure
	switch s.Shape {
	case materials.Cubic:
		return s.A.String() + picometres
	case materials.Hexagonal:
		return s.A.String() + " and " + s.C.String() + picometres
	}
	return "about " + s.A.String() + picometres
}

// Unlike is a figure of two materials side by side: Why is said in their place
// when the two cannot be compared (FR-082).
type Unlike struct {
	Label  string
	Values [2]string
	Why    string
}

// MaterialsPage is two materials side by side.
type MaterialsPage struct {
	Solids [2]Solid
	Sorts  [2]string // what each is
	Rows   []Unlike
	Note   string
}

var (
	sorts = [materials.Shapes]string{"a solid", "a solid", "a sheet one atom thick", "a molecule"}
	lies  = [materials.Shapes]string{"cubes", "hexagons", "hexagons", "a ball"}
)

// lying is how the atoms are arranged. Quartz's cell has the edges of a
// hexagonal one though its atoms turn by threes.
func lying(m *materials.Material) string {
	if m.Structure.Shape == materials.Hexagonal {
		return m.Structure.Name + " cells"
	}
	return lies[m.Structure.Shape]
}

// MaterialsCompared is the page of two materials.
func (d *Desk) MaterialsCompared() MaterialsPage {
	at := d.page.Materials
	pair := [2]*materials.Material{&d.Materials[at.Of], &d.Materials[at.Also]}
	page := MaterialsPage{Note: "A figure only one of them has stands on its own page."}
	rows := [3]Unlike{{Label: "Made of"}, {Label: "Atoms lie in"}, {Label: "Repeats every"}}
	for i, m := range pair {
		page.Solids[i], page.Sorts[i] = d.solid([2]int{at.Of, at.Also}[i]), sorts[m.Structure.Shape]
		var made []string
		for _, s := range d.madeOf(m) {
			made = append(made, d.elementCalled(s).Lower())
		}
		if m.Formula == iceFormula {
			made = []string{"hydrogen", "oxygen"}
		}
		rows[0].Values[i], rows[1].Values[i], rows[2].Values[i] = strings.Join(made, " and "), lying(m), d.repeats(m)
		if m.Structure.Shape == materials.Molecule {
			rows[2].Values[i] = "does not repeat"
		}
	}
	page.Rows = rows[:]
	for q := range materials.Measures {
		page.Rows = append(page.Rows, both(q, pair)...)
	}
	return page
}

// both are the rows of a measure that both materials have.
func both(q materials.Measure, pair [2]*materials.Material) (out []Unlike) {
	var of [2][]materials.Figure
	for i, m := range pair {
		for _, f := range m.Figures {
			if f.Of == q {
				of[i] = append(of[i], f)
			}
		}
	}
	if len(of[0]) == 0 || len(of[1]) == 0 {
		return nil
	}
	if why := unlike(pair, of[0][0].Unit != of[1][0].Unit); why != "" {
		return []Unlike{{Label: measures[q], Why: why}}
	}
	for n := range max(len(of[0]), len(of[1])) {
		r := Unlike{Label: measures[q]}
		for i, all := range of {
			f := all[min(n, len(all)-1)]
			r.Values[i] = quantity(f)
			if f.Note != "" {
				r.Values[i] += ", " + f.Note
			}
		}
		out = append(out, r)
	}
	return out
}

// unlike says why a sheet's figure and a solid's are not compared.
func unlike(pair [2]*materials.Material, units bool) string {
	sheet, solid := pair[0], pair[1]
	if solid.Structure.Shape == materials.Sheet {
		sheet, solid = solid, sheet
	}
	if sheet.Structure.Shape != materials.Sheet || solid.Structure.Shape == materials.Sheet {
		return ""
	}
	if units {
		return fmt.Sprintf("Not compared: %s's is for each cubic metre, %s's for each square metre.", within(solid), within(sheet))
	}
	return "Not compared: a sheet's figure rests on a thickness agreed for it, a solid's does not."
}
