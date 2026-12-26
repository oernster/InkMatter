package sources

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/facts"
	mol "inkmatter/internal/domain/molecules"
)

// flatWater and solidWater are records of water as PubChem writes them, the second
// with its atoms in another order.
const (
	flatWater = `962
  -OEChem-

  3  2  0     0  0  0  0  0  0999 V2000
    2.5369   -0.1550    0.0000 O   0  0  0  0  0  0  0  0  0  0  0  0
    3.0739    0.1550    0.0000 H   0  0  0  0  0  0  0  0  0  0  0  0
    2.0000    0.1550    0.0000 H   0  0  0  0  0  0  0  0  0  0  0  0
  1  2  1  0  0  0  0
  1  3  1  0  0  0  0
M  END
> <PUBCHEM_COMPOUND_CID>
962

> <PUBCHEM_MOLECULAR_FORMULA>
H2O

> <PUBCHEM_MOLECULAR_WEIGHT>
18.015

> <PUBCHEM_CACTVS_ROTATABLE_BOND>
0

> <PUBCHEM_COMPONENT_COUNT>
1

$$$$
`
	solidWater = `962
  -OEChem-

  3  2  0     0  0  0  0  0  0999 V2000
    0.2774    0.8929    0.2544 H   0  0  0  0  0  0  0  0  0  0  0  0
    0.0000    0.0000    0.0000 O   0  0  0  0  0  0  0  0  0  0  0  0
    0.6068   -0.2383   -0.7169 H   0  0  0  0  0  0  0  0  0  0  0  0
  2  1  1  0  0  0  0
  2  3  1  0  0  0  0
M  END
> <PUBCHEM_COMPOUND_CID>
962

> <PUBCHEM_CONFORMER_ID>
000003C200000001

$$$$
`
)

// FR-191: a shape is put together with its flat drawing atom by atom, whatever order
// each has them in.
func TestAShapeIsRead(t *testing.T) {
	t.Parallel()
	all, err := ReadShapes(flatWater, solidWater)
	if err != nil || len(all) != 1 {
		t.Fatalf("%v, %v", all, err)
	}
	s := all[0]
	if s.CID != 962 || s.Conformer != "000003C200000001" || s.At[0] != 0 || s.At[3] != .6068 || s.lacks() != mol.Shaped {
		t.Errorf("water is %+v", s)
	}
	ion, err := ReadShapes(strings.Replace(flatWater, "M  END", "M  CHG  2   1  -1   2   1\nM  END", 1), "")
	if err != nil || ion[0].Charges[0] != -1 || ion[0].Charges[1] != 1 || ion[0].lacks() != mol.Unknown {
		t.Errorf("with charges it is %+v, %v", ion, err)
	}
	if s.Elements[0] = "B"; s.lacks() != mol.Shaped {
		t.Error("a shape that is held is refused")
	}
	if s.At = nil; s.lacks() != mol.Element {
		t.Error("boron has a shape worked out")
	}
	if s.Elements[0], s.Bends = "O", bends+1; s.lacks() != mol.Flexible {
		t.Error("one that turns about too many joins has a shape")
	}
	raw, err := EncodeShapes(append(ion, all...))
	if err != nil || bytes.Count(raw, []byte("\n")) != 4 {
		t.Errorf("written as %s, %v", raw, err)
	}
}

// A record that is not whole or is of something else is refused.
func TestARecordThatCannotBeUsed(t *testing.T) {
	t.Parallel()
	for name, of := range map[string][2]string{
		"in two pieces":     {strings.Replace(flatWater, "COUNT>\n1", "COUNT>\n2", 1), solidWater},
		"another shape":     {flatWater, strings.Replace(solidWater, " O ", " S ", 1)},
		"other joins":       {flatWater, strings.Replace(solidWater, "  2  1  1", "  3  1  1", 1)},
		"an atom too few":   {flatWater, strings.Replace(solidWater, "  2  3  1  0  0  0  0\n", "", 1)},
		"cut short":         {flatWater[:180], solidWater},
		"a shape cut short": {flatWater, solidWater[:180]},
		"no figure":         {strings.Replace(flatWater, "2.5369", "wide  ", 1), solidWater},
		"no count":          {strings.Replace(flatWater, "  3  2  0", "  x  2  0", 1), solidWater},
		"a charge on none":  {strings.Replace(flatWater, "M  END", "M  CHG  1   9  -1\nM  END", 1), solidWater},
	} {
		if all, err := ReadShapes(of[0], of[1]); err == nil {
			t.Errorf("%s is taken: %+v", name, all)
		}
	}
}

type sentTo struct{ at *url.URL }

func (s sentTo) RoundTrip(r *http.Request) (*http.Response, error) {
	r.URL.Scheme, r.URL.Host = s.at.Scheme, s.at.Host
	return http.DefaultTransport.RoundTrip(r)
}

