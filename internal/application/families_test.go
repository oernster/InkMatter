package application_test

import (
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "inkmatter/internal/application"
	"inkmatter/internal/domain/facts"
	"inkmatter/internal/domain/materials"
	"inkmatter/testkit"
)

// leastMaterials is how many the atlas has at the least.
const leastMaterials = 200

// FR-201: at least 200 materials stand by family, each family with one of its own
// drawn on its tile.
func TestTheFamilies(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Materials)
	page := d.TheFamilies()
	many := 0
	for _, f := range page.Tiles {
		many += f.Many
		if len(f.Solid.Model.Balls) == 0 && !f.Chain {
			t.Errorf("nothing is drawn for %s", f.Name)
		}
	}
	same(t, "all of them", many, len(testkit.Sources().Materials))
	same(t, "enough", many >= leastMaterials, true)
	has(t, page.Title, atlas.Count(many)+" materials in 8 families")
	same(t, "the families", labels(page.Tiles, func(f FamilyTile) string { return f.Name }),
		"Metals; Semiconductors; Oxides; Salts; Carbides, nitrides, borides; Minerals; Carbon; Plastics and fibres")
	same(t, "nothing asked", page.Asks, "")
	same(t, "salt on the front page", d.TheFront().Solid.Name, "Sodium chloride")

	d.OpenFamily(int(materials.Carbon))
	list := d.TheFamily()
	same(t, "a family", list.Name+", "+list.Many, "Carbon, 4 of them")
	same(t, "by name", labels(list.Of, func(l Listing) string { return l.Name + " " + l.Figure }),
		"C₆₀ fullerene 1,650 kg/m³; Diamond 3,515 kg/m³; Graphene 0.762 mg/m²; Graphite 2,266 kg/m³")
	for family, want := range map[materials.Family]string{
		materials.Metals: "Aluminium: melts at 933.47 K", materials.Semiconductors: "Zinc oxide: gap 3.2 eV", materials.Minerals: "Talc: hardness 1",
	} {
		d.OpenFamily(int(family))
		has(t, labels(d.TheFamily().Of, func(l Listing) string { return l.Name + ": " + l.Figure }), want)
	}
}

// FR-201: from a material its family's list is one step back and the families two.
func TestTheWayBackFromAMaterial(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenMaterial(called(t, "Graphite"))
	same(t, "led to", d.Inner(), true)
	d.First()
	same(t, "its family", d.TheFamily().Name, "Carbon")
	same(t, "the one looked at", d.TheFamily().Of[d.TheFamily().Chosen].Name, "Graphite")
	same(t, "led to as well", d.Inner(), true)
	d.First()
	same(t, "the families", d.Page().Materials.View, AllMaterials)
	same(t, "the first page", d.Inner(), false)
}

// FR-202, FR-203: every figure of a material stands under its heading; a gap says
// whether it is direct.
func TestEveryFigureOfAMaterial(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenMaterial(called(t, "Zinc oxide"))
	d.Everything()
	page := d.TheMaterialSheet()
	same(t, "the page", page.Name+", "+page.Symbol+", "+page.Under+", "+page.Back, "Zinc oxide, ZnO, Every figure its source gives, Its atoms")
	same(t, "the headings", labels(page.Groups, func(g atlas.Group) string { return g.Title }), "Crystal; Weight; Heat; Electricity and magnetism; Light; Chemistry; Name and history")
	has(t, sheet(page.Groups), "Band gap: 3.2 eV direct", "Edge: 324.95 pm a", "Edge: 520.69 pm c", "Density: 5,600 kg/m³", "Electrons' mobility: 180 cm²/(V·s)")

	d.OpenMaterial(called(t, "Graphene")) // whose edge its own page alone has
	has(t, sheet(d.TheMaterialSheet().Groups), "Repeats every: about 246 pm")
	d.OpenMaterial(called(t, "Polyethylene")) // which has none at all
	same(t, "no structure", d.TheMaterial().Built == nil, true)
	same(t, "nor drawn", d.TheMaterial().Drawn, false)
	has(t, d.TheMaterial().Note, "not drawn")
	d.OpenMaterial(called(t, "Beryl"))
	same(t, "as its source calls it", rows(d.TheMaterial().Built), "Built as hexagonal")
}

func sheet(of []atlas.Group) string {
	return labels(of, func(g atlas.Group) string {
		return labels(g.Rows, func(r atlas.Row) string { return strings.TrimSpace(r.Label + ": " + r.Value + " " + r.Note) })
	})
}

