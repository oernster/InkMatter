package sources

import (
	"maps"
	"strings"
	"testing"

	"remarkablepro-common/domain/figures"

	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/superconductors"
	"remarkablepro-common/domain/passage"
)

// superElements are those the samples here are of.
func superElements() *elements.Table {
	table := &elements.Table{}
	for _, symbol := range strings.Fields("H C O P Fe Cu As Nb Sn Y Ba La Os") {
		table.All = append(table.All, elements.Element{Symbol: symbol, Name: symbol})
	}
	return table
}

const superHead = "the long names\nelement\tyear\ttc\thc2zero\tuhc2\tstr3"

func superText(lines ...string) []byte {
	return []byte(superHead + "\n" + strings.Join(lines, "\n") + "\n")
}

// What is in a sample is told by its formula: Oz and OX are oxygen of an amount
// nobody knows, D is heavy hydrogen, letters of no element are passed over.
func TestWhatASampleHolds(t *testing.T) {
	t.Parallel()
	for formula, want := range map[string]map[string]string{
		"Nb3Sn1":       {"Nb": "3", "Sn": "1"},
		"Y1Ba2Cu3Oz":   {"Y": "1", "Ba": "2", "Cu": "3", "O": "z"},
		"Y1Ba2Cu3O7-z": {"Y": "1", "Ba": "2", "Cu": "3", "O": "7-z"},
		"La1OX":        {"La": "1", "O": "1"},
		"Os1":          {"Os": "1"},
		"NbD":          {"Nb": "1", "H": "1"},
		"Nb0.5Rr2":     {"Nb": "0.5"},
	} {
		if got := superHolds(formula, superElements()); !maps.Equal(got, want) {
			t.Errorf("%s holds %v, not %v", formula, got, want)
		}
	}
}

// FR-122: the family of a report is told by the elements in it.
func TestTheFamilyOfASample(t *testing.T) {
	t.Parallel()
	for formula, want := range map[string]superconductors.Family{
		"Y1Ba2Cu3Oz": superconductors.Cuprate, "Ba1Fe2As2": superconductors.Iron, "La1Fe1P1O1": superconductors.Iron, "La1H10": superconductors.Hydride,
		"C1H1": superconductors.Other, "Nb3Sn1": superconductors.Other, "Fe1": superconductors.Other,
	} {
		if got := superFamily(superHolds(formula, superElements())); got != want {
			t.Errorf("%s is of family %d, not %d", formula, got, want)
		}
	}
}

func TestReadingTheTable(t *testing.T) {
	t.Parallel()
	of, err := ReadSuperCon(superText("Nb3Sn1\t1958\t18.05\t25\tT\tA15", "Nb3Sn1\t\t18\t250\tkOe\t", "Nb1\t1990\t\t\t\t", "the rest of a line"), superElements())
	if err != nil || len(of) != 2 {
		t.Fatalf("%d are read: %v", len(of), err)
	}
	if r := of[0]; r.Year != 1958 || r.Kelvin.String() != "18.05" || r.Field.String() != "25" || r.Built != "A15" {
		t.Errorf("the first is %+v", r)
	}
	if r := of[1]; r.Year != 0 || r.Field.Digits != 0 || r.Built != "" {
		t.Errorf("a field in another unit is taken: %+v", r)
	}
	for name, bad := range map[string][]byte{
		"nothing":                  nil,
		"heads alone":              []byte(superHead),
		"a column too few":         []byte("names\nelement\tyear\ttc\thc2zero\tuhc2\nNb1\t1990\t9\t\t\n"),
		"a temperature of letters": superText("Nb1\t1990\tcold\t\t\t"),
		"one under nothing":        superText("Nb1\t1990\t-4\t\t\t"),
		"a field of letters":       superText("Nb1\t1990\t9\tstrong\tT\t"),
		"a year of letters":        superText("Nb1\tlong ago\t9\t\t\t"),
	} {
		if _, err := ReadSuperCon(bad, superElements()); err == nil {
			t.Errorf("%s is taken", name)
		}
	}
}

func superOne(change func(*WrittenSuperconductor)) WrittenSuperconductors {
	w := WrittenSuperconductor{Key: "nb3sn", Name: "Niobium-tin", Family: "other", Kelvin: "18.3", Of: []string{"Nb3Sn1"},
		Words: passage.Passage{Article: "Niobium-tin", Sentences: []string{"It is brittle."}}, Said: Said{"List", []string{"Nb3Sn || 18.3"}}}
	change(&w)
	return WrittenSuperconductors{Built: map[string]string{"A15": "like tungsten"}, Superconductors: []WrittenSuperconductor{w}}
}

