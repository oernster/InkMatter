package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "inkmatter/internal/application"
	"inkmatter/testkit"
)

// formCalled is the count of a form by its name.
func formCalled(t *testing.T, name string) int {
	t.Helper()
	_, all := opened().EveryStructure()
	i := slices.IndexFunc(all, func(s Solid) bool { return s.Name == name })
	if i < 0 {
		t.Fatalf("there is no %s", name)
	}
	return i
}

func besides(p FormsPage) string {
	return labels(p.Rows, func(r FormsRow) string { return r.Label + ": " + strings.Join(r.Values, " | ") })
}

// FR-160: at least nine compositions, each with its forms and their systems.
func TestOneRecipeSeveralCrystals(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Crystals)
	title, all := d.TheCrystals()
	same(t, "the title", title, "One recipe, several crystals")
	if len(all) < 9 {
		t.Errorf("only %d compositions", len(all))
	}
	for _, c := range all {
		if len(c.Forms) < 2 {
			t.Errorf("%s has %d forms", c.Name, len(c.Forms))
		}
		for _, f := range c.Forms {
			if f.System == "" {
				t.Errorf("%s has no system", f.Name)
			}
		}
	}
	same(t, "carbon's", labels(all[0].Forms, func(f FormName) string { return f.Name + ", " + f.System }), "Diamond, cubic; Graphite, hexagonal; C₆₀ fullerene, a molecule; Graphene, a sheet")
	same(t, "its article", d.Article(), "")
	same(t, "over it", d.Head().Title+", "+d.Head().Kind, "Crystals, Measured")
	has(t, d.Head().Credit, "Crystallography Open Database")
	same(t, "its notes", d.NotesLabel(), "")
	d.Move(1)
	same(t, "nowhere to go", d.Page().Crystals, CrystalsAt{})
}

// FR-160: carbon's forms side by side with their densities; the fourth shows when
// asked for.
func TestFormsSideBySide(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenComposition(0)
	p := d.TheForms()
	same(t, "the page", p.Title+", "+p.Formula+", "+p.Place, "Carbon, four ways, C, 1 of 9")
	same(t, "the figures", besides(p), "Density: 3,515 kg/m³ | 2,266 kg/m³ | 1,650 kg/m³; Hardness, Mohs: 10 | 1 to 2 | not known; "+
		"Conducts heat: 900 to 2,300 W/(m·K) | 146 to 246 W/(m·K) | not known; Band gap: 5.47 eV | not known | not known; Bends light: 2.418 | not known | not known; "+
		"Resistivity: 10¹¹ to 10¹⁸ Ω·m | 7.837 µΩ·m | not known; Neighbours of C: 4 | 3 | 3; How far, worked out: 154 pm | 142 pm | 140 pm")
	same(t, "the first and more", !p.Earlier && p.Later && p.More, true)
	same(t, "the article", d.Article(), "Allotropes of carbon")
	has(t, d.Head().Credit, "Tap a form for its structure's entry")
	shown := func() string { return labels(d.TheForms().Forms, func(s Solid) string { return s.Name }) }
	d.AnotherForm()
	same(t, "the next", shown(), "Graphite; C₆₀ fullerene; Graphene")
	d.AnotherForm()
	same(t, "round again", shown(), "Diamond; Graphite; C₆₀ fullerene")
	d.OpenComposition(formCalled(t, "Graphene"))
	same(t, "one opened from the list", shown(), "Graphite; C₆₀ fullerene; Graphene")
	d.Move(-1)
	same(t, "none before", d.TheForms().Title, "Carbon, four ways")
	for range 20 {
		d.Move(1)
	}
	p = d.TheForms()
	same(t, "the last", p.Title+p.Place, "Tin, two ways9 of 9")
	same(t, "none after", p.Later || p.More, false)
	d.OpenComposition(formCalled(t, "Calcite"))
	same(t, "both rays and one not drawn", besides(d.TheForms()), "Density: 2,710 kg/m³ | 2,940 kg/m³ | 2,540 kg/m³; Hardness, Mohs: 3 | 3.5 to 4 | 3; "+
		"Bends light: 1.486 to 1.660 | 1.550 to 1.650 | 1.550 to 1.650; Neighbours of Ca: 6 | 9 | not known; How far, worked out: 236 pm | 242 to 265 pm | not known")
}

// FR-160: where each form is stable is told only where a page of the extreme phases
// has the substance.
func TestWhereEachIsStable(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenComposition(formCalled(t, "Rutile"))
	same(t, "a button that leads nowhere", d.TheForms().Stable, false)
	d.WhereStable()
	same(t, "with no such page", d.Page().Subject, Crystals)
	for form, want := range map[string]string{"Quartz": "Silica", "Diamond": "Carbon"} {
		d.OpenComposition(formCalled(t, form))
		same(t, form+" with one", d.TheForms().Stable, true)
		d.WhereStable()
		same(t, "the page", d.Page().Subject, Extremes)
		same(t, "its substance", d.TheExtreme().Name, want)
		same(t, "the composition as it was left", d.Page().Crystals.View, SideBySide)
	}
}