// FR-202: the first page has no more than six figures and no kind twice where
// there are more to show.
func TestTheForemostFigures(t *testing.T) {
	t.Parallel()
	d := opened()
	for i, m := range d.Materials {
		d.OpenMaterial(i)
		if n := len(d.TheMaterial().Rows); n > 6 || n < min(2, len(m.Figures)) {
			t.Errorf("%s shows %d of its %d figures", m.Name, n, len(m.Figures))
		}
	}
}

func bars(p RankedPage) string {
	return labels(p.Bars, func(b Bar) string { return b.Name + " " + b.Value })
}

func choice(t *testing.T, p RankedPage) RankChoice {
	t.Helper()
	for _, c := range p.By {
		if c.On {
			return c
		}
	}
	t.Error("no figure is chosen")
	return RankChoice{}
}

// FR-204: a family's materials stand in order of a figure, those without it are
// counted and a figure is changed by its button.
func TestRankedByAFigure(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Materials)
	d.OpenFamily(int(materials.Semiconductors))
	d.Rank(false)
	page := d.TheRanking()
	same(t, "the title", page.Title, "Semiconductors by band gap")
	same(t, "the first", bars(page)[:len("Indium antimonide 0.17 eV")], "Indium antimonide 0.17 eV")
	before, _, _ := strings.Cut(bars(page), "; Silicon ")
	has(t, before, "Germanium 0.67 eV")
	same(t, "the longest", page.Bars[len(page.Bars)-1].Size, 1.0)
	same(t, "the light we see", page.Seen[0] > 0 && page.Seen[0] < page.Seen[1], true)
	same(t, "all there", len(page.Bars) < d.TheFamilies().Tiles[materials.Semiconductors].Many, true)
	has(t, strings.Join(page.Notes, " "), "smaller than its own energy.", "Without this figure: ")
	same(t, "chosen", choice(t, page).Label, "Band gap")

	d.RankBy(int(facts.Mobility))
	page = d.TheRanking()
	same(t, "by another", page.Title, "Semiconductors by electrons' mobility")
	same(t, "no light on it", page.Seen, [2]float64{})
	d.First()
	same(t, "the way back", d.Page().Materials.View, AllMaterials)

	d.Rank(true)
	page = d.TheRanking()
	same(t, "all of them", page.Title, "All materials by melting point")
	has(t, bars(page), "Mercury 234.3210 K; ", "Tungsten 3,695 K")
	d.RankBy(int(facts.Hardness))
	has(t, bars(d.TheRanking()), "Diamond 10")
	d.RankBy(int(facts.Mobility)) // which few of them all have
	same(t, "the figure most have", choice(t, d.TheRanking()).By, d.TheRanking().By[0].By)

	d.OpenFamily(int(materials.Carbon))
	d.Rank(false)
	has(t, strings.Join(d.TheRanking().Notes, " "), "Graphene is a sheet")
}

// FR-006: a family, a ranking and a sheet are kept as bookmarks by name.
func TestBookmarksOfTheFamilies(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Materials)
	d.OpenFamily(int(materials.Oxides))
	has(t, d.Head().Credit, "Wikipedia")
	d.Keep()
	d.Rank(false)
	has(t, d.Head().Credit, "conditions are on its material's page")
	d.Keep()
	d.OpenMaterial(called(t, "Beryl"))
	same(t, "no author of a structure", d.Head().Credit, "Figures and words: Wikipedia, CC BY-SA 4.0.")
	d.Everything()
	d.Keep()
	all, _ := d.Bookmarks()
	same(t, "their names", labels(all, func(l atlas.Listed) string { return l.Name }), "Beryl, every figure; Oxides by melting point; Oxides")
}

// FR-201: the arrows go by the family.
func TestTheArrowsGoByFamily(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenMaterial(called(t, "Sodium chloride"))
	d.Move(1)
	same(t, "the next salt", d.TheMaterial().Name, "Sodium fluoride")
}

// FR-082: two whose atoms are not drawn say so side by side; one of many elements
// says how many.
func TestTwoThatAreNotDrawn(t *testing.T) {
	t.Parallel()
	has(t, compared(beside(t, "Beryl", "Kaolinite")), "4 elements | 4 elements", "Atoms lie in: not checked | not checked", "Repeats every: not checked | not checked")
	has(t, compared(beside(t, "Calcite", "Dolomite")), "calcium, carbon and oxygen | 4 elements")

	d := opened()
	d.OpenMaterial(called(t, "Beryl"))
	page := d.FamilyAsking(int(materials.Carbon), 1)
	same(t, "a family asked of", page.Name+": "+page.Asks, "Carbon: Which material beside beryl?")
	same(t, "none of it chosen", page.Chosen, 0)
}
