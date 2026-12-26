package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/solid"

	"inkmatter/internal/domain/molecules"
)

// MoleculesView is a page about molecules.
type MoleculesView int

const (
	AllMolecules MoleculesView = iota // those of the family chosen
	MoleculeFamilies
	OneMolecule
	AllOfMolecule
	moleculesViews
)

// MoleculesAt is where the reader is among them: the one chosen, the family whose
// list was opened and whether the shape shows its side.
type MoleculesAt struct {
	View   MoleculesView
	Of     int
	Family molecules.Family
	Side   bool
}

// MoleculesTile is what stands on the subject's tile.
type MoleculesTile struct{ Solid }

// moleculesTopic is the desk as this subject uses it.
type moleculesTopic struct{ *Desk }

func (t moleculesTopic) Heading() string { return Molecules.String() }

func (t moleculesTopic) Basis() string {
	if at := t.page.Molecules.View; at == AllMolecules || at == MoleculeFamilies {
		return workedOut
	}
	return measured
}

func (t moleculesTopic) Credits() string {
	const pubchem, wikipedia = "PubChem, National Library of Medicine", " Figures: Wikipedia, CC BY-SA 4.0."
	switch at := t.page.Molecules; {
	case at.View == AllMolecules || at.View == MoleculeFamilies:
		return "Shapes: " + pubchem + ", worked out by its force field."
	case t.molecule().Lacks != molecules.Shaped:
		return "Drawing: " + pubchem + "." + wikipedia
	}
	return "Shape: " + pubchem + ", worked out." + wikipedia
}

func (t moleculesTopic) Reading() string {
	if at := t.page.Molecules.View; at == AllMolecules || at == MoleculeFamilies {
		return ""
	}
	return t.molecule().Article
}

func (t moleculesTopic) Mend(p *Page) {
	at := &p.Molecules
	if at.View < 0 || at.View >= moleculesViews || at.Of < 0 || at.Of >= len(t.Molecules.All) || at.Family < 0 || at.Family >= molecules.Families {
		*at = MoleculesAt{}
	}
}

func (t moleculesTopic) Enter() { t.OpenMolecules(molecules.Every) }
func (t moleculesTopic) Lead()  { t.page.Molecules.View = AllMolecules }

func (t moleculesTopic) Step(n int) {
	of := t.Molecules.Of(t.page.Molecules.Family)
	if i := slices.Index(of, t.page.Molecules.Of) + n; i >= 0 && i < len(of) {
		t.page.Molecules.Of, t.page.Molecules.Side = of[i], false
	}
}

const (
	toKnow        = "Molecules to know"
	familiesTitle = "By family"
)

func (t moleculesTopic) Called() string {
	switch at := t.page.Molecules; at.View {
	case MoleculeFamilies:
		return "Families of molecules"
	case OneMolecule:
		return t.molecule().Name
	case AllOfMolecule:
		return t.molecule().Name + ", every figure"
	default:
		return moleculeFamilies[at.Family]
	}
}

func (t moleculesTopic) Matter() (atlas.Thing, bool) {
	at := t.page.Molecules.View
	return atlas.Thing{Key: "molecule/" + t.molecule().Key, Name: t.molecule().Name, Sort: "Molecule"}, at == OneMolecule || at == AllOfMolecule
}

func (t moleculesTopic) Entries() (all []atlas.Findable[Page]) {
	for i, m := range t.Molecules.All {
		all = append(all, atlas.Findable[Page]{Name: m.Name, Under: "Molecule, " + m.Formula, Also: append([]string{m.Formula}, m.Also...),
			Page: Page{Subject: Molecules, Molecules: MoleculesAt{View: OneMolecule, Of: i}}})
	}
	return all
}

func (t moleculesTopic) Behind() (heading string, words []string) {
	return "Molecules: shapes worked out, figures measured", []string{
		"The shapes and the structural formulas are from PubChem of the National Library of Medicine. Its computers worked each shape out with a force field. Nobody measured it and a molecule bends into others.",
		"The lengths of the joins are taken from those shapes, so they were worked out too. The balls show where the atoms are, not how big they are.",
		"The molar mass is worked out here from the standard atomic weights. It agrees with PubChem's.",
		"The other figures are from Wikipedia's articles, under CC BY-SA 4.0. They are of the substance, not of one molecule. Where a condition is not given, the source gives none.",
	}
}

func (d *Desk) molecule() *molecules.Molecule { return &d.Molecules.All[d.page.Molecules.Of] }

