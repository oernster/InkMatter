package fluids_test

import (
	_ "embed"
	"encoding/json"
	"errors"
	"math"
	"testing"

	"inkmatter/internal/domain/fluids"
	"inkmatter/internal/domain/formula"
	"inkmatter/testkit"
)

// reference is what CoolProp 8.1.0 itself works out from the files the atlas's
// equations are made from. A 0 is a figure it does not give; for argon and
// carbon dioxide it is one counted from another zero.
//
//go:embed testdata/coolprop.json
var reference []byte

type state struct {
	T float64
	fluids.Properties
	Viscosity, Conductivity float64
}

// FR-208, FR-209: every figure of every substance agrees with the program its
// equations come from.
func TestEverySubstanceAgreesWithItsReferenceValues(t *testing.T) {
	const (
		exact = 2e-7 // of a figure of the equation of state
		flows = 2e-6 // of one of flow, whose equations use more constants
		// The heat conducted near the critical point goes by the slope of the
		// pressure: methane's by the density of its vapour too, which CoolProp takes
		// from a fitted line and the atlas works out.
		close = 2e-4
	)
	var all []struct {
		Key    string
		Boils  struct{ T, P, Heat, Tension float64 }
		Melts  []float64
		States []state
	}
	if err := json.Unmarshal(reference, &all); err != nil {
		t.Fatal(err)
	}
	of := map[string]*fluids.Substance{}
	for i := range testkit.Sources().Fluids {
		s := fluid(i)
		of[s.Key] = s
	}
	if len(all) != len(of) {
		t.Fatalf("%d substances with values to check %d by", len(all), len(of))
	}
	for _, a := range all {
		s := of[a.Key]
		same := func(what string, got, want, part float64) {
			t.Helper()
			if want != 0 {
				near(t, a.Key+"'s "+what, got, want, part)
			}
		}
		same("boiling pressure", s.Boils(a.Boils.T), a.Boils.P, exact)
		same("heat to boil", s.Latent(a.Boils.P), a.Boils.Heat, exact)
		same("surface", s.Surface(a.Boils.T), a.Boils.Tension, exact)
		if len(s.Tension) > 0 != (a.Boils.Tension > 0) {
			t.Errorf("%s has a surface tension of %v", a.Key, a.Boils.Tension)
		}
		if len(s.Melts) > 0 {
			line := s.MeltingLine(3, math.Inf(1))
			if s.Melts[0].Over != 1 && a.Key != "Water" { // two files read by their papers
				same("melting line", line[len(line)-1].P, a.Melts[3], 1e-5)
			}
			// It starts at the triple point, which another paper may have a little off.
			const nearly = 1 // K
			if rise := (line[1].P - line[0].P) / (line[1].T - line[0].T); !s.Superfluid && math.Abs(line[0].P-s.Triple.P) > nearly*math.Abs(rise) {
				t.Errorf("%s's melting line starts at %v Pa, its triple point is at %v", a.Key, line[0].P, s.Triple.P)
			}
		}
		for _, w := range a.States {
			got := s.ByPressure(w.T, w.P)
			if len(got.Of) != 1 {
				t.Errorf("%s at %v K and %v Pa: %+v", a.Key, w.T, w.P, got)
				continue
			}
			p := got.Of[0]
			f, err := s.Flows(w.T, p)
			if err != nil {
				t.Error(err)
			}
			for what, pair := range map[string][2]float64{
				"density": {p.Rho, w.Rho}, "enthalpy": {p.H, w.H}, "entropy": {p.S, w.S}, "internal energy": {p.U, w.U}, "Cp": {p.Cp, w.Cp}, "Cv": {p.Cv, w.Cv},
				"speed of sound": {p.Sound, w.Sound}, "growth": {p.Grows, w.Grows}, "shrinking": {p.Shrinks, w.Shrinks}, "Z": {p.Z, w.Z},
			} {
				same(what, pair[0], pair[1], exact)
			}
			same("viscosity", f.Viscosity, w.Viscosity, flows)
			part := flows
			if a.Key == "Methane" {
				part = close
			}
			same("conductivity", f.Conductivity, w.Conductivity, part)
			if (f.Viscosity > 0) != (w.Viscosity > 0) || (f.Conductivity > 0) != (w.Conductivity > 0) {
				t.Errorf("%s flows as %+v, want %v and %v", a.Key, f, w.Viscosity, w.Conductivity)
			}
		}
	}
}

// Every substance's liquid and vapour are found at every temperature up to the
// critical point: the pressure they stand at rises all the way. The critical one
// as its paper has it may differ a little from the equation's own.
func TestEveryBoilingLineRises(t *testing.T) {
	const many = 1000
	for i := range testkit.Sources().Fluids {
		s, last := fluid(i), 0.
		line := s.BoilingLine(many)
		for _, p := range line[:len(line)-1] {
			if !(p.P > last) {
				t.Fatalf("%s boils at %v Pa at %v K, after %v", s.Key, p.P, p.T, last)
			}
			last = p.P
		}
		for _, b := range s.Dome(many) {
			if !(b.V > 0 && b.P > 0) {
				t.Fatalf("%s stands at %+v", s.Key, b)
			}
		}
	}
}

// FR-208: heavy water's equation reaches below its triple point, where its line
// between ice and vapour is not held. Under that pressure no phase is named.
func TestAColdStateThatIsNotTold(t *testing.T) {
	t.Parallel()
	for _, s := range testkit.Sources().Fluids {
		if s.Name != "Heavy water" {
			continue
		}
		cold := (s.Range.Least + s.Triple.T) / 2
		if st := s.ByPressure(cold, s.Triple.P/2); st.Why != fluids.Untold || len(st.Phases)+len(st.Of) != 0 {
			t.Errorf("%+v", st)
		}
		if st := s.ByPressure(cold, s.Triple.P*2); st.Why != fluids.Frozen {
			t.Errorf("over the triple point's pressure: %+v", st)
		}
		return
	}
	t.Error("there is no heavy water")
}

// FR-209: water at 298.15 K and 100,000 Pa.
func TestWaterAtARoomsTemperature(t *testing.T) {
	w := fluid(water)
	of := w.ByPressure(298.15, 1e5).Of[0]
	f, err := w.Flows(298.15, of)
	if err != nil {
		t.Fatal(err)
	}
	near(t, "speed of sound", of.Sound, 1496.7, 1e-5)
	near(t, "viscosity", f.Viscosity, 0.8900e-3, 5e-5)
	near(t, "Prandtl number", f.Prandtl(of), 6.1358195, 1e-6)
	if got := (fluids.Flowing{Viscosity: 1}).Prandtl(of); got != 0 {
		t.Errorf("a Prandtl number of %v with nothing to work it out by", got)
	}
	for _, T := range []float64{200, 700} {
		if got := w.Surface(T); got != 0 {
			t.Errorf("a surface of %v at %v K", got, T)
		}
	}
	if w.Latent(1e8) != 0 || w.Latent(w.Critical.P*(1-1e-9)) != 0 {
		t.Error("heat boils water that does not boil")
	}
}

// An equation that cannot be read is an error, never a figure.
func TestAnEquationOfFlowThatCannotBeRead(t *testing.T) {
	s := *fluid(water)
	of := s.ByPressure(298.15, 1e5).Of[0]
	s.Viscosity.Parts = []formula.Formula{{Text: "nothing"}}
	if f, err := s.Flows(298.15, of); !errors.Is(err, formula.ErrFormula) || f.Viscosity != 0 {
		t.Errorf("%+v, %v", f, err)
	}
}
