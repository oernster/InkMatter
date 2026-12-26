package application_test

import (
	"fmt"
	"slices"
	"testing"

	"remarkablepro-common/application/atlas"

	"inkmatter/internal/domain/electromagnetism"
	"inkmatter/internal/domain/facts"

	. "inkmatter/internal/application"
	"inkmatter/testkit"
)

// scaleRow is the place of a row of the list showing.
func scaleRow(t *testing.T, p ScaledPage, name string) int {
	t.Helper()
	i := slices.IndexFunc(p.Rows, func(r ScaledRow) bool { return r.Name == name })
	if i < 0 {
		t.Fatalf("%s is not in the list", name)
	}
	return i
}

// FR-170: the materials by resistivity, a range drawn and written as one.
func TestTheConductors(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Electromagnetism)
	p := d.TheScale()
	says := func(name string) string {
		r := p.Rows[scaleRow(t, p, name)]
		return fmt.Sprint(p.Keys[r.Of].Name, ", ", r.Value, ", ", r.High > r.Low)
	}
	same(t, "silver", says("Silver"), "Metal, 1.587 × 10⁻⁸ Ω·m, false")
	same(t, "the least", p.Rows[0].Name, "Silver")
	same(t, "glass", says("Glass"), "Insulator, 10¹¹ to 10¹⁵ Ω·m, true")
	for i, r := range p.Rows {
		if i > 0 && r.Low < p.Rows[i-1].Low {
			t.Errorf("%s resists less than what stands before it", r.Name)
		}
		if r.Low <= 0 || r.High > 1 || r.Low > r.High {
			t.Errorf("the bar of %s goes from %v to %v", r.Name, r.Low, r.High)
		}
	}
	same(t, "a condition of its own", p.Rows[scaleRow(t, p, "Rhodium")].Aside, "at 0 °C")
	same(t, "none for most", p.Rows[0].Aside, "")
	same(t, "the first mark", p.Ticks[0].Label, "10⁻⁸")
	same(t, "two borders", len(p.Marks), 2)
	same(t, "none is marked", p.Last, NoRow)
	has(t, d.Apart(), "PTFE resists about 10³¹ times as much as silver")
	has(t, d.Head().Credit, "Wikipedia, CC BY-SA 4.0", "20 °C")
	same(t, "the article", d.Article(), "Electrical resistivity and conductivity")
	d.Move(1)
	same(t, "nothing to move among", d.Page().Electromagnetism, ElectromagnetismAt{})
}

// FR-171: the magnets by how warm their order lasts, with room temperature marked.
// FR-173: a kind that no source gives is said not to be known.
func TestTheMagnets(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Electromagnetism)
	d.ShowMagnetism(true)
	p := d.TheScale()
	says := func(name string) string {
		r := p.Rows[scaleRow(t, p, name)]
		return r.Aside + ", " + r.Value
	}
	same(t, "iron", says("Iron"), "ferro, 1,043 K")
	same(t, "nickel oxide", says("Nickel(II) oxide"), "antiferro, 525 K")
	same(t, "strontium ferrite", says("Strontium ferrite"), "kind not known, 723 K")
	same(t, "the mark", p.Marks[0].Label, "20 °C")
	unknown := 0
	for i, r := range p.Rows {
		if i > 0 && r.Low > p.Rows[i-1].Low {
			t.Errorf("%s lasts warmer than what stands before it", r.Name)
		}
		if r.Low <= 0 || r.High > 1 || r.Low > r.High {
			t.Errorf("the bar of %s goes from %v to %v", r.Name, r.Low, r.High)
		}
		if r.Of == int(electromagnetism.Unknown) {
			unknown++
			same(t, r.Name, r.Aside, "kind not known")
		}
	}
	same(t, "of no known kind", unknown > 0, true)
	same(t, "the credit", d.Head().Credit, "Figures: Wikipedia, CC BY-SA 4.0.")
	same(t, "the article", d.Article(), "Curie temperature")
	d.Keep()
	d.ShowMagnetism(false)
	same(t, "the other list", d.TheScale().Rows[0].Name, "Silver")
	d.Keep()
	rows, _ := d.Bookmarks()
	same(t, "their names", labels(rows, func(l atlas.Listed) string { return l.Name }), "How much materials resist; How warm magnetic order lasts")
	d.Return(1)
	d.First()
	same(t, "the first list", d.Page().Electromagnetism.View, Conducting)
}

