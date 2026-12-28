package application

import (
	"fmt"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/text"

	"inkmatter/internal/domain/elements"
)

// Family is a family's letter in a cell and its name.
type Family struct{ Letter, Name string }

// Families are the families in the domain's order (FR-021).
var Families = [elements.FamilyCount]Family{
	elements.Alkali: {"A", "Alkali metal"}, elements.AlkalineEarth: {"E", "Alkaline earth metal"}, elements.Transition: {"T", "Transition metal"},
	elements.PostTransition: {"P", "Post-transition metal"}, elements.Metalloid: {"M", "Metalloid"}, elements.Nonmetal: {"N", "Reactive nonmetal"},
	elements.NobleGas: {"G", "Noble gas"}, elements.Lanthanide: {"L", "Lanthanide"}, elements.Actinide: {"C", "Actinide"}, elements.Unsorted: {"?", "Not known"},
}

// None is the set of an element with no value for the property shown.
const None = -1

// Cell is an element in the table. Set is which colour of the property's it has;
// Marked one whose value nobody measured or that is in doubt (FR-031).
type Cell struct {
	Z             int
	Symbol, Value string
	Set           int
	Marked        bool
}

// Key says what a colour of the table means.
type Key struct {
	Set           int
	Letter, Words string
}

// TablePage is the periodic table. Asks is a question in place of the element
// chosen, when a tap answers it.
type TablePage struct {
	Property elements.Property
	Cells    []Cell
	Title    string // over the key; empty for the families, which need none
	Keys     []Key
	Chosen   int
	Name     string
	Symbol   string
	Lower    string
	Rows     []atlas.Row
	Note     string
	Asks     string
}

// TheTable is the periodic table as it is coloured now (FR-020 to FR-025).
func (d *Desk) TheTable() TablePage {
	p := d.page.Elements.Property
	e := d.chosen()
	page := TablePage{Property: p, Chosen: e.Z, Name: e.Name, Symbol: e.Symbol, Lower: e.Lower(), Rows: d.strip(e, p)}
	if p.Sorted() {
		page.sort(d.Table)
	} else {
		page.shade(d.Table)
	}
	return page
}

// Asking is the table with a question the next element tapped answers.
func (d *Desk) Asking(question string) TablePage {
	page := TablePage{Property: elements.Families, Asks: question}
	page.sort(d.Table)
	return page
}

// CompareWith asks which element to put beside the one showing; which says whose
// place it takes: 0 for the first and 1 for the second.
func (d *Desk) CompareWith(which int) string {
	other := d.page.Elements.Element
	if which == 0 {
		other = d.page.Elements.Also
	}
	return "Which element beside " + d.Table.Of(other).Lower() + "?"
}

func marked(v elements.Value) bool { return v.Said != "" }

// sort colours the table by a property that names sets.
func (t *TablePage) sort(of *elements.Table) {
	switch t.Property {
	case elements.Families:
		t.Note = "The letter in each cell names its family."
		for i, f := range Families {
			t.Keys = append(t.Keys, Key{i, f.Letter, f.Name})
		}
	case elements.Blocks:
		t.Title = properties[t.Property].title
		t.Note = "Helium is in the s block although it stands over the p block."
		for i, b := range elements.BlockNames {
			t.Keys = append(t.Keys, Key{i, b, b + " block"})
		}
	default:
		t.Title, t.Note = properties[t.Property].title, markedNote
		for i, s := range elements.Phases {
			t.Keys = append(t.Keys, Key{i, strings.ToUpper(s[:1]), text.Capital(s)})
		}
	}
	for _, e := range of.All {
		set := e.Set(t.Property)
		t.Cells = append(t.Cells, Cell{Z: e.Z, Symbol: e.Symbol, Value: t.Keys[set].Letter, Set: set, Marked: marked(e.Figures[t.Property])})
	}
}

const markedNote = "A marked corner: predicted, estimated or in doubt."

// shade colours the table by a property's figures (FR-022, FR-024).
func (t *TablePage) shade(of *elements.Table) {
	p := t.Property
	s := of.Shade(p)
	t.Title = properties[p].title
	t.Note = fmt.Sprintf("Each colour holds %d or %d elements.", s.Fewest, s.Most)
	if s.Fewest == s.Most {
		t.Note = fmt.Sprintf("Each colour holds %d elements.", s.Most)
	}
	if s.Most-s.Fewest > 1 {
		t.Note = fmt.Sprintf("Each colour holds %d to %d elements, equal figures sharing one.", s.Fewest, s.Most)
	}
	for i, b := range s.Bands {
		t.Keys = append(t.Keys, Key{Set: i, Words: b.Low.Brief(p) + " to " + b.High.Brief(p)})
	}
	t.Keys = append(t.Keys, Key{None, "?", fmt.Sprintf("None given: %d", s.None)})
	any := false
	for i, e := range of.All {
		v := e.Figures[p]
		any = any || marked(v)
		t.Cells = append(t.Cells, Cell{Z: e.Z, Symbol: e.Symbol, Value: v.Brief(p), Set: s.Of[i], Marked: marked(v)})
	}
	if any {
		t.Note = markedNote + " " + t.Note
	}
}

