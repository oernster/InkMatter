package sources

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"inkmatter/internal/domain/fluids"
)

// formsOf stands in for flows.json.
func formsOf() Formulas {
	return Formulas{
		"plain":                  {Text: []string{"use half", "a * T_ref"}, Numbers: map[string]float64{"a": 1, "b": 2}},
		"half":                   {Text: []string{"x = b"}},
		"round":                  {Text: []string{"list"}, Lists: map[string][]float64{"n": {4}}},
		"viscosity Water":        {Text: []string{"1"}},
		"viscosity critical own": {Text: []string{"2"}},
		"broken":                 {Text: []string{"use nothing"}},
	}
}

func flowOf(t *testing.T, file string) (fluids.Flow, error) {
	t.Helper()
	var o oneOf
	if err := json.Unmarshal([]byte(file), &o); err != nil {
		t.Fatal(err)
	}
	return o.read("viscosity", fluids.Reduce{T: 100}, formsOf())
}

// FR-209: an equation of flow is read with its numbers: a part's own before those
// of its whole and those before its form's.
func TestAnEquationOfFlow(t *testing.T) {
	t.Parallel()
	if none, err := (oneOf)(nil).read("viscosity", fluids.Reduce{}, nil); err != nil || none.Paper != "" || none.Parts != nil {
		t.Errorf("one that is not there: %+v, %v", none, err)
	}
	got, err := flowOf(t, `[{"BibTeX":"Huber-JPCRD-2009","a":5,"higher_order":{"type":"plain","n":[1,2]},"dilute":{"type":"plain","a":7},
		"initial_density":{"type":"expression","formula":"c","constants":{"c":3},"arrays":{"m":[6]}},"critical":{"hardcoded":"own"}},{"BibTeX":"Second-1999"}]`)
	if err != nil {
		t.Fatal(err)
	}
	if got.Paper != "Huber, 2009" || len(got.Parts) != 4 {
		t.Fatalf("read as %+v", got)
	}
	thin, own, thick, last := got.Parts[0], got.Parts[1], got.Parts[2], got.Parts[3]
	if thin.Text != "x = b\na * T_ref" || thin.Numbers["a"] != 7 || thin.Numbers["b"] != 2 || thin.Numbers["T_ref"] != 150 {
		t.Errorf("the thin gas's part: %+v", thin)
	}
	if own.Text != "c" || own.Numbers["c"] != 3 || own.Lists["m"][0] != 6 {
		t.Errorf("one the file writes out: %+v", own)
	}
	if thick.Numbers["a"] != 5 || len(thick.Lists["n"]) != 2 {
		t.Errorf("one with its whole's number: %+v", thick)
	}
	if last.Text != "2" {
		t.Errorf("one only named: %+v", last)
	}
	if whole, err := flowOf(t, `{"BibTeX":"Huber-JPCRD-2009","hardcoded":"Water"}`); err != nil || len(whole.Parts) != 1 || whole.Parts[0].Text != "1" {
		t.Errorf("an equation only named: %+v, %v", whole, err)
	}
	if f, err := formsOf().formula("round", got.Parts[3]); err != nil || f.Lists["n"][0] != 4 {
		t.Errorf("a form's own list: %+v, %v", f, err)
	}
}

// One by no paper or of a form the atlas does not know is refused.
func TestAnEquationOfFlowWithSomethingNew(t *testing.T) {
	t.Parallel()
	const by = `"BibTeX":"Huber-JPCRD-2009"`
	for name, file := range map[string]string{
		"by no paper":            `{"dilute":{"type":"plain"}}`,
		"of a form not known":    `{` + by + `,"dilute":{"type":"new"}}`,
		"named but not known":    `{` + by + `,"hardcoded":"New"}`,
		"one line of it unknown": `{` + by + `,"dilute":{"type":"broken"}}`,
	} {
		if _, err := flowOf(t, file); !errors.Is(err, ErrFluid) {
			t.Errorf("one %s is taken: %v", name, err)
		}
	}
	for name, file := range map[string]string{
		"a part that is none":  `{` + by + `,"dilute":3}`,
		"constants in a list":  `{` + by + `,"dilute":{"type":"expression","formula":"c","constants":[1]}}`,
		"arrays of one number": `{` + by + `,"dilute":{"type":"expression","formula":"c","arrays":{"n":1}}}`,
	} {
		if _, err := flowOf(t, file); err == nil {
			t.Errorf("%s: taken", name)
		}
	}
	var o oneOf
	if json.Unmarshal([]byte(`[3]`), &o) == nil {
		t.Error("a list of numbers is taken for equations")
	}
}

// The forms of the terms the newer equations have, each refused where it is of a
// shape the atlas does not work out.
func TestTheNewerTerms(t *testing.T) {
	t.Parallel()
	of := func(text string) (out term) {
		if err := json.Unmarshal([]byte(text), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	const twice = `{"type":"ResidualHelmholtzDoubleExponential","n":[1],"d":[1],"t":[1],"ld":[2],"gd":[3],"gt":[4],"lt":[%]}`
	var s fluids.Substance
	for _, text := range []string{
		`{"type":"ResidualHelmholtzExponential","n":[1],"d":[1],"t":[1],"l":[1],"g":[2]}`,
		strings.Replace(twice, "%", "1", 1),
		`{"type":"ResidualHelmholtzGaoB","n":[1],"d":[1],"t":[1],"eta":[1],"epsilon":[1],"beta":[1],"gamma":[1],"b":[5]}`,
	} {
		if err := residual(&s, of(text)); err != nil {
			t.Error(err)
		}
	}
	if len(s.Powers) != 2 || s.Powers[0].Fade != 2 || s.Powers[1].Cool != 4 || len(s.Dents) != 1 || s.Dents[0].B != 5 {
		t.Errorf("read as %+v with %+v", s.Powers, s.Dents)
	}
	if err := residual(&s, of(strings.Replace(twice, "%", "2", 1))); !errors.Is(err, ErrFluid) {
		t.Errorf("a temperature squared within it is taken: %v", err)
	}
	var gas fluids.Ideal
	for _, text := range []string{
		`{"type":"IdealGasHelmholtzPlanckEinsteinFunctionT","n":[1],"v":[300],"Tcrit":100}`,
		`{"type":"IdealGasHelmholtzPlanckEinsteinGeneralized","n":[1],"t":[-2],"c":[1],"d":[-1]}`,
		`{"type":"IdealGasHelmholtzCP0PolyT","c":[2.5],"t":[0],"Tc":200,"T0":200}`,
	} {
		if err := ideal(&gas, of(text)); err != nil {
			t.Error(err)
		}
	}
	if len(gas.Shakes) != 2 || gas.Shakes[0].T != 3 || gas.Shakes[1].T != 2 || gas.Lead != 2.5 || gas.Slope != -2.5 || gas.LogTau != 2.5 {
		t.Errorf("the ideal gas is read as %+v", gas)
	}
	for _, text := range []string{
		`{"type":"IdealGasHelmholtzPlanckEinsteinGeneralized","n":[1],"t":[-2],"c":[2],"d":[-1]}`,
		`{"type":"IdealGasHelmholtzCP0PolyT","c":[2.5],"t":[1],"Tc":200,"T0":200}`,
	} {
		if err := ideal(&gas, of(text)); !errors.Is(err, ErrFluid) {
			t.Errorf("another shape is taken: %v", err)
		}
	}
}
