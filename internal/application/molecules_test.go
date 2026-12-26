package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/story"

	. "inkmatter/internal/application"
	"inkmatter/internal/domain/facts"
	"inkmatter/internal/domain/molecules"
	"inkmatter/testkit"
)

// about is all that a page of words says.
func about(v story.View) string {
	return labels(v.Body, func(b story.Block) string { return b.Text })
}

// moleculeCalled is the place of a molecule by its name.
func moleculeCalled(t *testing.T, name string) int {
	t.Helper()
	i := slices.IndexFunc(testkit.Sources().Molecules.All, func(m molecules.Molecule) bool { return m.Name == name })
	if i < 0 {
		t.Fatalf("there is no %s", name)
	}
	return i
}

// FR-190: at least a hundred, water, glucose and caffeine among them, with a key of
// the colours of the atoms on the page.
func TestTheMolecules(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Molecules)
	p := d.TheMolecules()
	if len(p.Of) < 100 {
		t.Errorf("only %d molecules", len(p.Of))
	}
	first, key := d.MoleculesLeaf(p.Of[:15])
	names := labels(first, func(m MoleculeDrawn) string { return m.Name })
	has(t, names, "Water", "Glucose", "Caffeine")
	same(t, "the key", labels(key, func(a AtomKind) string { return a.Symbol + " " + a.Name }), "H hydrogen; C carbon; N nitrogen; O oxygen; S sulfur")
	same(t, "over it", d.Head().Title+", "+d.Head().Kind, "Molecules, Worked out")
	has(t, d.Head().Credit, "PubChem", "worked out by its force field")
	same(t, "one with other elements", func() string {
		_, key := d.MoleculesLeaf([]int{moleculeCalled(t, "Tetrafluoroethylene")})
		return labels(key, func(a AtomKind) string { return a.Name })
	}(), "carbon; fluorine")
	d.MoleculesByFamily()
	title, families := d.TheMoleculeFamilies()
	same(t, "the families", title, "By family")
	same(t, "how many", len(families), int(molecules.Families))
	same(t, "the last has all", families[len(families)-1].Many, len(p.Of))
	d.OpenMolecules(molecules.Vitamins)
	p = d.TheMolecules()
	same(t, "a family", p.Title, "Vitamins")
	d.OpenMolecule(p.Of[2])
	same(t, "its place in its family", d.TheMolecule().Place, "3 of "+atlas.Count(len(p.Of)))
	d.Move(-1)
	d.Move(-1)
	d.Move(-1)
	one := d.TheMolecule()
	same(t, "the first of it", one.Earlier || !one.Later, false)
	d.First()
	same(t, "the family's list again", d.TheMolecules().Title, "Vitamins")
	same(t, "with the one last looked at", d.TheMolecules().Chosen, 0)
	d.Show(Front)
	d.Show(Molecules)
	same(t, "opened again", d.TheMolecules().Title, "Molecules to know")
}

func grouped(all []atlas.Group) string {
	return labels(all, func(g atlas.Group) string {
		return g.Title + ": " + strings.ReplaceAll(labels(g.Rows, func(r atlas.Row) string { return strings.TrimSpace(r.Label+" "+r.Note) + " " + r.Value }), ";", ",")
	})
}

