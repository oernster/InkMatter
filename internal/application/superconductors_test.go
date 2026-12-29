package application_test

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/figures"
	commonkit "remarkablepro-common/testkit"

	"inkmatter/internal/domain/superconductors"

	. "inkmatter/internal/application"
	"inkmatter/testkit"
)

// superconductorOf is the place of a superconductor by its formula.
func superconductorOf(t *testing.T, formula string) int {
	t.Helper()
	for i, o := range testkit.Sources().Superconductors.All {
		if o.Formula == formula {
			return i
		}
	}
	t.Fatalf("there is no %s", formula)
	return 0
}

func superconductorRow(t *testing.T, p ScaledPage, formula string) ScaledRow {
	t.Helper()
	for _, r := range p.Rows {
		if r.Formula == formula {
			return r
		}
	}
	t.Fatalf("%s is not in the list", formula)
	return ScaledRow{}
}

// FR-120: at least 60 from the highest temperature to the lowest, each with its
// formula, family, pressure and standing. FR-121: a claim withdrawn is an outline
// with the word.
func TestTheSuperconductorsByTemperature(t *testing.T) {
	t.Parallel()
	const atLeast = 60
	d := opened()
	d.Show(Superconductors)
	same(t, "the first view", d.Page().Superconductors.View, AllSuperconductors)
	p, family := d.TheSuperconductors()
	same(t, "of every family", family, NoRow)
	if len(p.Rows) < atLeast {
		t.Errorf("only %d", len(p.Rows))
	}
	for i, r := range p.Rows {
		if i > 0 && r.High > p.Rows[i-1].High {
			t.Errorf("%s is warmer than what stands before it", r.Name)
		}
		if r.Low <= 0 || r.High > 1 || r.Low > r.High {
			t.Errorf("the bar of %s goes from %v to %v", r.Name, r.Low, r.High)
		}
	}
	says := func(r ScaledRow) string {
		return fmt.Sprint(r.Value, ", ", r.Aside, ", ", p.Keys[r.Of].Name, ", ", r.Standing, ", ", r.Withdrawn)
	}
	for formula, want := range map[string]string{
		"LaH₁₀": "250 K, at 150 GPa, Hydrides, demonstrated, false", "Pb": "7.19 K, , Others, demonstrated, false",
		"Lu-N-H": "294 K, at 1 GPa, Hydrides, retracted, true", "C-S-H": "288 K, at 267 GPa, Hydrides, retracted, true",
		"YBa₂Cu₃O₇": "95 K, , Cuprates, demonstrated, false",
	} {
		same(t, formula, says(superconductorRow(t, p, formula)), want)
	}
	same(t, "the scale", labels(p.Ticks, func(k Tick) string { return k.Label }), "0 K; 100 K; 200 K; 300 K")
	same(t, "the one marked", p.Last, 0)
	same(t, "the credit", d.Head().Credit, "Figures: Wikipedia, CC BY-SA 4.0.")
	same(t, "the article", d.Article(), "Superconductivity")

	all := 0
	for i, k := range SuperconductorKeys() {
		d.ListSuperconductors(i)
		of, family := d.TheSuperconductors()
		same(t, "the family", family, i)
		for _, r := range of.Rows {
			same(t, r.Name+" is of", r.Of, i)
		}
		all += len(of.Rows)
		same(t, "its name", d.Keep(), atlas.NoteKept)
		rows, _ := d.Bookmarks()
		same(t, "the name kept", rows[0].Name, "Superconductors: "+strings.ToLower(k.Name))
	}
	same(t, "in all families", all, len(p.Rows))
	d.ListSuperconductors(NoRow)
	same(t, "all again", d.Page().Superconductors.View, AllSuperconductors)
}

