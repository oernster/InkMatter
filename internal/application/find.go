package application

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/letters"

	"inkmatter/internal/domain/elements"
)

// also are other spellings of an element's name that find it.
var also = map[string]string{"Al": "Aluminum", "Cs": "Cesium", "S": "Sulphur"}

// namesOf are the names a search reads with the row each leads to; the neutron,
// which is no element, counts as having no proton. A substance or a material is
// found by its formula too.
func namesOf(from Sources, things []atlas.Findable[Page]) (names atlas.Names) {
	for _, e := range from.Table.All {
		for _, name := range []string{e.Name, also[e.Symbol]} {
			if name != "" {
				names.Add(e.Z, name)
			}
		}
	}
	names.Add(0, neutronName)
	for i, s := range from.Fluids {
		names.Add(firstSubstance+i, s.Name, s.Formula)
	}
	for i, m := range from.Materials {
		names.Add(firstMaterial+i, m.Name, m.Formula)
	}
	for i, e := range things {
		names.Add(firstEntry+i, append([]string{e.Name}, e.Also...)...)
	}
	return names
}

// firstNuclide is what a nuclide's place in the chart is counted from in a row,
// so that it is no atomic number; those of the substances and the materials are
// under nothing.
const (
	firstNuclide   = elements.Count + 1
	firstSubstance = -1000
	firstMaterial  = -500
	// firstEntry is what the things of the other subjects are counted from, past
	// every nuclide.
	firstEntry = firstNuclide + 100*elements.Count
)

// Find lists the elements and nuclides that match what was typed (FR-014): a
// name's word starting with it, a symbol, an atomic number, a nuclide as
// carbon-14, C-14 or 14C; substances and materials by name or formula.
func (d *Desk) Find(typed string) atlas.Search {
	s := atlas.Search{Typed: typed}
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
		for _, at := range d.names.Find(typed) {
			if at < 0 || at >= firstEntry {
				s.Rows = append(s.Rows, d.solidOrFluid(at)) // a formula with figures in it
			}
		}
		s.Rows = append(s.Rows, d.nuclideRows(word, named, number)...)
	}
	return s.Told()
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
	for _, z := range d.names.Find(word) {
		if !slices.Contains(out, z) {
			out = append(out, z)
		}
	}
	return out
}

// nuclideRows are the nuclides of the elements named, else of any, whose mass
// number starts with number: those that have just it first.
func (d *Desk) nuclideRows(word string, named []int, number string) (rows []atlas.Listed) {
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

func (d *Desk) nuclideRow(i int) atlas.Listed {
	n := d.Chart.All[i]
	_, short, _ := halfLife(n.Life)
	return atlas.Listed{At: firstNuclide + i, Name: d.name(n.Z, n.N), Under: "Half-life: " + short}
}

func (d *Desk) elementRow(z int) atlas.Listed {
	e := d.Table.Of(z)
	return atlas.Listed{At: z, Name: e.Name, Under: e.Symbol + ", element " + strconv.Itoa(z)}
}

func (d *Desk) solidOrFluid(at int) atlas.Listed {
	if at >= firstEntry {
		e := d.Things()[at-firstEntry]
		return atlas.Listed{At: at, Name: e.Name, Under: e.Under}
	}
	if at >= firstMaterial {
		m := &d.Materials[at-firstMaterial]
		return atlas.Listed{At: at, Name: m.Name, Under: "Material, " + m.Formula}
	}
	s := &d.Fluids[at-firstSubstance]
	return atlas.Listed{At: at, Name: s.Name, Under: "Phases of " + s.Formula}
}

// Look opens what a row of a search stands for.
func (d *Desk) Look(at int) {
	switch {
	case at >= firstEntry:
		d.page = d.page.With(d.Things()[at-firstEntry].Page)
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