// moleculeFamilies are the names of the families; Every has the name of the list of
// all.
var moleculeFamilies = [molecules.Families]string{
	molecules.Every: toKnow, molecules.Gases: "Gases", molecules.Acids: "Water and acids", molecules.Hydrocarbons: "Hydrocarbons", molecules.Solvents: "Alcohols and solvents",
	molecules.Sugars: "Sugars", molecules.AminoAcids: "Amino acids", molecules.Life: "Molecules of life", molecules.Vitamins: "Vitamins", molecules.Medicines: "Medicines",
	molecules.Alkaloids: "Alkaloids", molecules.Scents: "Scents and flavours", molecules.Pigments: "Pigments", molecules.Polymers: "Units of plastics",
}

// MoleculeDrawn is a molecule ready to be drawn: its shape, else its structural
// formula.
type MoleculeDrawn struct {
	Solid
	Skeleton molecules.Skeleton
	Shaped   bool
}

func (d *Desk) moleculeDrawn(i int, side bool) MoleculeDrawn {
	m := &d.Molecules.All[i]
	of := MoleculeDrawn{Solid: Solid{At: i, Name: m.Name, Formula: m.Formula}, Skeleton: m.Skeleton(), Shaped: m.Lacks == molecules.Shaped}
	if of.Shaped {
		of.Shape, of.Model = solid.Molecule, m.Laid(side)
	}
	return of
}

func (d *Desk) moleculesTile() MoleculesTile {
	const known = "caffeine"
	at := slices.IndexFunc(d.Molecules.All, func(m molecules.Molecule) bool { return m.Key == known })
	return MoleculesTile{d.moleculeDrawn(max(0, at), false).Solid}
}

// OpenMolecules shows the list of a family.
func (d *Desk) OpenMolecules(f molecules.Family) {
	d.page.Subject = Molecules
	d.page.Molecules.View, d.page.Molecules.Family = AllMolecules, f
}

// MoleculesByFamily shows the families.
func (d *Desk) MoleculesByFamily() { d.page.Molecules.View = MoleculeFamilies }

// OpenMolecule shows a molecule's own page. The arrows on it go through the list it
// was opened from.
func (d *Desk) OpenMolecule(i int) {
	d.page.Subject = Molecules
	at := &d.page.Molecules
	at.View, at.Of, at.Side = OneMolecule, i, false
}

// TurnMolecule shows the shape from its other side.
func (d *Desk) TurnMolecule() { d.page.Molecules.Side = !d.page.Molecules.Side }

// MoleculeFigures shows every figure of the molecule showing.
func (d *Desk) MoleculeFigures() { d.page.Molecules.View = AllOfMolecule }

// MoleculeFamily is a family's tile with one of its own on it. At is what to open.
type MoleculeFamily struct {
	MoleculeDrawn
	At   molecules.Family
	Name string
	Many int
}

// TheMoleculeFamilies are the families, all the molecules after them (FR-190).
func (d *Desk) TheMoleculeFamilies() (title string, all []MoleculeFamily) {
	add := func(f molecules.Family, name string) {
		of := d.Molecules.Of(f)
		all = append(all, MoleculeFamily{d.moleculeDrawn(of[0], false), f, name, len(of)})
	}
	for f := molecules.Every + 1; f < molecules.Families; f++ {
		add(f, moleculeFamilies[f])
	}
	add(molecules.Every, "All of them")
	return familiesTitle, all
}

// MoleculesPage is a family's list (FR-190). Chosen is where in it the one last
// looked at is.
type MoleculesPage struct {
	Title  string
	Of     []int
	Chosen int
}

// TheMolecules is the list of the family chosen.
func (d *Desk) TheMolecules() MoleculesPage {
	at := d.page.Molecules
	of := d.Molecules.Of(at.Family)
	return MoleculesPage{Title: moleculeFamilies[at.Family], Of: of, Chosen: max(0, slices.Index(of, at.Of))}
}

// MoleculesLeaf is what a page of a list draws: the molecules counted from and to
// with the key of their atoms.
func (d *Desk) MoleculesLeaf(of []int) (all []MoleculeDrawn, key []AtomKind) {
	var symbols []string
	for _, i := range of {
		all = append(all, d.moleculeDrawn(i, false))
		symbols = append(symbols, d.Molecules.All[i].Elements()...)
	}
	return all, d.keyOf(symbols)
}

// inKey are the elements the key names first, in its order; the others follow by
// name.
var inKey = []string{"H", "C", "N", "O", "S"}

// keyOf is a key of elements, each once.
func (d *Desk) keyOf(symbols []string) (key []AtomKind) {
	add := func(s string) { key = append(key, AtomKind{s, d.elementCalled(s).Lower()}) }
	for _, s := range inKey {
		if slices.Contains(symbols, s) {
			add(s)
		}
	}
	slices.Sort(symbols)
	for _, s := range slices.Compact(symbols) {
		if !slices.Contains(inKey, s) {
			add(s)
		}
	}
	return key
}

// familySaid is a family in the words of a figure.
func familySaid(f molecules.Family) string { return strings.ToLower(moleculeFamilies[f]) }
