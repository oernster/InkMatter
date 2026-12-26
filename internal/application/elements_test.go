package application_test

import (
	"strings"
	"testing"

	. "inkmatter/internal/application"
	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/nuclides"
	"inkmatter/internal/domain/words"
	"remarkablepro-common/application/atlas"
	commonkit "remarkablepro-common/testkit"
)

// value is what a page's row says after its label, with its note.
func value(t *testing.T, rows []atlas.Row, label string) string {
	t.Helper()
	for _, r := range rows {
		if r.Label == label {
			return strings.TrimSpace(r.Note + " " + r.Value)
		}
	}
	return "no row " + label
}

// FR-021 to FR-024: what each cell says and what the key does.
func TestTheTable(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Elements)
	page := d.TheTable()
	same(t, "neon's letter", page.Cells[9].Value, "G")
	same(t, "families", len(page.Keys), int(elements.FamilyCount))
	same(t, "a question", page.Asks, "")

	d.Colour(elements.Blocks)
	page = d.TheTable()
	same(t, "helium's block", page.Cells[1].Value, "s")
	same(t, "iron's", value(t, page.Rows, "Block"), "d")
	d.Colour(elements.State)
	page = d.TheTable()
	same(t, "bromine's state", page.Cells[34].Value, "L")
	same(t, "a state nobody has seen is marked", page.Cells[117].Marked, true)

	for p := elements.Weight; p < elements.Properties; p++ {
		if p == elements.State {
			continue
		}
		d.Colour(p)
		page = d.TheTable()
		with := 0
		for _, c := range page.Cells {
			if c.Set != None {
				with++
			} else {
				same(t, "a cell with no value", c.Value, "?")
			}
		}
		none := page.Keys[len(page.Keys)-1]
		same(t, page.Title+": those with none", none.Words, "None given: "+atlas.Count(118-with))
		same(t, "keys", len(page.Keys), 8)
	}

	d.Colour(elements.Melting)
	page = d.TheTable()
	iron := page.Cells[25]
	same(t, "iron melts", iron.Value, "1811")
	same(t, "in its band", page.Keys[iron.Set].Words, "1768 to 2125")
	same(t, "iron is not marked", iron.Marked, false)
	same(t, "oganesson is", page.Cells[117].Marked, true)
	same(t, "in the strip", value(t, page.Rows, "Melting point"), "1,811 K")
	d.Colour(elements.Ionisation)
	if note := d.TheTable().Note; !strings.Contains(note, "16 or 17") {
		t.Errorf("%q", note)
	}
	d.Colour(elements.Weight)
	same(t, "bands all alike", d.TheTable().Note, "Each colour holds 12 elements.")
	d.Colour(elements.Year)
	if note := d.TheTable().Note; !strings.Contains(note, "equal figures sharing one") || strings.Contains(note, "marked") {
		t.Errorf("%q", note)
	}
	labels, on := d.Choices()
	same(t, "choices", len(labels), 13)
	same(t, "the one showing", labels[on], "Year of discovery")
}

// FR-025: a tap on a cell chooses its element.
func TestChoosing(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Elements)
	d.Choose(43)
	page := d.TheTable()
	same(t, "the element", page.Name+page.Symbol+page.Lower, "TechnetiumTctechnetium")
	// FR-027: no weight, so its longest-lived nuclide's mass number, said to be one.
	same(t, "its mass number", value(t, page.Rows, "Mass number"), "of its longest-lived nuclide (97)")
	same(t, "its article", d.Article(), "Technetium")
}

