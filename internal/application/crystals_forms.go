package application

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"

	"inkmatter/internal/domain/crystals"
	"inkmatter/internal/domain/facts"
)

// FormsRow is one figure of each form side by side.
type FormsRow struct {
	Label  string
	Values []string
}

// FormsPage is one composition's forms side by side (FR-160).
type FormsPage struct {
	Title, Formula, Words string
	Forms                 []Solid
	Rows                  []FormsRow
	Place                 string
	Earlier, Later        bool
	// More says that some do not show; Stable that a page tells where each is.
	More, Stable bool
}

// standing are the figures that stand side by side with what they are called.
var standing = []struct {
	of    facts.Kind
	label string
}{
	{facts.Density, "Density"}, {facts.Hardness, "Hardness, Mohs"}, {facts.Conductivity, "Conducts heat"}, {facts.Gap, "Band gap"}, {facts.Refraction, "Bends light"}, {facts.Resistivity, "Resistivity"},
}

// TheForms is the page of the composition chosen.
func (d *Desk) TheForms() FormsPage {
	c, _, own := d.form(d.page.Crystals.Form)
	all := len(d.Crystals.Compositions)
	from := window(c, own.form)
	page := FormsPage{
		Title: ways(c), Formula: c.Formula, Words: c.Words.Text(), More: len(c.Forms) > beside,
		Place: fmt.Sprintf("%d of %d", own.composition+1, all), Earlier: own.composition > 0, Later: own.composition < all-1,
	}
	_, page.Stable = d.Extremes.Find(c.Key)
	shown := c.Forms[from:min(from+beside, len(c.Forms))]
	for i := range shown {
		page.Forms = append(page.Forms, d.formSolid(d.firstForm(own.composition)+from+i))
	}
	row := func(label string, value func(*crystals.Form) string) FormsRow {
		r := FormsRow{Label: label}
		for i := range shown {
			r.Values = append(r.Values, cmp.Or(value(&shown[i]), atlas.NotKnown))
		}
		return r
	}
	for _, k := range standing {
		r := row(k.label, func(f *crystals.Form) string { return ofForm(f.Figures, k.of) })
		if k.of == facts.Density || slices.ContainsFunc(r.Values, func(v string) bool { return v != atlas.NotKnown }) {
			page.Rows = append(page.Rows, r)
		}
	}
	page.Rows = append(page.Rows,
		row("Neighbours of "+c.Of, func(f *crystals.Form) string { many, _ := around(f, c.Of); return many }),
		row("How far, worked out", func(f *crystals.Form) string { _, far := around(f, c.Of); return far }))
	return page
}

// ofForm is a form's figure of one kind: from the least to the greatest where its
// source gives one for each ray or each side, else the first.
func ofForm(all []facts.Fact, of facts.Kind) string {
	first, ok := facts.Find(all, of)
	if !ok {
		return ""
	}
	if of != facts.Refraction && of != facts.Hardness {
		return first.String()
	}
	const to = " to "
	var least, most string
	size := func(s string) float64 { v, _ := facts.Fact{Value: s}.Size(); return v }
	for _, f := range all {
		if f.Of != of {
			continue
		}
		for _, v := range strings.Split(f.Value, to) {
			if least == "" || size(v) < size(least) {
				least = v
			}
			if most == "" || size(v) > size(most) {
				most = v
			}
		}
	}
	if least == most {
		return least
	}
	return least + to + most
}

// around is how many neighbours an atom of an element has and how far off they
// are; empty where its atoms are not drawn.
func around(f *crystals.Form, of string) (many, far string) {
	a, ok := f.Around(of)
	if !ok {
		return "", ""
	}
	return inWhole(float64(a.Fewest), float64(a.Most)), inWhole(a.Nearest, a.Farthest) + picometres
}

// inWhole is a range in whole numbers; one alone where its ends are the same.
func inWhole(least, most float64) string {
	from, to := fmt.Sprintf("%.0f", least), fmt.Sprintf("%.0f", most)
	if from == to {
		return from
	}
	return from + " to " + to
}

// EveryStructure is every form drawn, in the order of the list.
func (d *Desk) EveryStructure() (title string, all []Solid) {
	for i := range d.forms() {
		all = append(all, d.formSolid(i))
	}
	return allStructures, all
}

// TheForm is the page of the form chosen (FR-161, FR-162).
func (d *Desk) TheForm() MaterialPage {
	i := d.page.Crystals.Form
	c, f, _ := d.form(i)
	page := MaterialPage{
		Solid: d.formSolid(i), Words: c.Words.Text(), Built: d.formBuilt(f), Note: ballsNote, Drawn: f.Drawn(),
		Place: fmt.Sprintf("%d of %d", i+1, d.forms()), Earlier: i > 0, Later: i < d.forms()-1,
	}
	if !page.Drawn {
		page.Note = notDrawn + f.Note
	}
	for _, g := range foremost(f.Figures) {
		page.Rows = append(page.Rows, stated(g))
		if g.Note == "" {
			page.Lacks = lacksNote
		}
	}
	if len(page.Rows) == 0 {
		page.Rows = []atlas.Row{atlas.Plain("Density", atlas.NotKnown)}
	}
	for _, b := range page.Model.Balls {
		if kind := (AtomKind{b.Element, d.elementCalled(b.Element).Name}); !slices.Contains(page.Atoms, kind) {
			page.Atoms = append(page.Atoms, kind)
		}
	}
	return page
}

// notDrawn goes ahead of why (FR-162).
const notDrawn = "Its atoms are not drawn. "

// formBuilt says how a form is built and who found it.
func (d *Desk) formBuilt(f *crystals.Form) []atlas.Row {
	system := atlas.Plain("Built as", f.System)
	if !f.Drawn() {
		return []atlas.Row{system}
	}
	system.Note = f.Note
	if f.Cell != nil {
		system.Value += fmt.Sprintf(", %d atoms to a cell", len(f.Cell.Atoms))
		system.Short = system.Value
	}
	by := atlas.Plain("Edges from", f.By)
	if f.Entry != "" {
		by.Label = "By"
	}
	return []atlas.Row{system, by}
}

// TheFormSheet is every figure of the form chosen.
func (d *Desk) TheFormSheet() atlas.Figures {
	i := d.page.Crystals.Form
	c, f, _ := d.form(i)
	var own [headings][]atlas.Row
	own[ofCrystal] = d.formBuilt(f)
	if many, far := around(f, c.Of); many != "" {
		own[ofCrystal] = append(own[ofCrystal], atlas.Plain("Neighbours of "+c.Of, many), atlas.Row{Label: "How far", Note: "worked out", Value: far, Short: far})
	}
	if _, has := facts.Find(f.Figures, facts.Density); !has {
		own[ofWeight] = []atlas.Row{atlas.Plain("Density", atlas.NotKnown)}
	}
	var others []facts.Fact // Built is said already
	for _, g := range f.Figures {
		if g.Of != facts.Built || g.Value != f.System {
			others = append(others, g)
		}
	}
	return atlas.Figures{Name: f.Name, Symbol: c.Formula, Under: everyFigure, Groups: grouped(own, others), Back: "Its atoms", At: i}
}