// FR-122: the reports by year. FR-123: those over their family's top are left out;
// the page says how many. FR-121: the claims of 2020 and 2023 are crosses.
func TestTheSuperconductorsByYear(t *testing.T) {
	t.Parallel()
	const to, from, last, nitrogen, highest = 300, 1950, 2026, 77.355, 250
	d := opened()
	d.Show(Superconductors)
	d.SuperconductorsByYear()
	p := d.TheYears()
	year := func(dot YearDot) int { return from + int(math.Round(dot.Across*(last-from))) }
	first := last
	for _, dot := range p.Dots {
		kelvin := dot.Up * to
		if kelvin > highest+1e-9 {
			t.Errorf("a dot stands at %v K", kelvin)
		}
		if kelvin > nitrogen && dot.Of == int(superconductors.Cuprate) {
			first = min(first, year(dot))
		}
	}
	same(t, "the first cuprates above liquid nitrogen", first, 1987)
	left := 0
	atlas := testkit.Sources().Superconductors
	for _, y := range atlas.Years {
		for _, k := range y.Kelvin {
			if k > atlas.Top(y.Family) {
				left++
			}
		}
	}
	has(t, p.Note, fmt.Sprintf("; %d above the highest upheld", left))
	same(t, "the lines", labels(p.Marks, func(k Tick) string { return k.Label }), "liquid nitrogen, 77 K; a warm room, 20 °C")
	same(t, "those named", labels(p.Named, func(m Milestone) string {
		return fmt.Sprintf("%s %d %.0f %v", m.Name, year(m.YearDot), m.Up*to, m.Withdrawn)
	}), "Nb₃Sn 1958 18 false; Nb₃Ge 1974 22 false; YBCO 1987 91 false; HBCCO 1993 132 false; MgB₂ 2001 37 false; H₃S 2015 203 false; LaH₁₀ 2019 250 false; C-S-H, retracted 2020 288 true; Lu-N-H, retracted 2023 294 true")
	has(t, d.Head().Credit, "NIMS SuperCon Datasheet, 2024, CC BY 4.0", "Retractions: Wikipedia, CC BY-SA 4.0")
	d.Keep()
	rows, _ := d.Bookmarks()
	same(t, "its name", rows[0].Name, "Superconductors by year")
}

func superconductorSays(p SuperconductorPage) string {
	return labels(p.Groups, func(g atlas.Group) string {
		return labels(g.Rows, func(r atlas.Row) string { return strings.TrimSpace(r.Label+" "+r.Note) + ": " + r.Value })
	})
}

// FR-124: niobium-tin with the lowest, middle and highest of its 27 reports and the
// field it bears.
func TestNiobiumTin(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenSuperconductor(superconductorOf(t, "Nb₃Sn"))
	p := d.TheSuperconductor()
	same(t, "its figures", superconductorSays(p), "Standing: demonstrated; Listed at: 18.3 K; Pressure: none given; Resistance ends middle report: 17.93 K; Lowest report: 17.2 K; Highest report: 18.3 K; Reports: 27; "+
		"Field at 0 K 6 reports: 20 to 29 T; Field at 4.2 K worked out: 24 T; Kind: like Cr₃Si (A15); Family: other; Year: 1958")
	has(t, p.Field.Note, "worked out: 25 T at 0 K")
	same(t, "the scales", p.Field.Up[len(p.Field.Up)-1].Label+", "+p.Field.Across[len(p.Field.Across)-1].Label, "30 T, 20 K")
	line := p.Field.Line
	if math.Abs(line[0][1]*30-25) > 1e-9 || line[len(line)-1][1] != 0 || math.Abs(line[len(line)-1][0]*20-17.93) > 1e-9 {
		t.Errorf("the curve goes from %v to %v", line[0], line[len(line)-1])
	}
	same(t, "helium", p.Field.Helium.Label, "liquid helium boils, 4.2 K")
	has(t, d.Head().Credit, "NIMS SuperCon Datasheet", "List and words: Wikipedia")
	d.EveryReport()
	all := d.TheReports()
	many := 0
	for _, r := range all.Groups[0].Rows {
		many += len(strings.Split(r.Value, ", "))
	}
	same(t, "every report", many, 27)
	same(t, "its credit", d.Head().Credit, "Figures: NIMS SuperCon Datasheet, 2024, CC BY 4.0.")
	d.Keep()
	rows, _ := d.Bookmarks()
	same(t, "its name", rows[0].Name, "Niobium-tin, every report")
	same(t, "it can be written about", d.NotesLabel() != "", true)
}