// FR-161: calcite and aragonite are drawn, each with its entry and its authors.
func TestAFormNamesItsEntry(t *testing.T) {
	t.Parallel()
	d := opened()
	for name, want := range map[string][2]string{
		"Calcite":    {"Built as: trigonal, 30 atoms to a cell at 295 K; By: Ishizawa, Setoguchi and Yanagisawa, 2013", "Database, 1547350."},
		"Aragonite":  {"Built as: orthorhombic, 20 atoms to a cell; By: de Villiers, 1971", "Database, 5000085."},
		"Diamond":    {"Built as: cubic, 8 atoms to a cell at 20 °C; Edges from: Arblaster, 2018", "Figures and words: Wikipedia"},
		"Graphene":   {"Built as: a sheet; Edges from: Wikipedia's article", "Figures and words: Wikipedia"},
		"Gamma iron": {"Built as: cubic, 4 atoms to a cell at 916 °C; Edges from: Cardarelli, 2008", "Figures and words: Wikipedia"},
	} {
		d.OpenForm(formCalled(t, name))
		p := d.TheForm()
		same(t, name, labels(p.Built, func(r atlas.Row) string { return strings.TrimSpace(r.Label + ": " + r.Value + " " + r.Note) }), want[0])
		has(t, d.Head().Credit, want[1])
		if !p.Drawn || len(p.Model.Balls) == 0 || len(p.Atoms) == 0 || len(p.Rows) == 0 {
			t.Errorf("%s: drawn %v with %d atoms of %d kinds and %d figures", name, p.Drawn, len(p.Model.Balls), len(p.Atoms), len(p.Rows))
		}
	}
	same(t, "a density no source gives", func() string { d.OpenForm(formCalled(t, "Gamma iron")); return rows(d.TheForm().Rows) }(), rows([]atlas.Row{{Label: "Density", Value: "not known", Short: "not known"}}))
}

// FR-162: a form with no usable structure has its figures and the words that say so.
func TestAFormThatIsNotDrawn(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenForm(formCalled(t, "Vaterite"))
	p := d.TheForm()
	same(t, "drawn", p.Drawn, false)
	has(t, p.Note, "Its atoms are not drawn.", "No free file")
	has(t, rows(p.Rows), "2,540 kg/m³")
	same(t, "how it is built", rows(p.Built), rows([]atlas.Row{{Label: "Built as", Value: "hexagonal"}}))
}

// FR-160: every form's page and its figures; the arrows go through them all.
func TestEveryForm(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Crystals)
	d.EveryForm()
	title, all := d.EveryStructure()
	same(t, "the title", title, "All structures")
	d.OpenForm(0)
	for i, f := range all {
		same(t, "the form", d.TheForm().Name, f.Name)
		d.FormFigures()
		s := d.TheFormSheet()
		same(t, "its figures are of", s.Name, f.Name)
		same(t, "back to", s.At, i)
		found := 0
		for _, g := range s.Groups {
			for _, r := range g.Rows {
				if r.Label == "Density" {
					found++
				}
			}
		}
		if found == 0 {
			t.Errorf("%s says nothing of its density", f.Name)
		}
		d.OpenForm(i)
		d.Move(1)
	}
	d.Move(1)
	same(t, "the last", d.TheForm().Name, "Grey tin")
	d.OpenForm(0)
	d.Move(-1)
	same(t, "the first", d.TheForm().Name, "Diamond")
	d.First()
	same(t, "the list", d.Page().Crystals.View, AllCrystals)
}

// FR-006, FR-014, FR-100: each page of crystals is bookmarked, found and written
// about by its name.
func TestCrystalsAreKept(t *testing.T) {
	t.Parallel()
	d := opened()
	names := []string{}
	keep := func(open func()) {
		open()
		d.Keep()
		kept, _ := d.Bookmarks()
		names = append(names, kept[0].Name+" "+d.NotesLabel()+" "+d.Article())
	}
	d.Show(Crystals)
	keep(func() {})
	keep(d.EveryForm)
	keep(func() { d.OpenComposition(formCalled(t, "Quartz")) })
	keep(func() { d.OpenForm(formCalled(t, "Quartz")) })
	keep(d.FormFigures)
	same(t, "their names", strings.Join(names, "; "), "One recipe, several crystals  ; All structures  ; Silica, five ways Notes Silicon dioxide; Quartz Notes Quartz; Quartz, every figure Notes Quartz")

	i := slices.IndexFunc(d.Find("vaterite").Rows, func(l atlas.Listed) bool { return l.Name == "Vaterite" })
	if i < 0 {
		t.Fatal("vaterite is not found")
	}
	d.Look(d.Find("vaterite").Rows[i].At)
	same(t, "found", d.TheForm().Name, "Vaterite")
	bad := opened(Page{Subject: Crystals, Crystals: CrystalsAt{View: OneForm, Form: 999}}, Page{Subject: Crystals, Crystals: CrystalsAt{View: 99}})
	for _, i := range []int{0, 1} {
		bad.Return(i)
		same(t, "a place that is not there", bad.Page().Crystals, CrystalsAt{})
	}
	d.Show(Crystals)
	has(t, about(d.Figures()), "public domain by their own notice", "worked out here")
	same(t, "the tile", testkit.Sources().Crystals.Compositions[0].Forms[1].Name, d.TheFront().Crystals.Halves[1].Name)
}
