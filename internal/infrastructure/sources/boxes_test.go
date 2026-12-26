package sources

import (
	"fmt"
	"strings"
	"testing"

	"remarkablepro-common/domain/solid"

	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/facts"
	"inkmatter/internal/domain/materials"
	"remarkablepro-common/domain/passage"
	"remarkablepro-common/infrastructure/wikibox"
)

// inALine is a figure in one line.
func inALine(f facts.Fact) string {
	return strings.TrimSpace(fmt.Sprintf("%s %s", f.String(), f.Note))
}

// FR-202: each field of a box is read with its unit, its range, how far off it may
// be and what it holds for, however the box writes them.
func TestABoxIsRead(t *testing.T) {
	t.Parallel()
	for field, want := range map[string]string{
		"Density = 5.316 g/cm<sup>3</sup>":                   "5,316 kg/m³",
		"Density = 2.17 g/cm<sup>3</sup> (20 °C)":            "2,170 kg/m³ 20 °C",
		"density = 7.2\u20137.6 g/cm<sup>3</sup>":            "7,200 to 7,600 kg/m³",
		"BandGap = 1.42 [[Electronvolt|eV]] (300 K, direct)": "1.42 eV 300 K, direct",
		"ThermalConductivity = 0.6 W/(cm·K)":                 "60 W/(m·K)",
		"MagSus = −16.2{{e|-6}} cm<sup>3</sup>/mol":          "−16.2 × 10⁻⁶ cm³/mol",
		"DeltaHf = −350.46±0.27 kJ·mol<sup>−1</sup>":         "−350.46 ± 0.27 kJ/mol",
		"gravity = 2.65":                   "2,650 kg/m³ by its specific gravity",
		"mohs = 7":                         "7 on Mohs' scale",
		"MeltingPtC = 1238":                "1,238 °C",
		"MeltingPtK = 1511":                "1,511 K",
		"MeltingPt = {{convert|1238|C|F}}": "1,238 °C",
		"MeltingPtC = 800 | MeltingPt_notes = (decomposes)":               "800 °C",
		"LattConst_a = 565.315 pm":                                        "565.315 pm a",
		"BoilingPtC = 2360 | BoilingPt_notes = (decomposes)":              "2,360 °C rather than boil",
		"LattConst_beta = 90.5":                                           "90.5 ° β",
		"color = Gray":                                                    "grey",
		"SpaceGroup = Fm{{overline|3}}m, #225":                            "Fm3̅m, No. 225",
		"SpaceGroup = Fm<U style=\"text-decoration: overline\">3</U>m":    "Fm3̅m",
		"system = [[Triclinic]]":                                          "triclinic",
		"luster = Vitreous \u2013 waxy to dull":                           "vitreous, waxy to dull",
		"refractive = ''n''<sub>ω</sub> = 1.564\u20131.595":               "1.564 to 1.595 the ordinary ray",
		"symmetry = R3 | unit cell = a = 4.98(3) Å, c = 17.06 Å; Z = 6":   "R3; 498 ± 3 pm a; 1,706 pm c; 6",
		"Coordination = Tetrahedral (Zn<sup>2+</sup>)":                    "tetrahedral (Zn²⁺)",
		"Solubility = {{plainlist|\n* 0.1 g/L (0 °C)\n* 0.2 g/L (9 °C)}}": "0.1 g/L (0 °C), 0.2 g/L (9 °C)",
	} {
		all, passed := boxed(wikibox.Material("{{Chembox | " + field + "}}"))
		var got []string
		for _, f := range all {
			got = append(got, inALine(f))
		}
		if passed != nil || strings.Join(got, "; ") != want {
			t.Errorf("%s: %q, %v, not %q", field, strings.Join(got, "; "), passed, want)
		}
	}
}

// What a box says that is no figure is told of, never read as something else.
func TestWhatIsPassedOverIsTold(t *testing.T) {
	t.Parallel()
	for _, field := range []string{"Density = 5.3", "BandGap = 1.4 kg/m<sup>3</sup>", "MeltingPtC = pressure dependent", "gravity = variable", "refractive = opaque", "melt = high"} {
		all, passed := boxed(wikibox.Material("{{Chembox | " + field + "}}"))
		if len(all) != 0 || passed == nil {
			t.Errorf("%s is read as %v", field, all)
		}
	}
	for _, field := range []string{"SpaceGroup = List of space groups#Triclinic", "color = n/a", "color ="} {
		if all, passed := boxed(wikibox.Material("{{Chembox | " + field + "}}")); len(all) != 0 || passed != nil {
			t.Errorf("%s is read as %v, %v", field, all, passed)
		}
	}
}

