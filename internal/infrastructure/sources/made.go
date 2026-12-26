package sources

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"remarkablepro-common/domain/figures"
	"remarkablepro-common/domain/solid"

	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/facts"
	"inkmatter/internal/domain/materials"
	"remarkablepro-common/domain/passage"
	"remarkablepro-common/infrastructure/wikibox"
)

// Boxed is a material whose figures are read out of its article's data box. Kind
// is the structure it is drawn in, one of kinds with Atoms the elements in it;
// empty where none was checked (FR-203).
type Boxed struct {
	Key, Name, Formula, Family string
	Kind                       string
	Atoms                      []string
	Words                      passage.Passage
}

// FromBoxes are the materials read out of their articles' boxes (FR-201, FR-202),
// texts being the wikitexts by title. unread has the lines of the boxes that say
// no figure the atlas knows, so that none is passed over unseen.
func FromBoxes(in []Boxed, texts map[string]string, table *elements.Table) (out []materials.Material, unread, faults error) {
	for _, b := range in {
		m := materials.Material{Key: b.Key, Name: b.Name, Formula: b.Formula, Words: b.Words}
		fault := func(err error) {
			if err != nil {
				faults = errors.Join(faults, fmt.Errorf("%s: %w", b.Name, err))
			}
		}
		family := slices.Index(families, b.Family)
		text, has := texts[b.Words.Article]
		if family < 0 || !has {
			fault(fmt.Errorf("%w: family %q, article %q", ErrMaterial, b.Family, b.Words.Article))
			continue
		}
		m.Family = materials.Family(family)
		all, passed := boxed(wikibox.Material(text))
		if passed != nil {
			unread = errors.Join(unread, fmt.Errorf("%s: %w", b.Name, passed))
		}
		m.Figures = all
		if b.Kind != "" {
			var err error
			m.Structure, err = drawn(b.Kind, b.Atoms, all, table)
			fault(err)
		}
		out = append(out, m)
	}
	return out, unread, faults
}

// builds are the structures an element's box may name for a metal.
var builds = map[string]string{
	"face-centred cubic": "face-centred", "body-centred cubic": "body-centred", "hexagonal close-packed": "close-packed",
	"double hexagonal close-packed": "double close-packed", "body-centred tetragonal": "body-centred tetragonal",
}

// Metals are the elements that are metals and whose cell was measured except for
// those already among the materials. undrawn tells whose structure is left out and
// why.
func Metals(table *elements.Table, have []materials.Material) (out []materials.Material, undrawn error) {
	for _, e := range table.All {
		metal := false
		switch elements.FamilyOf(e.Z) {
		case elements.Alkali, elements.AlkalineEarth, elements.Transition, elements.PostTransition, elements.Lanthanide, elements.Actinide:
			metal = true
		}
		_, measured := facts.Find(e.More, facts.Edge)
		dense := e.Figures[elements.Density]
		if !metal || !measured || !dense.Known() || dense.Said != "" ||
			slices.ContainsFunc(have, func(m materials.Material) bool { return m.Element == e.Symbol && m.Family == materials.Metals }) {
			continue
		}
		m := materials.Material{Key: strings.ToLower(e.Name), Name: e.Name, Formula: e.Symbol, Family: materials.Metals, Element: e.Symbol, Figures: ofElement(e)}
		built, _ := facts.Find(e.More, facts.Built)
		kind, known := builds[built.Value]
		if !known {
			undrawn = errors.Join(undrawn, fmt.Errorf("%s: %s", e.Name, built.Value))
		} else if s, err := drawn(kind, []string{e.Symbol}, m.Figures, table); err != nil {
			undrawn = errors.Join(undrawn, fmt.Errorf("%s: %w", e.Name, err))
		} else {
			m.Structure = s
		}
		out = append(out, m)
	}
	return out, undrawn
}

// ofAtomAlone are the kinds of figure that are of an atom, not of the metal.
var ofAtomAlone = []facts.Kind{facts.Shells, facts.SecondIonisation, facts.ThirdIonisation, facts.AtomicRadius, facts.VanDerWaals, facts.Discovered, facts.Isolated}

