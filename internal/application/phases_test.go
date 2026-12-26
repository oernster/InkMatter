package application_test

import (
	"math"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/figures"

	. "inkmatter/internal/application"
	"inkmatter/internal/domain/fluids"
	"inkmatter/testkit"
)

// The substances by their places.
const (
	water = iota
	nitrogen
	oxygen
	argon
	carbonDioxide
	helium
)

// on is the desk with a substance set as typed.
func on(i int, q Quantity, first string, also Quantity, second string) desk {
	d := opened()
	d.OpenSubstance(i)
	worked := Temperature + Pressure + Volume - q - also
	at := d.Page()
	at.Phases.Worked = worked
	at.Phases.Set[q], _ = figures.Parse(first)
	at.Phases.Set[also], _ = figures.Parse(second)
	d = opened(at)
	d.Return(0)
	return d
}

func labels[T any](all []T, of func(T) string) string {
	var out []string
	for _, one := range all {
		out = append(out, of(one))
	}
	return strings.Join(out, "; ")
}

func rows(all []atlas.Row) string {
	return labels(all, func(r atlas.Row) string { return strings.TrimSpace(r.Label + " " + r.Value) })
}

func boxes(p SubstancePage) string {
	return labels(p.Boxes, func(b Box) string { return strings.TrimSpace(b.Value + " " + b.How) })
}

// has checks that a text holds each of the pieces.
func has(t *testing.T, text string, pieces ...string) {
	t.Helper()
	for _, p := range pieces {
		if !strings.Contains(text, p) {
			t.Errorf("%q does not say %q", text, p)
		}
	}
}

// FR-060: every substance has its diagram, with its lines meeting at its triple
// point, its critical point on it and a letter for each phase within its edges.
func TestTheDiagrams(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Phases)
	same(t, "the view", d.Page().Phases.View, AllSubstances)
	all := d.Diagrams()
	same(t, "the substances", len(all), 24)
	of := map[string]SubstanceTile{}
	for _, s := range all {
		of[s.Name] = s
	}
	same(t, "water's notes", of["Water"].Notes[0]+"; "+of["Water"].Notes[1], "Triple point 273.16 K; Critical point 647.096 K")
	same(t, "helium's", of["Helium-4"].Notes[0], "Superfluid below 2.1768 K: not held")
	same(t, "the tile", len(d.TheFront().Diagram.Boiling), len(of["Water"].Diagram.Boiling))
	for _, s := range all {
		g := s.Diagram
		on := func(p fluids.Point) bool {
			x, y := g.Scale.Place(p)
			return x >= 0 && x <= 1 && y >= 0 && y <= 1
		}
		for _, line := range [][]fluids.Point{{g.Triple, g.Critical}, g.Boiling, g.Melting, g.Frost} {
			for _, p := range line {
				if !on(p) {
					t.Fatalf("%s has a point off its diagram: %v", s.Name, p)
				}
			}
		}
		meet := func(what string, p fluids.Point, with fluids.Point) {
			if math.Abs(p.T-with.T) > .02 || math.Abs(p.P-with.P) > with.P*.03 {
				t.Errorf("%s: %s is at %v, not %v", s.Name, what, p, with)
			}
		}
		meet("the start of its boiling line", g.Boiling[0], g.Triple)
		meet("its end", g.Boiling[len(g.Boiling)-1], g.Critical)
		if !g.NoFrost {
			meet("the end of its frost line", g.Frost[len(g.Frost)-1], g.Triple)
		}
		for _, r := range append(g.Letters, g.Names...) {
			if r.Across < 0 || r.Across > 1 || r.Up < 0 || r.Up > 1 {
				t.Errorf("%s: %s is off the diagram", s.Name, r.Words)
			}
		}
	}
	same(t, "the key", labels(PhaseKey(), func(r Region) string { return r.Letter + " " + r.Words }), "S Solid; L Liquid; G Gas; SC Supercritical")
}

// The names of the phases stand where the substance is in that phase, by its own
// equation and borders.
func TestThePhasesAreNamedWhereTheyAre(t *testing.T) {
	t.Parallel()
	d := opened()
	for _, s := range d.Diagrams() {
		for _, r := range append(s.Diagram.Letters, s.Diagram.Names...) {
			d.OpenSubstance(s.At)
			d.Point(r.Across, r.Up)
			page := d.TheSubstance()
			got := labels(page.Phases, func(r Region) string { return r.Words })
			if got != r.Words && !(r.Phase == fluids.Gas && got == "Vapour") {
				t.Errorf("%s: %s stands where it is %q (%s)", s.Name, r.Words, got, page.Note)
			}
		}
	}
}

