package application_test

import (
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "inkmatter/internal/application"
	"inkmatter/internal/domain/fluids"
	"inkmatter/internal/domain/formula"
)

// The new ones among the substances, by their places.
const (
	heavyWater = 6
	ammonia    = 7
	fluorine   = 15
	methane    = 17
	coolant    = 23
)

func lines(p SubstancesPage) string {
	return labels(p.Of, func(l SubstanceLine) string { return l.Name })
}

// FR-208: at least 24 substances by where each can be a liquid, water's like first
// or by name; the arrows between them keep to that order.
func TestTheSubstancesAreListed(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Phases)
	page := d.TheSubstances()
	same(t, "how many", len(page.Of), 24)
	has(t, lines(page), "Water; Heavy water; Ammonia; Carbon dioxide; ", "Methane; Ethane; Propane; Methanol; Ethanol; Benzene; R-134a")
	same(t, "water", page.Of[0].Formula+" "+page.Of[0].Words, "H₂O 273.2 to 647.1 K")
	same(t, "the marks", labels(page.Across.Marks, func(m Mark) string { return m.Words }), "0 K; 200 K; 400 K; 600 K")
	for _, l := range page.Of {
		if l.Span[0] <= 0 || l.Span[1] <= l.Span[0] || l.Span[1] >= 1 {
			t.Errorf("%s stands at %v", l.Name, l.Span)
		}
	}
	same(t, "the title of the page kept", d.keptAs(), "Where each can be a liquid")
	same(t, "the notes", d.NotesLabel(), "")
	d.Sort()
	has(t, lines(d.TheSubstances()), "Ammonia; Argon; Benzene; ", "Water; Xenon")
	d.OpenSubstance(ammonia)
	d.Move(1)
	same(t, "the next by name", d.TheSubstance().Name+", "+d.TheSubstance().Place, "Argon, 2 of 24")
	d.List(true)
	same(t, "the diagrams by name", d.Diagrams()[0].Name, "Ammonia")
	same(t, "the title of the diagrams kept", d.keptAs(), "The phase diagrams")
	same(t, "the notes beside diagrams", d.NotesLabel(), "")
	d.List(false)
	d.Sort()
	same(t, "back as first shown", d.TheSubstances().Of[0].Name, "Water")
}

func (d desk) keptAs() string {
	d.Keep()
	all, _ := d.Bookmarks()
	return all[0].Name
}

// FR-208: no border of a solid is drawn where none is held; the page says so.
func TestABorderThatIsNotHeld(t *testing.T) {
	t.Parallel()
	d := opened()
	all := map[string]SubstanceTile{}
	for _, s := range d.Diagrams() {
		all[s.Name] = s
	}
	for name, want := range map[string][2]bool{"Water": {}, "Methane": {true, false}, "Ammonia": {true, true}, "Hydrogen": {true, true}, "Xenon": {true, true}} {
		g := all[name].Diagram
		same(t, name, [2]bool{g.NoFrost, g.NoMelt}, want)
		if want[1] && (len(g.Melting) > 0 || strings.Contains(labels(g.Names, func(r Region) string { return r.Words }), "Solid")) {
			t.Errorf("%s has a solid", name)
		}
	}
	has(t, all["Ammonia"].Notes[1], "Grey: the solid's border is not held")
	at := func(of int, temperature, pressure string) SubstancePage {
		return on(of, Temperature, temperature, Pressure, pressure).TheSubstance()
	}
	for _, c := range []struct {
		page        SubstancePage
		band, words string
	}{
		{at(ammonia, "150", "1000000"), Borderless, "Its melting line is not held here"},
		{at(methane, "80", "100"), Borderless, "Where the solid turns to vapour is not held here."},
		{at(heavyWater, "260", "1"), Borderless, "Where the solid turns to vapour is not held here."},
		{at(methane, "80", "1000000"), Outside, "no figures for the solid"},
		{at(ammonia, "800", "100000"), Outside, "hotter than the equation goes"},
		{at(ammonia, "300", "100000"), Outside, "a squeezed state may be solid"},
	} {
		same(t, "the band", c.page.Nothing, c.band)
		has(t, c.page.Note, c.words)
	}
	same(t, "a solid with a melting line", at(methane, "80", "1000000").Phases[0].Words, "Solid")
}

// FR-209: water at a room's temperature with every figure.
func TestEveryFigureOfASubstance(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenSubstance(water)
	d.Everything()
	page := d.TheSubstanceSheet()
	same(t, "the page", page.Name+" "+page.Symbol+" "+page.Under, "Water H₂O At 298.15 K and 100,000 Pa")
	same(t, "the headings", labels(page.Groups, func(g atlas.Group) string { return g.Title }), "Where it stands; Energy; Flow; Sound and squeezing; Always the same")
	has(t, sheet(page.Groups), "Phase: liquid", "Boils: 372.756 K at this pressure", "Vapour pressure: 3.1699 kPa at this temperature", "Internal energy: 104.82 kJ/kg",
		"Heat to boil it: 2,257.4 kJ/kg at this pressure", "Viscosity: 0.8900 mPa·s", "Conducts heat: 0.6065 W/(m·K)", "Prandtl number: 6.136", "Surface tension: 72.06 mN/m beside its vapour",
		"Speed of sound: 1,496.7 m/s", "Shrinks when squeezed: 0.4525 /GPa", "Molar mass: 18.0153 g/mol", "Critical point: 647.096 K, 22.064 MPa")
	has(t, d.Head().Credit, "Wagner and Pruß, 2002; Huber, 2009; Huber, 2012")
	same(t, "its bookmark", d.keptAs(), "Water, every figure")
	d.Move(1)
	same(t, "the next's", d.TheSubstanceSheet().Name, "Heavy water")
	of := func(d desk) string { return sheet(d.TheSubstanceSheet().Groups) }
	has(t, of(on(water, Temperature, "500", Pressure, "100000")), "Phase: vapour", "µPa·s", "/MPa")
	has(t, of(on(water, Temperature, "373.124", Pressure, "101325")), "Phase: liquid with vapour", "Density: 958.37 kg/m³", "Density: 0.59765 kg/m³")
	has(t, of(on(water, Temperature, "250", Pressure, "100000")), "Phase: solid", "no figures for the solid")
	has(t, of(on(ammonia, Temperature, "150", Pressure, "100000")), "Phase: not known")
	has(t, of(on(fluorine, Temperature, "300", Pressure, "100000")), "Viscosity: no equation held")
	has(t, of(on(helium, Temperature, "4", Pressure, "100000")), "Superfluid below: 2.1768 K")
}

// An equation that cannot be worked out says "not known", never a figure.
func TestAFlowThatCannotBeWorkedOut(t *testing.T) {
	t.Parallel()
	d := opened()
	all := append([]fluids.Substance(nil), d.Fluids...)
	all[water].Viscosity.Parts = []formula.Formula{{Text: "0 - 1"}}
	d.Fluids = all
	d.OpenSubstance(water)
	has(t, sheet(d.TheSubstanceSheet().Groups), "Viscosity: not known")
}

// A volume too long to read is written with a power of ten.
func TestAVastVolume(t *testing.T) {
	t.Parallel()
	const propane = 19
	has(t, boxes(on(propane, Temperature, "200", Pressure, "0.00001").TheSubstance()), " × 10¹² l/kg worked out")
}

// A trade name keeps its capital inside a sentence.
func TestANameInsideASentence(t *testing.T) {
	t.Parallel()
	d := on(coolant, Temperature, "250", Pressure, "100000")
	d.Path(false)
	has(t, d.ThePath().Note, "R-134a")
}