// salt is a table of two elements whose cell of halite weighs what salt does.
func salt() *elements.Table {
	one := func(z int, symbol, name string, weight float64) elements.Element {
		e := elements.Element{Z: z, Symbol: symbol, Name: name}
		e.Figures[elements.Weight] = elements.Value{Text: "1", Low: weight}
		return e
	}
	return &elements.Table{All: []elements.Element{one(11, "Na", "Sodium", 22.99), one(17, "Cl", "Chlorine", 35.45)}}
}

const saltBox = "{{Chembox | Density = 2.17 g/cm<sup>3</sup> | LattConst_a = 564.02 pm}}"

// FR-203: atoms are drawn only where a cell of them weighs what the material does.
func TestACellIsHeldToItsDensity(t *testing.T) {
	t.Parallel()
	in := Boxed{Key: "salt", Name: "Salt", Formula: "NaCl", Family: "salts", Kind: "halite", Atoms: []string{"Na", "Cl"}, Words: passage.Passage{Article: "Salt"}}
	made := func(b Boxed, box string) (materials.Material, error) {
		out, _, err := FromBoxes([]Boxed{b}, map[string]string{"Salt": box}, salt())
		if len(out) == 0 {
			return materials.Material{}, err
		}
		return out[0], err
	}
	m, err := made(in, saltBox)
	if err != nil || len(m.Structure.Atoms) != 8 || m.Family != materials.Salts || m.Structure.A.String() != "564.02" {
		t.Errorf("salt is %+v, %v", m, err)
	}
	plain := in
	plain.Kind = ""
	if m, err := made(plain, saltBox); err != nil || m.Structure.Shape != solid.Undrawn {
		t.Errorf("one of no kind is %+v, %v", m, err)
	}
	for name, change := range map[string]func(*Boxed) string{
		"another kind":       func(b *Boxed) string { b.Kind = "caesium chloride"; return saltBox },
		"a kind not known":   func(b *Boxed) string { b.Kind = "loose"; return saltBox },
		"an atom too few":    func(b *Boxed) string { b.Atoms = b.Atoms[:1]; return saltBox },
		"a family not known": func(b *Boxed) string { b.Family = "spices"; return saltBox },
		"no edge":            func(*Boxed) string { return "{{Chembox | Density = 2.17 g/cm<sup>3</sup>}}" },
		"no second edge":     func(b *Boxed) string { b.Kind = "tungsten carbide"; return saltBox },
		"no density":         func(*Boxed) string { return "{{Chembox | LattConst_a = 564.02 pm}}" },
		"twice as dense":     func(*Boxed) string { return strings.Replace(saltBox, "2.17", "4.34", 1) },
		"no such page":       func(b *Boxed) string { b.Words.Article = "Pepper"; return saltBox },
	} {
		b := in
		box := change(&b)
		if _, err := made(b, box); err == nil {
			t.Errorf("%s is taken", name)
		}
	}
}

// FR-201: a metal's figures are its element's except for those of an atom alone; one
// already among the materials is not made twice.
func TestTheMetals(t *testing.T) {
	t.Parallel()
	iron := elements.Element{Z: 26, Symbol: "Fe", Name: "Iron", More: []facts.Fact{
		{Of: facts.Built, Value: "body-centred cubic"}, {Of: facts.Edge, Value: "286.65", Unit: "pm", Note: "a"}, {Of: facts.Shells, Value: "2, 8, 14, 2"},
	}}
	iron.Figures[elements.Weight] = elements.Value{Text: "55.845", Low: 55.845}
	iron.Figures[elements.Density] = elements.Value{Text: "7,874", Low: 7874}
	loose, heavy, gas := iron, iron, iron
	loose.Symbol, loose.More = "Co", []facts.Fact{{Of: facts.Built, Value: "unheard of"}, iron.More[1]}
	heavy.Symbol, heavy.Figures[elements.Density] = "Mn", elements.Value{Text: "20,000", Low: 20000}
	gas.Z, gas.Symbol = 18, "Ar"
	table := &elements.Table{All: []elements.Element{iron, loose, heavy, gas}}
	out, undrawn := Metals(table, nil)
	if len(out) != 3 || len(out[0].Structure.Atoms) != 2 || out[1].Structure.Shape != solid.Undrawn || out[2].Structure.Shape != solid.Undrawn {
		t.Errorf("the metals are %+v", out)
	}
	if _, has := facts.Find(out[0].Figures, facts.Shells); has {
		t.Error("a metal has an atom's shells")
	}
	if undrawn == nil || !strings.Contains(undrawn.Error(), "unheard of") {
		t.Errorf("undrawn: %v", undrawn)
	}
	if again, _ := Metals(table, out); len(again) != 0 {
		t.Errorf("made twice: %+v", again)
	}
}
