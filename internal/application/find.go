package application

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"remarkablepro-common/domain/letters"

	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/figures"
)

// also are other spellings of an element's name that find it.
var also = map[string]string{"Al": "Aluminum", "Cs": "Cesium", "S": "Sulphur"}

// namesOf are the names a search reads, folded, with the row each leads to; the
// neutron, which is no element, counts as having no proton. A substance or a
// material is found by its formula too.
func namesOf(from Sources, things []Findable) (names []string, of []int) {
	for _, e := range from.Table.All {
		for _, name := range []string{e.Name, also[e.Symbol]} {
			if name != "" {
				names, of = append(names, letters.Fold(name)), append(of, e.Z)
			}
		}
	}
	add := func(row int, words ...string) {
		for _, name := range words {
			names, of = append(names, letters.Fold(figures.OnLine(name))), append(of, row)
		}
	}
	add(0, neutronName)
	for i, s := range from.Fluids {
		add(firstSubstance+i, s.Name, s.Formula)
	}
	for i, m := range from.Materials {
		add(firstMaterial+i, m.Name, m.Formula)
	}
	for i, e := range things {
		add(firstEntry+i, append([]string{e.Name}, e.Also...)...)
	}
	return names, of
}

// Search is what a search shows: a row for each thing found; None is said in
// their place when there are none (FR-015).
type Search struct {
	Typed string
	Rows  []Listed
	None  string
}

// firstNuclide is what a nuclide's place in the chart is counted from in a row,
// so that it is no atomic number; those of the substances and the materials are
// under nothing.
const (
	firstNuclide   = elements.Count + 1
	firstSubstance = -1000
	firstMaterial  = -500
)

// Find lists the elements and nuclides that match what was typed (FR-014): a
// name's word starting with it, a symbol, an atomic number, a nuclide as
// carbon-14, C-14 or 14C; substances and materials by name or formula.
func (d *Desk) Find(typed string) Search {
	s := Search{Typed: typed}
	word, number := parted(typed)
	named := d.called(word)
	switch {
	case word == "" && number == "":
		return s
	case number == "":
		for _, z := range named {
			if z < 0 || z >= firstEntry {
				s.Rows = append(s.Rows, d.solidOrFluid(z))
			} else if d.Table.Has(z) {
				s.Rows = append(s.Rows, d.elementRow(z))
			} else {
				i, _ := d.Chart.At(0, 1)
				s.Rows = append(s.Rows, d.nuclideRow(i))
			}
		}
	default:
		if z, _ := strconv.Atoi(number); word == "" && d.Table.Has(z) {
			s.Rows = append(s.Rows, d.elementRow(z))
		}
		for _, i := range letters.Find(d.names, letters.Fold(typed)) {
			if at := d.named[i]; (at < 0 || at >= firstEntry) && !slices.ContainsFunc(s.Rows, func(l Listed) bool { return l.At == at }) {
				s.Rows = append(s.Rows, d.solidOrFluid(at)) // a formula with figures in it
			}
		}
		s.Rows = append(s.Rows, d.nuclideRows(word, named, number)...)
	}
	if len(s.Rows) == 0 {
		s.None = "Nothing here is called " + strings.TrimSpace(typed) + "."
	}
	return s
}

// parted is the letters and the figures of what was typed.
func parted(typed string) (word, number string) {
	folded := letters.Fold(typed)
	keep := func(want func(rune) bool) string {
		return strings.Map(func(r rune) rune {
			if want(r) {
				return r
			}
			return -1
		}, folded)
	}
	return strings.TrimSpace(keep(func(r rune) bool { return !unicode.IsDigit(r) })), keep(unicode.IsDigit)
}

// called are the elements a word finds: the one whose symbol it is, then those
// whose name starts with it.
func (d *Desk) called(word string) (out []int) {
	for _, e := range d.Table.All {
		if strings.EqualFold(e.Symbol, word) {
			out = append(out, e.Z)
		}
	}
	for _, i := range letters.Find(d.names, word) {
		if z := d.named[i]; !slices.Contains(out, z) {
			out = append(out, z)
		}
	}
	return out
}

// nuclideRows are the nuclides of the elements named, else of any, whose mass
// number starts with number: those that have just it first.
func (d *Desk) nuclideRows(word string, named []int, number string) (rows []Listed) {
	type hit struct{ i, rank int }
	var hits []hit
	for i, n := range d.Chart.All {
		a := strconv.Itoa(n.A())
		rank := slices.Index(named, n.Z)
		if word != "" && rank < 0 || !strings.HasPrefix(a, number) {
			continue
		}
		if a != number {
			rank += firstNuclide
		}
		hits = append(hits, hit{i, rank})
	}
	slices.SortStableFunc(hits, func(a, b hit) int { return cmp.Compare(a.rank, b.rank) })
	for _, h := range hits {
		rows = append(rows, d.nuclideRow(h.i))
	}
	return rows
}

func (d *Desk) nuclideRow(i int) Listed {
	n := d.Chart.All[i]
	_, short, _ := halfLife(n.Life)
	return Listed{At: firstNuclide + i, Name: d.name(n.Z, n.N), Under: "Half-life: " + short}
}

func (d *Desk) elementRow(z int) Listed {
	e := d.Table.Of(z)
	return Listed{At: z, Name: e.Name, Under: e.Symbol + ", element " + strconv.Itoa(z)}
}

func (d *Desk) solidOrFluid(at int) Listed {
	if at >= firstEntry {
		e := d.things[at-firstEntry]
		return Listed{At: at, Name: e.Name, Under: e.Under}
	}
	if at >= firstMaterial {
		m := &d.Materials[at-firstMaterial]
		return Listed{At: at, Name: m.Name, Under: "Material, " + m.Formula}
	}
	s := &d.Fluids[at-firstSubstance]
	return Listed{At: at, Name: s.Name, Under: "Phases of " + s.Formula}
}

// Look opens what a row of a search stands for.
func (d *Desk) Look(at int) {
	switch {
	case at >= firstEntry:
		d.page = d.page.with(d.things[at-firstEntry].Page)
		return
	case at >= firstMaterial && at < 0:
		d.OpenMaterial(at - firstMaterial)
		return
	case at < 0:
		d.OpenSubstance(at - firstSubstance)
		return
	case at < firstNuclide:
		d.OpenElement(at)
		return
	}
	d.page.Subject = Nuclides
	d.choose(d.Chart.All[at-firstNuclide])
	d.OpenNuclide()
}
