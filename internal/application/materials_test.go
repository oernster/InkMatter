package application_test

import (
	"strings"
	"testing"

	. "inkmatter/internal/application"
	"inkmatter/testkit"
)

// called is the place of a material.
func called(t *testing.T, name string) int {
	t.Helper()
	for i, m := range testkit.Sources().Materials {
		if m.Name == name {
			return i
		}
	}
	t.Fatalf("there is no %s", name)
	return 0
}

// FR-080: the materials stand by family.
func TestTheShelves(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Materials)
	same(t, "the shelves", labels(d.Shelves().Shelves, func(s Shelf) string {
		return s.Name + ": " + labels(s.Of, func(m Solid) string { return m.Name })
	}), "Carbon: Diamond; Graphite; Graphene; C₆₀ fullerene; "+
		"Semiconductors: Silicon; Germanium; Gallium arsenide; Gallium nitride; "+
		"Metals: Copper; Aluminium; Iron; Titanium; "+
		"Compounds: Sodium chloride; Magnesium oxide; Quartz; Ice")
	same(t, "nothing asked", d.Shelves().Asks, "")
	same(t, "salt on the front page", d.TheFront().Solid.Name, "Sodium chloride")
}

// FR-081: a material's page has its structure and each figure with its condition.
func TestOneMaterial(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenMaterial(called(t, "Diamond"))
	p := d.TheMaterial()
	same(t, "the page", p.Name+", "+p.Formula+", "+p.Place, "Diamond, C, 1 of 16")
	same(t, "the figures", labels(append(p.Built, p.Rows...), func(r Row) string { return strings.TrimSpace(r.Label + ": " + r.Value + " " + r.Note) }),
		"Edge: 356.707 pm, all alike at 20 °C; Built as: cubic, 8 atoms to a cell; Density: 3,515 kg/m³ near room temperature; "+
			"Hardness: 10 on Mohs' scale; Conducts heat: 900 to 2,300 W/(m·K); Band gap: 5.47 eV; Bends light: 2.418 at 500 nm; Resistivity: 10¹¹ to 10¹⁸ Ω·m")
	same(t, "the atoms", p.Atoms[0], AtomKind{Symbol: "C", Name: "Carbon"})
	same(t, "what is left out", p.Lacks != "", true)
	has(t, p.Words, "highest hardness")
	same(t, "the article", d.Article(), "Diamond")
	d.Move(-1)
	same(t, "none before", d.TheMaterial().Name, "Diamond")
	d.Move(1)
	same(t, "the next", d.TheMaterial().Name, "Graphite")

	for name, want := range map[string]string{
		"Graphite": "Edges: 246.14 and 670.94 pm; Built as: hexagonal, 4 atoms to a cell", "Graphene": "Repeats every: about 246 pm; Built as: a sheet one atom thick",
		"C₆₀ fullerene": "Neighbours apart: about 140 pm; Built as: a molecule of 60 atoms", "Ice": "Edges: 450.6 and 734.6 pm; Built as: hexagonal, 4 molecules to a cell",
	} {
		d.OpenMaterial(called(t, name))
		p = d.TheMaterial()
		same(t, name, labels(p.Built, func(r Row) string { return r.Label + ": " + r.Value }), want)
	}
	d.OpenMaterial(called(t, "Ice"))
	has(t, d.TheMaterial().Note, "Only the oxygens are drawn")
	d.OpenMaterial(called(t, "Iron"))
	same(t, "a metal's words", d.TheMaterial().Words, testkit.Sources().Book.Elements["Fe"].Text())
	same(t, "nothing left out of ice", func() string { d.OpenMaterial(called(t, "Ice")); return d.TheMaterial().Lacks }(), "")
}

func beside(t *testing.T, one, two string) MaterialsPage {
	t.Helper()
	d := opened()
	d.OpenMaterial(called(t, one))
	d.BesideMaterial(1, called(t, two))
	return d.MaterialsCompared()
}

func compared(p MaterialsPage) string {
	return labels(p.Rows, func(u Unlike) string { return u.Label + ": " + u.Values[0] + " | " + u.Values[1] + u.Why })
}

// FR-082: two materials side by side; a sheet's figure is not set against a
// solid's.
func TestTwoMaterials(t *testing.T) {
	t.Parallel()
	p := beside(t, "Diamond", "Graphene")
	same(t, "the sorts", p.Sorts[0]+", "+p.Sorts[1], "a solid, a sheet one atom thick")
	same(t, "the rows", compared(p), "Made of: carbon | carbon; Atoms lie in: cubes | hexagons; Repeats every: 356.707 pm | about 246 pm; "+
		"Density:  | Not compared: diamond's is for each cubic metre, graphene's for each square metre.; "+
		"Conducts heat:  | Not compared: a sheet's figure rests on a thickness agreed for it, a solid's does not.")
	has(t, compared(beside(t, "Graphene", "Graphite")), "Not compared: graphite's is for each cubic metre", "hexagons | hexagonal cells")
	has(t, compared(beside(t, "Ice", "C₆₀ fullerene")), "hydrogen and oxygen | carbon", "hexagonal cells | a ball", "450.6 and 734.6 pm | does not repeat")
	has(t, compared(beside(t, "Quartz", "Copper")), "trigonal cells", "12 W/(m·K), along the c axis, 300 K | 401 W/(m·K)", "6.8 W/(m·K), across it, 300 K | 401 W/(m·K)")
	has(t, compared(beside(t, "Graphene", "Graphene")), "0.762 mg/m² | 0.762 mg/m²")

	has(t, compared(beside(t, "Graphene", "Copper")), "Conducts heat:  | Not compared")

	d := opened()
	d.OpenMaterial(called(t, "Iron"))
	d.BesideMaterial(1, called(t, "C₆₀ fullerene"))
	same(t, "the first's place", d.ShelvesAsking(0).Asks, "Which material beside C₆₀ fullerene?")
	same(t, "the second's", d.ShelvesAsking(1).Asks, "Which material beside iron?")
	d.BesideMaterial(0, called(t, "Copper"))
	same(t, "the first changed", d.MaterialsCompared().Solids[0].Name, "Copper")
}

func TestMaterialsThatDoNotHold(t *testing.T) {
	t.Parallel()
	d := opened(Page{Subject: Materials, Materials: MaterialsAt{Of: 99}}, Page{Subject: Materials, Materials: MaterialsAt{View: OneMaterial, Of: 3}})
	d.Return(0)
	same(t, "the first", d.Page().Materials, MaterialsAt{})
	d.Return(1)
	same(t, "one that holds", d.TheMaterial().Name, "C₆₀ fullerene")
}