// FR-026 to FR-029 and FR-031.
func TestAnElement(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenElement(6)
	c := d.TheElement()
	same(t, "the place", c.Place, "6 of 118")
	if len(c.Natural) != 2 || c.Natural[0] != (Part{"C-12", "98.94%", 0.9894}) || c.Natural[1].Share != "1.06%" {
		t.Errorf("carbon in nature is %v", c.Natural)
	}
	for label, want := range map[string]string{
		"Atomic weight": "12.0096 to 12.0116", "Electrons": "[He] 2s² 2p²", "Group, period, block": "14, 2, p", "Sublimes at": "3,915 K",
		"Density": "graphite, near room temperature 2,266 kg/m³", "Electronegativity": "Pauling's scale 2.55", "Melts at": "no row Melts at",
	} {
		same(t, label, value(t, c.Rows, label), want)
	}
	if !strings.HasPrefix(c.Words, "Carbon") {
		t.Errorf("%q", c.Words)
	}
	d.OpenElement(16)
	same(t, "sulfur melts", value(t, d.TheElement().Rows, "Melts at"), "alpha 388.36 K")
	d.OpenElement(15)
	same(t, "red phosphorus sublimes", value(t, d.TheElement().Rows, "Sublimes at"), "red about 689.2 to 863 K")
	d.OpenElement(60)
	same(t, "neodymium has no group", value(t, d.TheElement().Rows, "Group, period, block"), "none, 6, f")
	d.OpenElement(26)
	iron := d.TheElement()
	same(t, "iron melts", value(t, iron.Rows, "Melts at"), "1,811 K")
	same(t, "its weight in short", iron.Rows[0].Short, "55.845")
	if len(iron.Shells) != 4 || iron.Shells[2] != 14 {
		t.Errorf("iron's shells are %v", iron.Shells)
	}
	d.OpenElement(118)
	og := d.TheElement()
	for label, want := range map[string]string{
		"Melts at": "325 ± 15 K, predicted", "Electronegativity": "not known", "Oxidation states": "not known", "Electrons": "[Rn] 5f¹⁴ 6d¹⁰ 7s² 7p⁶, predicted",
	} {
		same(t, label, value(t, og.Rows, label), want)
	}
	same(t, "nothing after it", og.Later, false)
	d.Move(1)
	same(t, "the last stays", d.TheElement().Z, 118)
	d.Move(-1)
	same(t, "the one before", d.TheElement().Name, "Tennessine")
}

// FR-030: copper beside iron and what has no like in the other.
func TestTwoElements(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenElement(29)
	same(t, "the question", d.CompareWith(1), "Which element beside copper?")
	d.Beside(1, 26)
	p := d.Compared()
	same(t, "the names", p.Names[0]+p.Lower[1]+p.Symbols[1], "CopperironFe")
	density := p.Rows[1]
	same(t, "the unit is said once", density.Unit+density.Values[0].Value+density.Values[1].Value, "kg/m³8,9357,874")
	same(t, "the longer bar", density.Bars[0], 1.0)
	same(t, "a form", p.Rows[7].Values[1].Note, "low spin")
	if !strings.Contains(p.Note, "not strictly alike") {
		t.Errorf("%q", p.Note)
	}
	d.Beside(0, 6)
	same(t, "the other question", d.CompareWith(0), "Which element beside iron?")
	p = d.Compared()
	same(t, "carbon does not melt", p.Rows[2].Values[0].Value+" "+p.Rows[2].Values[0].Note, "sublimes at 3,915 K")
	same(t, "not known", p.Rows[3].Values[0].Value, "not known")
	d.Beside(0, 118)
	d.Beside(1, 43)
	p = d.Compared()
	same(t, "a mass number", p.Rows[0].Values[0].Value, "(294)")
	same(t, "a doubt", p.Rows[2].Values[0].Note, "predicted")
	asks := d.Asking("Which?")
	same(t, "the table asks", asks.Asks+asks.Cells[9].Value, "Which?G")
}

// Bands that all hold as many say so in one number; with no doubt there is no
// word on marks.
func TestAMadeUpTable(t *testing.T) {
	t.Parallel()
	of := &elements.Table{}
	some := []nuclides.Nuclide{{Z: 6, N: 8}}
	for z := 1; z <= 118; z++ {
		e := elements.Element{Z: z, Symbol: "X", Name: "Xium", Config: "1s¹"}
		if z <= elements.Bands {
			e.Figures[elements.Melting] = elements.Value{Text: "1", Low: float64(z)}
		}
		of.All = append(of.All, e)
		some = append(some, nuclides.Nuclide{Z: z, N: z})
	}
	chart := nuclides.NewChart(some)
	d := Open(Sources{Table: of, Chart: chart, Book: words.Book{}}, &commonkit.Kept[atlas.State[Page]]{}, &commonkit.Notebooks[string]{}, nil)
	d.Show(Elements)
	d.Colour(elements.Melting)
	same(t, "the note", d.TheTable().Note, "Each colour holds 1 elements.")
}