// Many compounds are asked for at once, flat and then as shapes.
func TestShapesAreAskedFor(t *testing.T) {
	t.Parallel()
	asked := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked++
		if !strings.Contains(r.URL.Path, "/cid/962,2519/") {
			http.Error(w, "not these", http.StatusNotFound)
		} else if r.URL.Query().Get("record_type") == "2d" {
			io.WriteString(w, flatWater)
		} else {
			io.WriteString(w, solidWater)
		}
	}))
	defer server.Close()
	at, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Transport: sentTo{at}}
	if all, err := AskShapes(context.Background(), client, []int{962, 2519}); err != nil || len(all) != 1 || asked != 2 {
		t.Errorf("%v, %v after %d requests", all, err, asked)
	}
	server.Close()
	if _, err := AskShapes(context.Background(), client, []int{962}); err == nil {
		t.Error("no answer is taken")
	}
}

// waters is a table of what water is made of.
func waters() *elements.Table {
	one := func(symbol, weight string) elements.Element {
		e := elements.Element{Symbol: symbol}
		e.Figures[elements.Weight] = elements.Value{Text: weight}
		return e
	}
	return &elements.Table{All: []elements.Element{one("H", "1.00784 to 1.00811"), one("O", "15.99903 to 15.99977")}}
}

const waterBox = "{{Chembox | MolarMass = 18.01528(33) g/mol | Density = 0.997 g/cm<sup>3</sup> | MeltingPtC = 0 | Odor = None }}"

// FR-190, FR-191, FR-203: a molecule's formula and its molar mass worked out from the
// standard atomic weights agree with its sources or it is refused.
func TestAMoleculeIsHeldToItsSources(t *testing.T) {
	t.Parallel()
	shapes, err := ReadShapes(flatWater, solidWater)
	if err != nil {
		t.Fatal(err)
	}
	read := func(change func(w *WrittenMolecule, s *Shape, box *string)) (mol.Atlas, error) {
		w, s, box := WrittenMolecule{Key: "water", Name: "Water", Family: "acids", Article: "Water", Compound: 962}, shapes[0], waterBox
		change(&w, &s, &box)
		all, _, err := Molecules([]WrittenMolecule{w}, []Shape{s}, map[string]string{"Water": box}, waters())
		return all, err
	}
	all, err := read(func(*WrittenMolecule, *Shape, *string) {})
	if err != nil {
		t.Fatal(err)
	}
	m := all.All[0]
	if m.Formula != "H₂O" || m.Mass.String() != "18.015" || m.Family != mol.Acids || m.Atoms[1].At[0] != 60.68 || m.Joins[0] != (mol.Join{A: 0, B: 1, Order: 1}) {
		t.Errorf("water is %+v", m)
	}
	if f, ok := facts.Find(m.Figures, facts.Density); !ok || inALine(f) != "997 kg/m³" {
		t.Errorf("its density is %v", f)
	}
	for name, change := range map[string]func(*WrittenMolecule, *Shape, *string){
		"a compound not asked for": func(w *WrittenMolecule, _ *Shape, _ *string) { w.Compound = 1 },
		"a family not known":       func(w *WrittenMolecule, _ *Shape, _ *string) { w.Family = "spices" },
		"no family":                func(w *WrittenMolecule, _ *Shape, _ *string) { w.Family = "" },
		"another formula":          func(w *WrittenMolecule, _ *Shape, _ *string) { w.Formula = "H₂O₂" },
		"another weight":           func(_ *WrittenMolecule, s *Shape, _ *string) { s.Weight = "18.115" },
		"no weight":                func(_ *WrittenMolecule, s *Shape, _ *string) { s.Weight = "" },
		"no article":               func(w *WrittenMolecule, _ *Shape, _ *string) { w.Article = "Pepper" },
		"another article's":        func(_ *WrittenMolecule, _ *Shape, box *string) { *box = strings.Replace(*box, "18.01528", "46.07", 1) },
	} {
		if all, err := read(change); err == nil || len(all.All) != 0 {
			t.Errorf("%s is taken", name)
		}
	}
}

// FR-191: a medicine's box is read by the names of a substance's.
func TestAMedicinesBox(t *testing.T) {
	t.Parallel()
	w := WrittenMolecule{Leave: map[string]string{"BoilingPtC": "of another form"}}
	box := w.box("{{Infobox drug | density = 1.40 | melting_point = 135 | melting_high = 136 | boiling_point = 140 | solubility = 3 }}")
	all, _ := boxed(box)
	var got []string
	for _, f := range all {
		got = append(got, inALine(f))
	}
	if said := strings.Join(got, "; "); !strings.Contains(said, "1,400 kg/m³") || !strings.Contains(said, "135 to 136 °C") || strings.Contains(said, "140") || !strings.Contains(said, "3 mg/mL (20 °C)") {
		t.Errorf("it is read as %q", said)
	}
	if got := clearer("at 20°C, 68 °F; 293 K (\u2212-isomer)"); strings.Contains(got, "°F") {
		t.Errorf("a remark is left as %q", got)
	}
}
