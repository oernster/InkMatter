package sources

import (
	"math"
	"testing"

	"inkmatter/internal/domain/electromagnetism"
	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/facts"
	"inkmatter/internal/domain/materials"
)

// electroNear reports whether two resistivities are one but for rounding.
func electroNear(got, want float64) bool { return math.Abs(got-want) <= 1e-9*want }

// FR-170: a resistivity is read in ohm metres, a range as its two ends.
func TestAResistivityIsRead(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		value, unit, rough string
		low, high          float64
	}{
		{"15.87", "nΩ·m", "", 15.87e-9, 15.87e-9}, {"1.2 to 1.5", "µΩ·m", "", 1.2e-6, 1.5e-6}, {"10¹¹ to 10¹⁵", "Ω·m", "", 1e11, 1e15},
		{"2.5 × 10³", "Ω·m", "", 2.5e3, 2.5e3}, {"more than 10¹²", "Ω·m", "more than", 1e12, 1e12}, {"about 5 × 10⁻⁴", "Ω·m", "about", 5e-4, 5e-4},
	} {
		r, err := conducting(facts.Fact{Value: c.value, Unit: c.unit})
		if err != nil || r.Rough != c.rough || !electroNear(r.Low.Float(), c.low) || !electroNear(r.High.Float(), c.high) {
			t.Errorf("%s %s is read as %+v: %v", c.value, c.unit, r, err)
		}
	}
	for _, bad := range []facts.Fact{{Value: "5", Unit: "ohms"}, {Value: "little", Unit: "Ω·m"}, {Value: "5 to more", Unit: "Ω·m"}} {
		if r, err := conducting(bad); err == nil {
			t.Errorf("%s %s is read as %+v", bad.Value, bad.Unit, r)
		}
	}
}

func TestARowOfResistivities(t *testing.T) {
	t.Parallel()
	r, err := inRow([]string{"| Glass", "|{{val|e=11}} to {{val|1.5|e=15}}"})
	if err != nil || !electroNear(r.Low.Float(), 1e11) || !electroNear(r.High.Float(), 1.5e15) {
		t.Errorf("a range is read as %+v: %v", r, err)
	}
	for name, bad := range map[string]string{"none": "| Glass", "three": "{{val|1}} {{val|2}} {{val|3}}", "letters": "{{val|much|e=3}}"} {
		if r, err := inRow([]string{bad}); err == nil {
			t.Errorf("%s: %+v is taken", name, r)
		}
	}
}

// FR-171 and FR-173: an order is what a thing's own words give; one with a temperature
// and no kind is not known.
func TestHowLongAnOrderLasts(t *testing.T) {
	t.Parallel()
	is := func(v string) facts.Fact { return facts.Fact{Of: facts.Magnetism, Value: v} }
	curie := facts.Fact{Of: facts.Curie, Value: "627", Unit: "K"}
	for name, c := range map[string]struct {
		all   []facts.Fact
		order electromagnetism.Order
		until string
	}{
		"by its curie point": {[]facts.Fact{is("ferromagnetic"), curie}, electromagnetism.Ferro, "627"},
		"by its words":       {[]facts.Fact{is("antiferromagnetic below 230 K")}, electromagnetism.Antiferro, "230"},
		"of no kind":         {[]facts.Fact{curie}, electromagnetism.Unknown, "627"},
		"of another kind":    {[]facts.Fact{is("paramagnetic"), curie}, electromagnetism.Unknown, "627"},
	} {
		m, ok := lasting(c.all)
		if !ok || m.Order != c.order || m.Lasts.Low.String() != c.until {
			t.Errorf("%s: %+v", name, m)
		}
	}
	if m, ok := lasting([]facts.Fact{is("ferromagnetic")}); ok {
		t.Errorf("without a temperature it lasts to %+v", m.Lasts)
	}
}

