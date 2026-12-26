package application

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"inkmatter/internal/domain/facts"
	"inkmatter/internal/domain/materials"
)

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

const notChecked = "not checked"

var (
	sorts = [materials.Shapes]string{materials.Undrawn: "a solid", materials.Cubic: "a solid", materials.Hexagonal: "a solid", materials.Tetragonal: "a solid", materials.Sheet: "a sheet one atom thick", materials.Molecule: "a molecule"}
	lies  = [materials.Shapes]string{materials.Undrawn: notChecked, materials.Cubic: "cubes", materials.Sheet: "hexagons", materials.Molecule: "a ball"}
)

// lying is how the atoms are arranged. Quartz's cell has the edges of a
// hexagonal one though its atoms turn by threes.
func lying(m *materials.Material) string {
	if s := m.Structure.Shape; s == materials.Hexagonal || s == materials.Tetragonal {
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
		rows[0].Values[i], rows[1].Values[i], rows[2].Values[i] = d.elementsIn(m), lying(m), d.repeats(m)
		switch m.Structure.Shape {
		case materials.Molecule:
			rows[2].Values[i] = "does not repeat"
		case materials.Undrawn:
			rows[2].Values[i] = notChecked
		}
	}
	page.Rows = rows[:]
	for q := range facts.Across + 1 {
		page.Rows = append(page.Rows, both(q, pair)...)
	}
	return page
}

// mostOfKind is how many rows a kind of figure may take.
const mostOfKind = 2

// both are the rows of a kind of figure that both materials have.
func both(q facts.Kind, pair [2]*materials.Material) (out []Unlike) {
	var of [2][]facts.Fact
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
		return []Unlike{{Label: kinds[q].label, Why: why}}
	}
	for n := range min(mostOfKind, max(len(of[0]), len(of[1]))) {
		r := Unlike{Label: kinds[q].label}
		for i, all := range of {
			f := all[min(n, len(all)-1)]
			r.Values[i] = f.String()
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

// inFormula is an element's symbol in a formula.
var inFormula = regexp.MustCompile(`[A-Z][a-z]?`)

// mostNamed is how many elements are named in one place.
const mostNamed = 3

// elementsIn are the elements a material is made of, by its formula; their number
// where they are many.
func (d *Desk) elementsIn(m *materials.Material) string {
	var made []string
	for _, s := range inFormula.FindAllString(m.Formula, -1) {
		if name := d.elementCalled(s).Lower(); !slices.Contains(made, name) {
			made = append(made, name)
		}
	}
	if len(made) > mostNamed {
		return fmt.Sprintf("%d elements", len(made))
	}
	last := len(made) - 1
	if last == 0 {
		return made[0]
	}
	return strings.Join(made[:last], ", ") + " and " + made[last]
}