func superTable(t *testing.T) []SuperReport {
	t.Helper()
	of, err := ReadSuperCon(superText("Nb3Sn1\t1958\t18.3\t25\tT\tA15", "Nb3Sn1\t1954\t18.05\t24\tT\tAMOR", "Nb3Sn1\t1960\t0\t\t\t", "Nb3Sn1\t\t17\t\t\tFCC",
		"Nb3Sn1\t2020\t288\t\t\t", "La1H10\t2019\t250\t\t\tFCC", "Nb3Sn2\t1958\t9\t\t\t"), superElements())
	if err != nil {
		t.Fatal(err)
	}
	return of
}

// FR-120 and FR-124: a figure is held to its page; its reports, fields and structure
// come out of the table.
func TestASuperconductorIsHeldToItsSource(t *testing.T) {
	t.Parallel()
	pages := map[string]string{"List": "Nb3Sn || 18.3 || 1.5 to 2 K at 150 GPa"}
	all, err := Superconductors(superOne(func(*WrittenSuperconductor) {}), pages, superTable(t))
	if err != nil {
		t.Fatal(err)
	}
	o := all.All[0]
	if len(o.Reports) != 4 || o.Reports[0].Kelvin.String() != "17" || len(o.Fields) != 2 || o.Fields[0].String() != "24" || o.Built != "like tungsten" {
		t.Errorf("it is %+v", o)
	}
	if all.Zero != 1 || all.Undated != 1 || all.Many() != 5 {
		t.Errorf("%d of nothing, %d undated and %d by year", all.Zero, all.Undated, all.Many())
	}
	if said := SuperPassages(all); len(said) != 1 {
		t.Errorf("%d passages", len(said))
	}
	for name, change := range map[string]func(*WrittenSuperconductor){
		"another figure":            func(w *WrittenSuperconductor) { w.Kelvin = "19" },
		"a figure of letters":       func(w *WrittenSuperconductor) { w.Kelvin = "warm" },
		"a pressure not said":       func(w *WrittenSuperconductor) { w.Pressure = "at 150 GPa" },
		"a page not read":           func(w *WrittenSuperconductor) { w.Page = "Another" },
		"a family not known":        func(w *WrittenSuperconductor) { w.Family = "plastics" },
		"no such sample":            func(w *WrittenSuperconductor) { w.Of = []string{"Nb9Sn1"} },
		"a structure without words": func(w *WrittenSuperconductor) { w.Of = []string{"La1H*"} },
	} {
		if _, err := Superconductors(superOne(change), pages, superTable(t)); err == nil {
			t.Errorf("%s is taken", name)
		}
	}
}

// FR-121: a claim withdrawn takes the reports of its own year, which stand neither
// with the others' nor among the years.
func TestAClaimWithdrawnIsKeptApart(t *testing.T) {
	t.Parallel()
	in := superOne(func(*WrittenSuperconductor) {})
	in.Superconductors = append(in.Superconductors, WrittenSuperconductor{Name: "Claim", Family: "other", Kelvin: "288", Retracted: 2020, Of: []string{"Nb*Sn1"}, Said: Said{"List", []string{"288"}}})
	all, err := Superconductors(in, map[string]string{"List": "Nb3Sn || 18.3 288"}, superTable(t))
	if err != nil {
		t.Fatal(err)
	}
	if claim, kept := all.All[0], all.All[1]; len(claim.Reports) != 1 || len(kept.Reports) != 3 {
		t.Errorf("the claim has %v, the other %v", claim.Reports, kept.Reports)
	}
	for _, y := range all.Years {
		if y.Year == 2020 {
			t.Errorf("the claim stands in %d", y.Year)
		}
	}
}

func TestReadingARange(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]string{"4.2": "4.2 4.2", "1.5 to 2": "1.5 2"} {
		low, high, err := ReadRange(text)
		if got := low.String() + " " + high.String(); err != nil || got != want {
			t.Errorf("%q is read as %s: %v", text, got, err)
		}
	}
	for _, bad := range []string{"", "low to 2", "2 to high"} {
		if low, high, err := ReadRange(bad); err == nil {
			t.Errorf("%q is read as %v", bad, []figures.Decimal{low, high})
		}
	}
}