// strip is what is said of the element chosen under the table: the property
// shown and what tells it apart (FR-025).
func (d *Desk) strip(e elements.Element, p elements.Property) []atlas.Row {
	rows := []atlas.Row{d.weight(e), electrons(e), atlas.Plain(properties[elements.Families].label, Families[elements.FamilyOf(e.Z)].Name)}
	switch p {
	case elements.Families, elements.Weight:
		return rows
	case elements.Blocks:
		return []atlas.Row{atlas.Plain(properties[p].label, elements.Block(e.Z)), rows[0], rows[1]}
	}
	return []atlas.Row{figure(e, p), rows[0], rows[1]}
}

// chosen is the element ringed on the table or shown on a page of its own.
func (d *Desk) chosen() elements.Element { return d.Table.Of(d.page.Elements.Element) }

// Choose rings an element (FR-025), Colour picks what the table shows (FR-022).
func (d *Desk) Choose(z int)               { d.page.Elements.Element = z }
func (d *Desk) Colour(p elements.Property) { d.page.Elements.Property = p }

// OpenElement shows an element's own page (FR-026).
func (d *Desk) OpenElement(z int) {
	d.page.Subject = Elements
	d.page.Elements.Element, d.page.Elements.View = z, OneElement
}

// Beside puts z in one of the two places of a comparison (FR-030).
func (d *Desk) Beside(which, z int) {
	at := &d.page.Elements
	if which == 0 {
		at.Element = z
	} else {
		at.Also = z
	}
	at.View = TwoElements
}

// Choices are the properties the table can be coloured by, in their order, with
// the one showing.
func (d *Desk) Choices() (labels []string, on int) {
	for _, w := range properties {
		first, rest := w.inside[:1], w.inside[1:]
		labels = append(labels, strings.ToUpper(first)+rest)
	}
	return labels, int(d.page.Elements.Property)
}

// Part is a nuclide found in nature: its share in words and as a part of 1.
type Part struct {
	Name, Share string
	Of          float64
}

// ElementPage is one element.
type ElementPage struct {
	Z                   int
	Name, Symbol, Words string
	Shells              []int
	Natural             []Part
	Rows                []atlas.Row
	Place               string
	Earlier, Later      bool
}

// TheElement is the element's own page (FR-026 to FR-031).
func (d *Desk) TheElement() ElementPage {
	e := d.chosen()
	page := ElementPage{
		Z: e.Z, Name: e.Name, Symbol: e.Symbol, Words: d.Book.Elements[e.Symbol].Text(), Shells: d.Table.Shells(e.Z),
		Place: fmt.Sprintf("%d of %d", e.Z, len(d.Table.All)), Earlier: d.Table.Has(e.Z - 1), Later: d.Table.Has(e.Z + 1),
	}
	for _, n := range d.Chart.Of(e.Z) {
		if share := n.Share.Of; n.Share.Known && share.Digits > 0 {
			page.Natural = append(page.Natural, Part{d.symbol(n.Z, n.N), share.String() + "%", share.Float() / 100})
		}
	}
	page.Rows = append(page.Rows, d.weight(e), electrons(e), atlas.Plain("Group, period, block", place(e.Z)))
	page.Rows = append(page.Rows, turns(e)...)
	page.Rows = append(page.Rows, figure(e, elements.Density), figure(e, elements.Negativity), figure(e, elements.Ionisation))
	page.Rows = append(page.Rows, d.oxidation(e), figure(e, elements.Year))
	return page
}

func place(z int) string {
	group := "none"
	if g := elements.Group(z); g > 0 {
		group = fmt.Sprint(g)
	}
	return fmt.Sprintf("%s, %d, %s", group, elements.Period(z), elements.Block(z))
}

// turns are where an element melts and boils; one whose solid turns to gas with
// no liquid between says that in place of what it lacks (FR-028).
func turns(e elements.Element) []atlas.Row {
	melts, boils := figure(e, elements.Melting), figure(e, elements.Boiling)
	melts.Label, boils.Label = "Melts at", "Boils at"
	if !e.Sublimes.Known() {
		return []atlas.Row{melts, boils}
	}
	out := []atlas.Row{written("Sublimes at", e.Sublimes, kelvin)}
	for i, r := range []atlas.Row{melts, boils} {
		if e.Figures[elements.Melting+elements.Property(i)].Known() {
			out = append(out, r)
		}
	}
	return out
}