// FR-061: water at a room's temperature, as IAPWS-95 has it.
func TestOneSubstance(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenSubstance(water)
	p := d.TheSubstance()
	same(t, "the page", p.Name+", "+p.Formula+", "+p.Place, "Water, H₂O, 1 of 24")
	same(t, "arrows", p.Earlier, false)
	same(t, "on", p.Later, true)
	same(t, "the boxes", boxes(p), "298.15 K; 100,000 Pa; 1.00296 l/kg worked out")
	same(t, "the phases", labels(p.Phases, func(r Region) string { return r.Words }), "Liquid")
	same(t, "the figures", rows(p.Rows), "Density 997.05 kg/m³; Enthalpy 104.92 kJ/kg; Entropy 0.3672 kJ/(kg·K); Cp 4.1813 kJ/(kg·K); Cv 4.1376 kJ/(kg·K)")
	same(t, "the points", p.Points[0].Name+" "+p.Points[0].Figures+"; "+p.Points[1].Figures, "Triple point 273.16 K, 611.65 Pa; 647.096 K, 22.064 MPa")
	has(t, p.Note, "at the triple point")
	if p.Pin == nil || p.Pin.T != 298.15 {
		t.Errorf("the pin is at %v", p.Pin)
	}
	same(t, "a way back", d.Inner(), true)
	d.Move(-1)
	same(t, "none before", d.TheSubstance().Name, "Water")
	d.Path(true)
	d.Move(1)
	same(t, "the next, on the same page", d.ThePath().Name, "Heavy water")
	same(t, "of the same kind", d.ThePath().Warm, true)
	d.OpenSubstance(helium)
	p = d.TheSubstance()
	same(t, "helium's first point", p.Points[0].Name, "Superfluid below")
	same(t, "in kilopascals", d.helium(), "Critical point 5.1953 K, 228.33 kPa")
	has(t, p.Note, "Only differences in enthalpy")
	d.OpenSubstance(coolant)
	d.Move(1)
	same(t, "none after", d.TheSubstance().Name, "R-134a")
}

func (d desk) helium() string {
	p := d.TheSubstance().Points[1]
	return p.Name + " " + p.Figures
}

// FR-063, FR-064: any two tell the third; where water boils they tell how much
// is vapour when the volume is one of them.
func TestTwoTellTheThird(t *testing.T) {
	t.Parallel()
	p := on(water, Temperature, "500", Volume, "1.2").TheSubstance()
	has(t, boxes(p), "500 K; ", " Pa worked out; 1.2 l/kg")
	p = on(water, Pressure, "101325", Volume, "500").TheSubstance()
	same(t, "boiling", boxes(p), "373.124 K worked out; 101,325 Pa; 500 l/kg")
	same(t, "both", labels(p.Phases, func(r Region) string { return r.Words }), "Liquid; Vapour")
	has(t, p.Note, "By weight 29.8% is vapour.")
	same(t, "the pairs", labels(p.Pairs, func(p Pair) string {
		return p.Label + " " + p.Values[0] + ", " + p.Values[1] + " " + p.Unit
	}), "Density 958.37, 0.59766 kg/m³; Enthalpy 419.06, 2,675.5 kJ/kg; Entropy 1.3069, 7.3544 kJ/(kg·K)")
}

// Set on the line where water boils, temperature and pressure do not tell the
// volume; typing it does.
func TestOnTheBoilingLine(t *testing.T) {
	t.Parallel()
	d := opened()
	boils := d.TheFront().Diagram.Boiling[80]
	at := d.Page()
	at.Subject = Phases
	at.Phases.View = OneSubstance
	at.Phases.Set[Temperature] = figures.Plain(boils.T, 15)
	at.Phases.Set[Pressure] = figures.Plain(boils.P, 15)
	d = opened(at)
	d.Return(0)
	p := d.TheSubstance()
	same(t, "both", len(p.Pairs), 3)
	has(t, p.Note, "Set the volume to find out")
	same(t, "the volume", p.Boxes[Volume].Value+", "+p.Boxes[Volume].How, "Not known, not from these two")
	same(t, "to be set", p.Boxes[Volume].Sets, true)
	e := d.Setting(Volume)
	same(t, "the pressure then", e.Worked, Pressure)
	e = e.Type("5", false).Type("0", false)
	if _, asks := d.Put(e); asks {
		t.Error("the temperature is known and is asked for")
	}
	same(t, "both still", len(d.TheSubstance().Pairs), 3)
}