func electroMade() (WrittenElectromagnetism, map[string]string) {
	in := WrittenElectromagnetism{
		Conductors: []WrittenConductor{{Name: "Glass", Said: Said{"Table", []string{"Glass {{val|1|e=11}}"}}}, {Name: "Tin", Said: Said{"Table", []string{"Tin {{val|9|e=9}}"}}}},
		Magnets: []WrittenMagnet{
			{Name: "Alnico", Lasts: "700 to 860", Celsius: true, Order: "ferro", Kind: Said{"Table", []string{"it is ferromagnetic"}}, Said: Said{"Table", []string{"700 to 860"}}},
			{Name: "Tin", Lasts: "5", Said: Said{"Table", []string{"5"}}},
		},
	}
	return in, map[string]string{"Table": "Glass {{val|1|e=11}} it is ferromagnetic 700 to 860 at 5 Tin {{val|9|e=9}}"}
}

func electroHeld(unit string) ([]materials.Material, *elements.Table) {
	resists := func(value, unit, note string) facts.Fact {
		return facts.Fact{Of: facts.Resistivity, Value: value, Unit: unit, Note: note}
	}
	held := []materials.Material{
		{Key: "tin", Name: "Tin", Element: "Sn", Figures: []facts.Fact{resists("115", unit, ""), {Of: facts.Curie, Value: "4"}}},
		{Key: "graphite", Name: "Graphite"},
	}
	table := &elements.Table{All: []elements.Element{
		{Symbol: "Sn", Name: "Tin", More: []facts.Fact{resists("1", "nΩ·m", "")}}, {Symbol: "C", Name: "Carbon", More: []facts.Fact{resists("7", "µΩ·m", "graphite")}},
		{Symbol: "Ho", Name: "Holmium", More: []facts.Fact{resists("814", "nΩ·m", ""), {Of: facts.Curie, Value: "20"}}},
	}}
	return held, table
}

// A figure held wins over one written down; graphite's is not carbon's; degrees
// Celsius become kelvin.
func TestEveryConductorAndMagnet(t *testing.T) {
	t.Parallel()
	in, pages := electroMade()
	held, table := electroHeld("nΩ·m")
	all, err := Electromagnetism(in, pages, held, table)
	if err != nil {
		t.Fatal(err)
	}
	names := ""
	for _, c := range all.Conductors {
		names += c.Name + " " + c.Resists.Low.String() + "; "
	}
	for _, m := range all.Magnets {
		names += m.Name + " " + m.Lasts.Low.String() + " to " + m.Lasts.High.String() + "; "
	}
	if want := "Tin 0.000000115; Holmium 0.000000814; Glass 100,000,000,000; Alnico 973 to 1,133; Holmium 20 to 20; Tin 4 to 4; "; names != want {
		t.Errorf("they are %s", names)
	}
}

func TestElectromagnetismIsHeldToItsSource(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(*WrittenElectromagnetism){
		"a row not there":      func(w *WrittenElectromagnetism) { w.Conductors[0].Says = []string{"Glass {{val|2|e=11}}"} },
		"a row of no figure":   func(w *WrittenElectromagnetism) { w.Conductors[0].Says = []string{"Glass"} },
		"another temperature":  func(w *WrittenElectromagnetism) { w.Magnets[0].Lasts = "710 to 860" },
		"one of letters":       func(w *WrittenElectromagnetism) { w.Magnets[0].Lasts = "hot" },
		"an order not known":   func(w *WrittenElectromagnetism) { w.Magnets[0].Order = "strong" },
		"an order not said":    func(w *WrittenElectromagnetism) { w.Magnets[0].Kind.Says = []string{"it is ferrimagnetic"} },
		"an order of no page":  func(w *WrittenElectromagnetism) { w.Magnets[0].Kind.Page = "Another" },
		"a magnet of no page ": func(w *WrittenElectromagnetism) { w.Magnets[0].Page = "Another" },
	} {
		in, pages := electroMade()
		change(&in)
		held, table := electroHeld("nΩ·m")
		if _, err := Electromagnetism(in, pages, held, table); err == nil {
			t.Errorf("%s is taken", name)
		}
	}
	in, pages := electroMade()
	held, table := electroHeld("furlongs")
	if _, err := Electromagnetism(in, pages, held, table); err == nil {
		t.Error("a unit nobody knows is taken")
	}
}