// figure is an element's value for a property with its unit, form and
// conditions; not known where the source has none (FR-005).
func figure(e elements.Element, p elements.Property) atlas.Row {
	r := written(properties[p].label, e.Figures[p], properties[p].unit)
	if p == elements.Negativity && r.Note == "" && e.Figures[p].Known() {
		r.Note = scale
	}
	return r
}

// scale is the one electronegativity is given on.
const scale = "Pauling's scale"

func written(label string, v elements.Value, unit string) atlas.Row {
	if !v.Known() {
		return atlas.Plain(label, atlas.NotKnown)
	}
	r := atlas.Row{Label: label, Note: about(v), Value: v.String() + unit, Short: v.String() + unit}
	if n, off, ok := strings.Cut(v.Text, " ± "); ok && off != "" {
		r.Short = n + unit
	}
	if v.Said != "" {
		r.Value, r.Short = r.Value+", "+v.Said, r.Short+", "+v.Said
	}
	return r
}

// about is what a value holds for: its form and its conditions.
func about(v elements.Value) string {
	if v.Form != "" && v.When != "" {
		return v.Form + ", " + v.When
	}
	return v.Form + v.When
}

// weight is the standard atomic weight, else the mass number of the nuclide that
// lasts longest in brackets, said to be one (FR-027).
func (d *Desk) weight(e elements.Element) atlas.Row {
	if e.Figures[elements.Weight].Known() {
		return figure(e, elements.Weight)
	}
	r := atlas.Plain("Mass number", fmt.Sprintf("(%d)", d.Chart.All[d.Chart.Longest(e.Z)].A()))
	r.Note = "of its longest-lived nuclide"
	return r
}

func electrons(e elements.Element) atlas.Row {
	r := atlas.Plain("Electrons", e.Config)
	if e.Guessed {
		r.Value += ", predicted"
	}
	return r
}

// Two is a figure of two elements side by side. Bars are how long each one's bar
// is beside the longer.
type Two struct {
	Label, Unit string
	Values      [2]atlas.Row
	Bars        [2]float64
}

// ComparePage is two elements side by side (FR-030).
type ComparePage struct {
	Z       [2]int
	Names   [2]string
	Lower   [2]string
	Symbols [2]string
	Rows    []Two
	Note    string
}

// compared are the properties two elements are compared by.
var compared = []elements.Property{
	elements.Weight, elements.Density, elements.Melting, elements.Boiling,
	elements.Conductivity, elements.Ionisation, elements.Negativity, elements.Radius,
}

// Compared is the page of two elements.
func (d *Desk) Compared() ComparePage {
	pair := [2]elements.Element{d.chosen(), d.Table.Of(d.page.Elements.Also)}
	page := ComparePage{Note: "Each bar is drawn beside the larger of its two."}
	for i, e := range pair {
		page.Z[i], page.Names[i], page.Lower[i], page.Symbols[i] = e.Z, e.Name, e.Lower(), e.Symbol
	}
	unlike := false
	for _, p := range compared {
		a, b := pair[0].Figures[p], pair[1].Figures[p]
		r := Two{Label: properties[p].label, Unit: strings.TrimSpace(properties[p].unit)}
		if p == elements.Negativity {
			r.Unit = scale
		}
		r.Bars[0], r.Bars[1] = elements.Beside(a, b)
		for i, e := range pair {
			r.Values[i] = d.beside(e, p)
		}
		unlike = unlike || a.Known() && b.Known() && about(a) != about(b)
		page.Rows = append(page.Rows, r)
	}
	if unlike {
		page.Note += " Where a form or a temperature is not the same for both, the figures are not strictly alike."
	}
	return page
}

// beside is a value on the page of two: its unit is said once for the row.
func (d *Desk) beside(e elements.Element, p elements.Property) atlas.Row {
	v := e.Figures[p]
	switch {
	case v.Known():
		said := v.Said
		v.Said = ""
		r := written("", v, "")
		r.Note = strings.Join(strings.Fields(r.Note+" "+said), " ")
		return r
	case p == elements.Weight:
		return d.weight(e)
	case p == elements.Melting && e.Sublimes.Known():
		r := atlas.Plain("", "sublimes")
		r.Note = "at " + e.Sublimes.String() + kelvin
		return r
	}
	return atlas.Plain("", atlas.NotKnown)
}
