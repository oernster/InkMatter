package application

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/facts"
)

// Group is figures that belong together under a heading.
type Group struct {
	Title string
	Rows  []Row
}

// SheetPage is everything the source gives of one thing (FR-200, FR-202, FR-209).
// Back is what the button to its first page says and
// At what that button needs: the thing's number.
type SheetPage struct {
	Name, Symbol, Under string
	Groups              []Group
	Back                string
	At                  int
}

// The headings figures stand under, in their order on a page.
const (
	ofAtom = iota
	ofCrystal
	ofWeight
	ofHeat
	ofStrength
	ofCurrent
	ofLight
	ofChemistry
	ofName
	headings
)

var headingNames = [headings]string{"Atom", "Crystal", "Weight", "Heat", "Strength", "Electricity and magnetism", "Light", "Chemistry", "Name and history"}

// factWords are where each kind of figure stands and what it is called; brief is
// its name on a button and in a title of the ranking, empty for one not ranked.
type factWords struct {
	under        int
	label, brief string
}

var kinds = [facts.Kinds]factWords{
	facts.Shells: {ofAtom, "Electrons by shell", ""}, facts.SecondIonisation: {ofAtom, "Second ionisation", ""}, facts.ThirdIonisation: {ofAtom, "Third ionisation", ""},
	facts.AtomicRadius: {ofAtom, "Radius of the atom", ""}, facts.VanDerWaals: {ofAtom, "Van der Waals radius", ""},
	facts.Built: {ofCrystal, "Built as", ""}, facts.Edge: {ofCrystal, "Edge", ""}, facts.Angle: {ofCrystal, "Angle", ""}, facts.Neighbours: {ofCrystal, "Neighbours", ""},
	facts.CellFormulas: {ofCrystal, "Formulas to a cell", ""}, facts.Across: {ofCrystal, "Across", ""},
	facts.MolarMass: {ofWeight, "Molar mass", ""}, facts.Density: {ofWeight, "Density", "Density"}, facts.MeltDensity: {ofWeight, "Density melted", ""},
	facts.BoilDensity: {ofWeight, "Density at boiling", ""},
	facts.Melting:     {ofHeat, "Melts at", "Melts at"}, facts.Boiling: {ofHeat, "Boils at", ""}, facts.BreaksUp: {ofHeat, "Breaks up at", ""}, facts.Sublimes: {ofHeat, "Sublimes at", ""},
	facts.TriplePoint: {ofHeat, "Triple point", ""}, facts.CriticalPoint: {ofHeat, "Critical point", ""}, facts.Fusion: {ofHeat, "Heat to melt it", ""},
	facts.Vaporisation: {ofHeat, "Heat to boil it", ""}, facts.HeatCapacity: {ofHeat, "Heat capacity", ""}, facts.Entropy: {ofHeat, "Entropy", ""},
	facts.Formation: {ofHeat, "Heat of formation", ""}, facts.FreeEnergy: {ofHeat, "Free energy of formation", ""}, facts.Conductivity: {ofHeat, "Conducts heat", "Conducts heat"},
	facts.Expansion: {ofHeat, "Grows with heat", ""}, facts.VapourPressure: {ofHeat, "Vapour reaches", ""},
	facts.Hardness: {ofStrength, "Hardness", "Hardness"}, facts.Vickers: {ofStrength, "Vickers hardness", ""}, facts.Brinell: {ofStrength, "Brinell hardness", ""},
	facts.Stiffness: {ofStrength, "Stiffness", "Stiffness"}, facts.Shear: {ofStrength, "Against twisting", ""}, facts.Bulk: {ofStrength, "Against squeezing", ""},
	facts.Poisson: {ofStrength, "Poisson's ratio", ""}, facts.Tensile: {ofStrength, "Tensile strength", ""}, facts.Sound: {ofStrength, "Speed of sound", ""},
	facts.Gap: {ofCurrent, "Band gap", "Band gap"}, facts.Mobility: {ofCurrent, "Electrons' mobility", "Mobility"}, facts.HoleMobility: {ofCurrent, "Holes' mobility", ""},
	facts.Resistivity: {ofCurrent, "Resistivity", ""}, facts.Dielectric: {ofCurrent, "Relative permittivity", ""}, facts.Magnetism: {ofCurrent, "Magnetism", ""},
	facts.Curie: {ofCurrent, "Magnetic below", ""}, facts.Susceptibility: {ofCurrent, "Magnetic susceptibility", ""},
	facts.Looks: {ofLight, "Looks", ""}, facts.Refraction: {ofLight, "Bends light", "Bends light"}, facts.Absorbs: {ofLight, "Takes up light", ""}, facts.AbsorbsFrom: {ofLight, "Takes up light from", ""},
	facts.SpaceGroup: {ofCrystal, "Space group", ""}, facts.Habit: {ofCrystal, "Grows as", ""}, facts.Lustre: {ofLight, "Lustre", ""}, facts.Clarity: {ofLight, "Clear or not", ""},
	facts.Streak: {ofLight, "Its powder", ""}, facts.Cleaves: {ofStrength, "Cleaves", ""}, facts.Breaks: {ofStrength, "Breaks", ""},
	facts.Dissolves:  {ofChemistry, "Dissolves in water", ""},
	facts.Discovered: {ofName, "Discovered by", ""}, facts.Isolated: {ofName, "First isolated by", ""}, facts.Number: {ofName, "CAS number", ""}, facts.AlsoCalled: {ofName, "Also called", ""},
}