// FR-125: no curve where the field has no source. A claim withdrawn says so on its
// own page. The words of an element or a material are its own.
func TestWhatIsNotKnownOfASuperconductor(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenSuperconductor(superconductorOf(t, "LaH₁₀"))
	p := d.TheSuperconductor()
	same(t, "a curve", p.Field == nil, true)
	has(t, NoField, "not known")
	has(t, superconductorSays(p), "Field at 0 K: not known", "Reports: 1;")
	d.OpenSuperconductor(superconductorOf(t, "Lu-N-H"))
	has(t, superconductorSays(d.TheSuperconductor()), "Standing: retracted claim of 2023")
	d.OpenSuperconductor(superconductorOf(t, "Pb"))
	same(t, "the words of lead", d.TheSuperconductor().Words, testkit.Sources().Book.Elements["Pb"].Text())
	same(t, "its article", d.Article(), testkit.Sources().Book.Elements["Pb"].Article)

	bare, material := 0, 0
	for i, o := range d.Superconductors.All {
		d.OpenSuperconductor(i)
		p := d.TheSuperconductor()
		if p.Words == "" || d.Article() == "" {
			t.Errorf("nothing is said of %s", o.Name)
		}
		if p.Field != nil && len(p.Field.Up) < 3 {
			t.Errorf("the scale of %s has %d marks", o.Name, len(p.Field.Up))
		}
		if o.Material != "" {
			material++
		}
		if !p.Reported {
			bare++
			has(t, superconductorSays(p), "Reports: none in the table", "Year: not known")
			same(t, "none of its reports", d.TheReports().Groups[0].Rows[0].Value, "none in the table")
		}
	}
	if bare == 0 || material == 0 {
		t.Errorf("%d without a report, %d a material held", bare, material)
	}
}

// A claim without a report of about its temperature has no place among the years; a
// report without a year says so; the page says where amounts of an element vary.
func TestReportsThatSayLittle(t *testing.T) {
	t.Parallel()
	from := testkit.Sources()
	from.Superconductors = superconductors.Atlas{All: []superconductors.One{{
		Name: "Claim", Retracted: 2020, Low: kelvins(300), High: kelvins(300), Loose: "with any amount of tin", Reports: []superconductors.Report{{Kelvin: kelvins(9)}},
	}}}
	d := Open(from, &commonkit.Kept[atlas.State[Page]]{}, &commonkit.Notebooks[string]{}, nil)
	same(t, "none named", len(d.TheYears().Named), 0)
	d.OpenSuperconductor(0)
	of := d.TheReports()
	has(t, of.Under, ", with any amount of tin")
	same(t, "its report", of.Groups[0].Rows[0].Label+": "+of.Groups[0].Rows[0].Value, "No year: 9")
}

func kelvins(k int64) figures.Decimal { return figures.Decimal{Digits: k} }

// FR-120: the arrows go down the list from the warmest and stop at its ends.
func TestMovingAmongTheSuperconductors(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenSuperconductor(superconductorOf(t, "Lu-N-H"))
	p := d.TheSuperconductor()
	same(t, "the first", fmt.Sprintf("%s %v %v", p.Place, p.Earlier, p.Later), fmt.Sprintf("1 of %d false true", len(d.Superconductors.All)))
	d.Move(-1)
	same(t, "none before it", d.TheSuperconductor().Formula, "Lu-N-H")
	d.Move(1)
	same(t, "the next", d.TheSuperconductor().Formula, "C-S-H")
	d.First()
	of, _ := d.TheSuperconductors()
	same(t, "the one marked", of.Rows[of.Last].Formula, "C-S-H")
}

// FR-006 and FR-014: found by its name and its formula, kept as it is; a page of what
// there is none of opens on the list.
func TestFindingASuperconductor(t *testing.T) {
	t.Parallel()
	d := opened()
	rows := d.Find("nb3sn").Rows
	at := slices.IndexFunc(rows, func(l atlas.Listed) bool { return l.Name == "Niobium-tin" })
	if at < 0 {
		t.Fatalf("nb3sn finds %v", rows)
	}
	d.Look(rows[at].At)
	same(t, "the page found", d.TheSuperconductor().Name, "Niobium-tin")
	d.Keep()
	after := opened(d.kept.State.Bookmarks...)
	after.Return(0)
	same(t, "the page kept", after.TheSuperconductor().Name, "Niobium-tin")
	after.First()
	after.Keep()
	rows, _ = after.Bookmarks()
	same(t, "their names", labels(rows, func(l atlas.Listed) string { return l.Name }), "Superconductors by temperature; Niobium-tin")
	many := len(d.Superconductors.All)
	for _, at := range []SuperconductorsAt{{View: 9}, {View: -1}, {Of: -1}, {View: OneSuperconductor, Of: many}, {Family: 9}, {Family: -1}} {
		bad := opened(Page{Subject: Superconductors, Superconductors: at})
		bad.Return(0)
		same(t, "the page", bad.Page().Superconductors, SuperconductorsAt{})
	}
}
