package application_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"

	. "inkmatter/internal/application"
)

// extremeRows are the groups of the page showing, each row in a line.
func extremeRows(groups []atlas.Group) string {
	var out []string
	for _, g := range groups {
		out = append(out, "["+g.Title+"]")
		for _, r := range g.Rows {
			out = append(out, strings.Join(slices.DeleteFunc([]string{r.Label, r.Note, r.Value}, func(s string) bool { return s == "" }), " | "))
		}
	}
	return strings.Join(out, "\n")
}

func extremeNames(d ExtremeDrawing) string {
	var out []string
	for _, f := range d.Fields {
		out = append(out, f.Name)
	}
	return strings.Join(out, ", ")
}

// FR-180: it opens on ice, whose drawing has seven ices; the arrows go through the four substances.
func TestExtremesOpenOnIce(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenExtreme("silica")
	d.ExtremeShown(true)
	d.Show(Extremes)
	ice := d.TheExtreme()
	same(t, "the first", ice.Name, "Ice")
	same(t, "its place", ice.Place, "1 of 4")
	same(t, "its phases", extremeNames(ice.Drawing), "Liquid, Ice I, II, III, V, Ice VI, Ice VII, Ice VIII")
	same(t, "nothing before it", ice.Earlier, false)
	d.Move(-1)
	same(t, "still ice", d.TheExtreme().Name, "Ice")
	names := ""
	for range 5 {
		names += d.TheExtreme().Name + " "
		d.Move(1)
	}
	same(t, "the four of them", names, "Ice Helium-4 Carbon Silica Silica ")
	same(t, "nothing after the last", d.TheExtreme().Later, false)
}

// FR-180 to FR-182: the figures of each page.
func TestTheExtremeFigures(t *testing.T) {
	t.Parallel()
	d := opened()
	for key, want := range map[string]string{
		"ice": `[Where three meet]
Liquid, I, III | 251.2 K, 0.21 GPa
Liquid, III, V | 256.2 K, 0.35 GPa
Liquid, V, VI | 273.3 K, 0.63 GPa
Liquid, VI, VII | 355 K, 2.22 GPa
[Between the solids]
I, II, III | 238 K, 0.21 GPa
II, III, V | 249 K, 0.34 GPa
II, V, VI | sources differ | 203 to 218 K, 0.62 to 0.63 GPa`,
		"helium": `[Superfluid below]
Under its own vapour | 2.172 K
At 0.69 MPa | 2.10 K
At 2.18 MPa | 1.90 K
Where it freezes | 1.763 K
[Freezing]
Needs at least | about 2.5 MPa
At 2 K | 3.77 MPa
At 3 K | 8.00 MPa`,
		"carbon": `[Graphite to diamond]
At 1,200 K | 3.99 GPa
At 2,000 K | 6.18 GPa
At 3,000 K | 8.92 GPa
[All three meet: sources differ]
Pressure | 10.5 to 16.4 GPa
Temperature | 4,100 to 5,000 K`,
		"silica": `[At ordinary pressure]
Alpha to beta quartz | 846 K
Quartz to tridymite | 1,143 K
Tridymite to cristobalite | 1,743 K
Cristobalite melts | 1,986 K
[Under pressure]
To coesite, 1,000 K | sources differ | 2.76 to 2.88 GPa
To stishovite, 1,500 K | 9.35 GPa
Where both melt | sources differ | 3,073 K, 13.4 to 13.7 GPa`,
	} {
		d.OpenExtreme(key)
		if got := extremeRows(d.TheExtreme().Groups); got != want {
			t.Errorf("%s:\n%s\nnot\n%s", key, got, want)
		}
	}
}

// Ice, helium and silica are measured while carbon's edges are worked out.
func TestTheKindOfAnExtreme(t *testing.T) {
	t.Parallel()
	d := opened()
	for key, want := range map[string]string{"ice": "Measured", "helium": "Measured", "carbon": "Worked out", "silica": "Measured"} {
		d.OpenExtreme(key)
		same(t, key, d.Head().Kind, want)
		same(t, "the subject over it", d.Head().Title, "Extreme phases")
		if !strings.Contains(d.Head().Credit, "Wikipedia") {
			t.Errorf("%s: %s", key, d.Head().Credit)
		}
	}
	d.OpenExtreme("helium")
	d.OpenExtreme("treacle")
	same(t, "no such substance", d.TheExtreme().Name, "Helium-4")
}

// FR-181: the drawing has a solid line for each edge with a source, a sketch for each other; an edge that
// only its figures use is not drawn.
func TestTheLinesOfAnExtreme(t *testing.T) {
	t.Parallel()
	d := opened()
	for key, want := range map[string]string{"ice": "5 solid, 10 sketched", "helium": "3 solid, 2 sketched", "carbon": "1 solid, 3 sketched", "silica": "3 solid, 7 sketched"} {
		d.OpenExtreme(key)
		solid, sketched := 0, 0
		for _, l := range d.TheExtreme().Drawing.Lines {
			if l.Sketch {
				sketched++
			} else {
				solid++
			}
		}
		same(t, key, fmt.Sprintf("%d solid, %d sketched", solid, sketched), want)
	}
}