// ofElement are an element's figures that are of the solid it makes.
func ofElement(e elements.Element) (out []facts.Fact) {
	for _, p := range []struct {
		of   elements.Property
		kind facts.Kind
		unit string
	}{{elements.Density, facts.Density, "kg/m³"}, {elements.Melting, facts.Melting, "K"}, {elements.Boiling, facts.Boiling, "K"}, {elements.Conductivity, facts.Conductivity, "W/(m·K)"}} {
		if v := e.Figures[p.of]; v.Known() {
			value := strings.TrimSpace(v.Mark + " " + v.Text)
			out = append(out, facts.Fact{Of: p.kind, Value: value, Unit: p.unit, Note: wikibox.Remarks(v.Form, v.When, v.Said)})
		}
	}
	for _, f := range e.More {
		if !slices.Contains(ofAtomAlone, f.Of) {
			out = append(out, f)
		}
	}
	return out
}

// completed is a material with the figures of all that are of a kind it lacks.
func completed(m materials.Material, all []facts.Fact) materials.Material {
	own := len(m.Figures)
	for _, f := range all {
		if _, has := facts.Find(m.Figures[:own], f.Of); !has {
			m.Figures = append(m.Figures, f)
		}
	}
	return m
}

// nearby is how far, in parts of it, the density of a cell may be from the one
// measured.
const nearby = 0.05

// drawn is a structure by its kind with the edges among some figures. A cell whose
// atoms weigh something other than the material does is refused: the kind, the
// edges or the density is of another form (FR-203).
func drawn(kind string, atoms []string, all []facts.Fact, table *elements.Table) (s solid.Structure, err error) {
	k, ok := kinds[kind]
	if !ok || len(k.places) != len(atoms) {
		return s, fmt.Errorf("%w: %s of %v", ErrMaterial, kind, atoms)
	}
	s = solid.Structure{Shape: k.shape, Name: shapeNames[k.shape], Times: [3]int{1, 1, 1}, Joined: len(atoms) > 1}
	if k.shape == solid.Hexagonal {
		s.Times = [3]int{2, 2, 1}
	}
	for i, places := range k.places {
		for _, at := range places {
			s.Atoms = append(s.Atoms, solid.Atom{Element: atoms[i], At: at})
		}
	}
	edge := func(name string, into *figures.Decimal) (note string, err error) {
		for _, f := range all {
			first, rest, _ := strings.Cut(f.Note, ", ")
			if f.Of != facts.Edge || first != name && f.Note != "" {
				continue
			}
			digits, _, _ := strings.Cut(f.Value, wikibox.OffBy)
			*into, err = figures.Parse(strings.ReplaceAll(digits, ",", ""))
			return rest, err
		}
		return "", fmt.Errorf("%w: no edge %s", ErrMaterial, name)
	}
	if s.Note, err = edge("a", &s.A); err != nil {
		return solid.Structure{}, err
	}
	if k.shape != solid.Cubic {
		if _, err = edge("c", &s.C); err != nil {
			return solid.Structure{}, err
		}
	}
	dense, ok := facts.Find(all, facts.Density)
	least, most := ends(dense)
	if weighs := weighed(&s, table); !ok || weighs < least*(1-nearby) || weighs > most*(1+nearby) {
		return solid.Structure{}, fmt.Errorf("%w: a %s cell would weigh %.0f kg/m³, not %s", ErrMaterial, kind, weighs, dense.String())
	}
	return s, nil
}

// ends are the lowest and the highest a figure may be.
func ends(f facts.Fact) (least, most float64) {
	low, high, ranges := strings.Cut(f.Value, " to ")
	least, _ = facts.Fact{Value: low}.Size()
	if !ranges {
		return least, least
	}
	most, _ = facts.Fact{Value: high}.Size()
	return least, most
}

var shapeNames = map[solid.Shape]string{solid.Cubic: "cubic", solid.Hexagonal: "hexagonal", solid.Tetragonal: "tetragonal"}

// weighed is the density of a structure's cell in kg/m³.
func weighed(s *solid.Structure, table *elements.Table) float64 {
	const (
		dalton = 1.66053906660e-27 // kg, CODATA 2018
		pm     = 1e-12             // metres
	)
	total := 0.0
	for _, a := range s.Atoms {
		for _, e := range table.All {
			if e.Symbol == a.Element {
				total += e.Figures[elements.Weight].Low
			}
		}
	}
	a, c := s.A.Float()*pm, s.C.Float()*pm
	volume := a * a * cmp.Or(c, a)
	if s.Shape == solid.Hexagonal {
		volume *= math.Sqrt(3) / 2
	}
	return total * dalton / volume
}