// FR-191, FR-192: caffeine has its molar mass, its 24 atoms and the lengths of its
// joins, said to be worked out.
func TestOneMolecule(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenMolecule(moleculeCalled(t, "Caffeine"))
	p := d.TheMolecule()
	same(t, "the page", p.Name+", "+p.Formula, "Caffeine, C₈H₁₀N₄O₂")
	same(t, "its figures", grouped(p.Groups), "Molecule: Molar mass worked out 194.19 g/mol, Atoms 24, Joins 25, Family alkaloids; "+
		"Lengths of its joins, worked out: Carbon to carbon single 143 pm, Carbon to carbon double 137 pm, Carbon to nitrogen single 137 to 146 pm, "+
		"Carbon to nitrogen double 132 pm, Carbon to oxygen double 123 to 124 pm, Carbon to hydrogen single 108 to 109 pm; "+
		"Figures: Density 1,230 kg/m³, Melts at anhydrous 235 to 238 °C, Boils at not known")
	has(t, p.Caption, "worked out")
	has(t, p.Note, "no letter are carbon")
	has(t, d.Head().Credit, "Shape: PubChem", "worked out", "Wikipedia")
	same(t, "nothing lacks", p.Why, "")
	same(t, "the article", d.Article(), "Caffeine")
	before := p.Model.Balls[0]
	d.TurnMolecule()
	p = d.TheMolecule()
	same(t, "it is turned", p.Model.Balls[0] == before, false)
	has(t, p.Caption, "worked out")
	d.TurnMolecule()
	same(t, "and back", d.TheMolecule().Model.Balls[0], before)
	d.OpenMolecule(moleculeCalled(t, "Penicillin G"))
	has(t, grouped(d.TheMolecule().Groups), "4 sorts more with every figure")
	d.MoleculeFigures()
	has(t, grouped(d.TheMoleculeSheet().Groups), "Nitrogen to hydrogen", "Carbon to sulfur", "PubChem's number 5904", "Its shape's number")
	d.OpenMolecule(moleculeCalled(t, "Water"))
	same(t, "one with all its letters", d.TheMolecule().Note, "")
}

// FR-191: one that does not boil says what it does instead.
func TestWhatItDoesInstead(t *testing.T) {
	t.Parallel()
	d := opened()
	told := 0
	for i, m := range testkit.Sources().Molecules.All {
		_, boils := facts.Find(m.Figures, facts.Boiling)
		_, sublimes := facts.Find(m.Figures, facts.Sublimes)
		if boils || !sublimes {
			continue
		}
		told++
		d.OpenMolecule(i)
		has(t, grouped(d.TheMolecule().Groups), "Sublimes at")
	}
	if told == 0 {
		t.Error("none sublimes")
	}
}

// FR-193: a molecule with no computed shape has its structural formula alone and
// says why.
func TestAMoleculeWithNoShape(t *testing.T) {
	t.Parallel()
	d := opened()
	for name, why := range map[string]string{"Lycopene": "too many of its joins", "Boric acid": "one of its elements", "Hydrogen": "gives no shape"} {
		d.OpenMolecule(moleculeCalled(t, name))
		p := d.TheMolecule()
		same(t, name, p.Shaped || len(p.Model.Balls) > 0 || len(p.Skeleton.Corners) == 0, false)
		has(t, p.Why, why, "shape")
		has(t, d.Head().Credit, "Drawing: PubChem")
		same(t, "its lengths", strings.Contains(grouped(p.Groups), "Lengths"), false)
		d.MoleculeFigures()
		same(t, "its shape's number", strings.Contains(grouped(d.TheMoleculeSheet().Groups), "shape's number"), false)
	}
}

// FR-006, FR-014, FR-100: each page of molecules is bookmarked, found and written
// about by its name.
func TestMoleculesAreKept(t *testing.T) {
	t.Parallel()
	d := opened()
	names := []string{}
	keep := func(open func()) {
		open()
		d.Keep()
		kept, _ := d.Bookmarks()
		names = append(names, kept[0].Name+" "+d.NotesLabel()+" "+d.Article()+" "+d.Head().Kind)
	}
	d.Show(Molecules)
	keep(func() {})
	keep(d.MoleculesByFamily)
	keep(func() { d.OpenMolecules(molecules.Scents) })
	keep(func() { d.OpenMolecule(moleculeCalled(t, "Vanillin")) })
	keep(d.MoleculeFigures)
	same(t, "their names", strings.Join(names, "; "), "Molecules to know   Worked out; Families of molecules   Worked out; Scents and flavours   Worked out; "+
		"Vanillin Notes Vanillin Measured; Vanillin, every figure Notes Vanillin Measured")
	d.Look(d.Find("menthol").Rows[0].At)
	same(t, "found", d.TheMolecule().Name, "Menthol")
	bad := opened(Page{Subject: Molecules, Molecules: MoleculesAt{View: OneMolecule, Of: 9999}})
	bad.Return(0)
	same(t, "a place that is not there", bad.Page().Molecules, MoleculesAt{})
	d.Show(Molecules)
	has(t, about(d.Figures()), "Nobody measured it", "standard atomic weights", "PubChem")
	same(t, "the tile", d.TheFront().Molecules.Name, "Caffeine")
}