// FR-172: the ranking by band gap is the one of the materials.
func TestTheBandGaps(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Materials)
	d.Rank(true)
	d.RankBy(int(facts.Gap))
	want := d.Page()
	d = opened()
	d.Show(Electromagnetism)
	d.BandGaps()
	same(t, "the page", d.Page().Subject, want.Subject)
	same(t, "where in it", d.Page().Materials, want.Materials)
	same(t, "its title", d.TheRanking().Title, "All materials by band gap")
}

// A row opens the page of the material or the element it is of; each says the same
// figure there. One held nowhere else is found as a row of its list (FR-014).
func TestTheRowsLeadOn(t *testing.T) {
	t.Parallel()
	d := opened()
	from := testkit.Sources().Electromagnetism
	for _, magnets := range []bool{false, true} {
		d.Show(Electromagnetism)
		d.ShowMagnetism(magnets)
		for i, r := range d.TheScale().Rows {
			of := from.Conductors[min(i, len(from.Conductors)-1)].Named
			if magnets {
				of = from.Magnets[i].Named
			}
			same(t, r.Name+" is held", r.At == i, of.Material != "" || of.Element != "")
			d.Show(Electromagnetism)
			d.ShowMagnetism(magnets)
			d.OpenRow(i)
			switch {
			case of.Material != "":
				same(t, r.Name+" opens", d.Page().Subject, Materials)
				same(t, "its key", d.Sources.Materials[d.Page().Materials.Of].Key, of.Material)
			case of.Element != "":
				same(t, r.Name+" opens", d.TheElement().Symbol, of.Element)
			default:
				same(t, r.Name+" opens nothing", d.Page().Subject, Electromagnetism)
			}
		}
	}
	for typed, view := range map[string]ElectromagnetismView{"hard rubber": Conducting, "strontium ferrite": Magnetism} {
		rows := d.Find(typed).Rows
		same(t, typed+" is found", len(rows), 1)
		d.Look(rows[0].At)
		same(t, "in the list", d.Page().Electromagnetism.View, view)
		p := d.TheScale()
		same(t, "at its row", p.Rows[p.Last].Name, rows[0].Name)
		d.Keep()
		kept, _ := d.Bookmarks()
		has(t, kept[0].Name, ": "+typed)
		d.Unmark()
		same(t, "let go", d.TheScale().Last, NoRow)
	}
	for _, at := range []ElectromagnetismAt{{View: 5}, {View: -1}, {Found: -1}, {Found: 999}, {View: Magnetism, Found: 999}} {
		bad := opened(Page{Subject: Electromagnetism, Electromagnetism: at})
		bad.Return(0)
		same(t, "a row there is none of", bad.Page().Electromagnetism, ElectromagnetismAt{})
	}
}

// What a list says of a material held is what its own page says.
func TestTheListsAgreeWithTheMaterials(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Electromagnetism)
	from := testkit.Sources()
	agreed := 0
	for i, r := range d.TheScale().Rows {
		for _, m := range from.Materials {
			f, ok := facts.Find(m.Figures, facts.Resistivity)
			if m.Key != from.Electromagnetism.Conductors[i].Material || !ok || f.Unit != "Ω·m" {
				continue
			}
			agreed++
			same(t, m.Name, r.Value, f.Value+" "+f.Unit)
		}
	}
	if agreed == 0 {
		t.Error("none is compared")
	}
}