// The dots: open ones where sources differ, one with a name for where the reader is.
func TestTheDotsOfAnExtreme(t *testing.T) {
	t.Parallel()
	d := opened()
	for key, want := range map[string]string{"ice": "6 dots, 2 open", "helium": "3 dots, 0 open", "carbon": "1 dots, 4 open here, now", "silica": "4 dots, 1 open"} {
		d.OpenExtreme(key)
		full, open, name := 0, 0, ""
		for _, dot := range d.TheExtreme().Drawing.Dots {
			if dot.Open {
				open++
			} else {
				full++
			}
			if dot.Name != "" {
				name = " " + dot.Name
			}
		}
		same(t, key, fmt.Sprintf("%d dots, %d open%s", full, open, name), want)
	}
	d.OpenExtreme("ice")
	for _, f := range d.TheExtreme().Drawing.Fields {
		want := f.Key
		if f.Key == "iii" {
			want = "liquid" // its name stands beside it
		}
		same(t, f.Name+" stands on", f.On, want)
	}
	across, up := d.TheExtreme().Drawing.Across, d.TheExtreme().Drawing.Up
	same(t, "the first temperature marked", across[0].Words, "200 K")
	same(t, "the second pressure marked", up[1].Words, "0.5 GPa")
}

// FR-180: every phase with its figures as their sources give them.
func TestAllThePhasesOfAnExtreme(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenExtreme("helium")
	same(t, "the drawing leads to the list", d.Inner(), true)
	d.First()
	same(t, "the list", d.Page().Extremes.View, ExtremePhases)
	same(t, "nothing leads further", d.Inner(), false)
	of := d.TheExtremePhases()
	same(t, "whose", of.Name, "Helium-4")
	rows := extremeRows(of.Groups)
	for _, want := range []string{
		"[Gas]", "Starts under its own vapour | 2.172 K, 0.0497 atm", "Meets the liquid and the gas | 2.172 K, 0.0497 atm",
		"Density | at 1.15 K, 66 atm | 0.214 ± 0.006 g/cm³",
	} {
		if !strings.Contains(rows, want) {
			t.Errorf("%q is not in\n%s", want, rows)
		}
	}
	d.Move(1)
	same(t, "the arrows keep the list", d.Page().Extremes.View, ExtremePhases)
	rows = extremeRows(d.TheExtremePhases().Groups)
	for _, want := range []string{"4,250 ± 10 K, 16.4 ± 0.7 GPa", "4,650 ± 50 K, 10.5 ± 0.5 GPa", "5,000 K, 12 GPa"} {
		if !strings.Contains(rows, "Meets graphite and the liquid | sources differ | "+want) {
			t.Errorf("%q is not in\n%s", want, rows)
		}
	}
	d.OpenExtreme("silica")
	if rows := extremeRows(d.TheExtremePhases().Groups); !strings.Contains(rows, "[Tridymite]") || !strings.Contains(rows, "| 13.4 GPa") {
		t.Errorf("silica has\n%s", rows)
	}
	d.ExtremeShown(true)
	same(t, "the list's credit", strings.Contains(d.Head().Credit, atlas.FiguresName), true)
	d.ExtremeShown(false)
	same(t, "the drawing again", d.Page().Extremes.View, ExtremeDiagram)
}

// FR-002, FR-006, FR-015 and FR-100: an extreme can be kept, found and written about.
func TestAnExtremeIsKeptAndFound(t *testing.T) {
	t.Parallel()
	d := opened(Page{Subject: Extremes, Extremes: ExtremesAt{Of: 2}}, Page{Subject: Extremes, Extremes: ExtremesAt{View: ExtremePhases, Of: 99}})
	rows, _ := d.Bookmarks()
	same(t, "the one kept", rows[0].Name, "Carbon under pressure")
	same(t, "one of a version with more", rows[1].Name, "Ice under pressure")
	for _, row := range d.Find("stishovite").Rows { // beside the material
		if row.Name == "Silica under pressure" {
			d.Look(row.At)
		}
	}
	same(t, "its page", d.TheExtreme().Name, "Silica")
	same(t, "its article", d.Article(), "Silicon dioxide")
	same(t, "its notebook", d.NotesLabel(), atlas.NotesTitle)
	d.ExtremeShown(true)
	d.Keep()
	rows, _ = d.Bookmarks()
	same(t, "the list kept", rows[0].Name, "Silica, all its phases")
}

// FR-004: what the page About these figures says of them.
func TestTheExtremeSources(t *testing.T) {
	t.Parallel()
	d := opened()
	d.Show(Extremes)
	words := fmt.Sprint(d.Figures())
	for _, want := range []string{"sketch", "sources differ", "IAPWS R14-08(2011)", "Technical Note 631", "Berman", "0804.1671", "2503.02069", "Hemingway", "Bose", "scale of temperature of 1958"} {
		if !strings.Contains(words, want) {
			t.Errorf("%q is not in %s", want, words)
		}
	}
}

// The tile has the phases of ice.
func TestTheExtremesTile(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenExtreme("carbon")
	same(t, "the phases on it", len(d.TheFront().Extremes.Drawing.Fields), 8)
}