// FR-065: outside the equation a page says why it has no figures.
func TestWhyThereAreNoFigures(t *testing.T) {
	t.Parallel()
	for _, one := range []struct {
		of     int
		t, p   string
		phases string
		says   string
	}{
		{water, "260", "1E5", "Solid", "no figures for the solid. The equation holds from 251.165 K to 1273 K and up to 1000 MPa."},
		{water, "220", "1E5", "Solid", "no figures for the solid"},
		{helium, "2", "1E5", "", "helium-4 turns superfluid"},
		{water, "2000", "1E5", "", "hotter than the equation goes"},
		{water, "300", "2E9", "", "a higher pressure than the equation goes to"},
		{water, "-5", "1E5", "Liquid", ""}, // nothing under 0 K is kept
	} {
		p := on(one.of, Temperature, one.t, Pressure, one.p).TheSubstance()
		same(t, one.t+" K at "+one.p, labels(p.Phases, func(r Region) string { return r.Words }), one.phases)
		has(t, strings.ReplaceAll(p.Note, ",", ""), strings.ReplaceAll(one.says, ",", ""))
	}
}

// A hair under the critical temperature the two phases are too alike for the
// equation to part them, which the page says.
func TestTooNearTheCriticalPoint(t *testing.T) {
	t.Parallel()
	s := &testkit.Sources().Fluids[water]
	d := opened()
	d.OpenSubstance(water)
	at := d.Page()
	hair := s.Critical.T - 1e-7
	at.Phases.Set = [Quantities]figures.Decimal{Temperature: figures.Plain(hair, 15), Pressure: figures.Plain(s.Boils(hair), 15)}
	d = opened(at)
	d.Return(0)
	has(t, d.TheSubstance().Note, "too alike to tell their figures apart")
}

// What an entry of nothing or less is told.
func TestAStateThatCannotBe(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenSubstance(water)
	e := d.Setting(Temperature)
	d.Put(e.Type("0", false))
	has(t, d.TheSubstance().Note, "There is no such state")
	if d.TheSubstance().Pin != nil {
		t.Error("it has a place on the diagram")
	}
	d.Path(false)
	d.ThePath()
	d = opened()
	d.OpenSubstance(carbonDioxide)
	d.Put(d.Setting(Temperature).Type("1", false).Type("5", false).Type("0", false))
	has(t, d.TheSubstance().Note, "solid")
}

// A bookmark kept with places that do not hold opens where the subject does.
func TestPhasesThatDoNotHold(t *testing.T) {
	t.Parallel()
	for _, bad := range []PhasesAt{{Of: 99}, {Worked: 9}, {Figure: -1}} {
		d := opened(Page{Subject: Phases, Phases: bad})
		d.Return(0)
		same(t, "the substance", d.Page().Phases.Of, water)
		same(t, "worked out", d.Page().Phases.Worked, Volume)
	}
	d := opened(Page{Subject: Phases, Phases: PhasesAt{View: 77, Of: argon}})
	d.Return(0)
	same(t, "the view", d.Page().Phases.View, AllSubstances)
	same(t, "the substance kept", d.Page().Phases.Of, argon)
}

// Every substance's figures at each corner of its diagram and between are made
// without fault, by every pair.
func TestEveryStateHasAPage(t *testing.T) {
	t.Parallel()
	const steps = 12
	for i := range testkit.Sources().Fluids {
		d := opened()
		d.OpenSubstance(i)
		for n := range (steps + 1) * (steps + 1) {
			d.Point(float64(n%(steps+1))/steps, float64(n/(steps+1))/steps)
			p := d.TheSubstance()
			if p.Note == "" || len(p.Boxes) != 3 || len(p.Rows) > 0 && len(p.Pairs) > 0 {
				t.Fatalf("%s: %+v", p.Name, p)
			}
			for _, r := range p.Rows {
				if strings.Contains(r.Value, "NaN") || strings.Contains(r.Value, "Inf") {
					t.Errorf("%s at %s: %s %s", p.Name, boxes(p), r.Label, r.Value)
				}
			}
		}
	}
}