// stated is a figure as a row.
func stated(f facts.Fact) Row {
	r := Row{Label: kinds[f.Of].label, Note: f.Note, Value: f.String(), Short: f.String()}
	if f.Of == facts.VapourPressure {
		r.Value, r.Short = "at "+r.Value, "at "+r.Short
	}
	return r
}

// grouped puts rows under their headings; the first ones go ahead of the facts
// under the same heading.
func grouped(first [headings][]Row, all []facts.Fact) (out []Group) {
	of := slices.Clone(all)
	// A crystal's figures stay as the source has them: an edge is of the form ahead
	// of it.
	rank := func(f facts.Fact) int {
		if kinds[f.Of].under == ofCrystal {
			return -1
		}
		return int(f.Of)
	}
	slices.SortStableFunc(of, func(a, b facts.Fact) int { return cmp.Compare(rank(a), rank(b)) })
	for _, f := range of {
		under := kinds[f.Of].under
		first[under] = append(first[under], stated(f))
	}
	for h, rows := range first {
		if len(rows) > 0 {
			out = append(out, Group{headingNames[h], rows})
		}
	}
	return out
}

// Everything shows every figure of the thing showing.
func (d *Desk) Everything() {
	switch d.page.Subject {
	case Elements:
		d.page.Elements.View = AllOfElement
	case Nuclides:
		d.page.Nuclides.View = AllOfNuclide
	case Phases:
		d.page.Phases.View = AllOfSubstance
	case Materials:
		d.page.Materials.View = AllOfMaterial
	}
}

const everyFigure = "Every figure its source gives"

// TheElementSheet is every figure of the element chosen (FR-200).
func (d *Desk) TheElementSheet() SheetPage {
	e := d.chosen()
	var own [headings][]Row
	add := func(under int, rows ...Row) { own[under] = append(own[under], rows...) }
	add(ofAtom, d.weight(e), electrons(e), row("Group, period, block", place(e.Z)), figure(e, elements.Negativity), figure(e, elements.Affinity), figure(e, elements.Radius),
		figure(e, elements.Ionisation))
	add(ofWeight, figure(e, elements.Density))
	add(ofHeat, turns(e)...)
	add(ofHeat, figure(e, elements.Conductivity))
	add(ofChemistry, d.oxidation(e))
	add(ofName, row("Element", fmt.Sprintf("number %d", e.Z)), row("Family", Families[elements.FamilyOf(e.Z)].Name), figure(e, elements.Year))
	return SheetPage{Name: e.Name, Symbol: fmt.Sprintf("%s · %d", e.Symbol, e.Z), Under: everyFigure, Groups: grouped(own, e.More), Back: "Its first page", At: e.Z}
}

func (d *Desk) oxidation(e elements.Element) Row {
	if e.States == "" {
		return row("Oxidation states", notKnown)
	}
	return row("Oxidation states", strings.TrimSpace(e.States))
}
