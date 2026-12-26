package sources

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"

	"remarkablepro-common/domain/figures"

	"inkmatter/internal/domain/electromagnetism"
	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/facts"
	"inkmatter/internal/domain/materials"
)

// WrittenElectromagnetism is what is kept by hand beside the figures of the
// elements and materials held.
type WrittenElectromagnetism struct {
	Pages      map[string]int64
	Conductors []WrittenConductor
	Magnets    []WrittenMagnet
}

// WrittenConductor is a row of Wikipedia's table of resistivities: Says is the row,
// out of which its figure is read.
type WrittenConductor struct {
	Name, Formula, Material string
	Said
}

// WrittenMagnet is a material with the temperature its order lasts to, in kelvin
// unless Celsius. Kind is where its order was read, empty for none given.
type WrittenMagnet struct {
	Name, Formula, Material, Element string
	Lasts                            string
	Celsius                          bool
	Order                            string
	Kind                             Said
	Said
}

var (
	// ohmMetres are the powers of ten of an ohm metre in each unit a figure is in.
	ohmMetres  = map[string]int{"Ω·m": 0, "µΩ·m": -6, "nΩ·m": -9}
	magnetics  = []string{"ferro", "ferri", "antiferro", ""}
	scientific = regexp.MustCompile(`^(?:([\d.,]+) × )?10([⁻⁰¹²³⁴-⁹]+)$`)
	roughly    = regexp.MustCompile(`^(about|more than) `)
	valued     = regexp.MustCompile(`\{\{val\|([^{}]*)\}\}`)
	// ordered is what an element's box says of an order with where it ends.
	ordered = regexp.MustCompile(`\b(ferro|antiferro)magnetic(?: below|-paramagnetic transition at| to paramagnetic transition at) ([\d.]+) K`)
)

// powerOfTen reads a figure that may have a power of ten after it or be one.
func powerOfTen(text string) (figures.Decimal, error) {
	if m := scientific.FindStringSubmatch(text); m != nil {
		text = cmp.Or(m[1], "1") + "E" + figures.Lowered(m[2])
	}
	return figures.Parse(text)
}

// conducting reads a resistivity as the materials have it, in ohm metres.
func conducting(f facts.Fact) (r electromagnetism.Range, err error) {
	shift, known := ohmMetres[f.Unit]
	if !known {
		return r, fmt.Errorf("%w: a resistivity in %q", ErrMaterial, f.Unit)
	}
	text := f.Value
	if m := roughly.FindStringSubmatch(text); m != nil {
		r.Rough, text = m[1], strings.TrimPrefix(text, m[0])
	}
	first, second, two := strings.Cut(text, " to ")
	if r.Low, err = powerOfTen(first); err != nil {
		return r, fmt.Errorf("%w: a resistivity of %q", err, f.Value)
	}
	r.High = r.Low
	if two {
		if r.High, err = powerOfTen(second); err != nil {
			return r, fmt.Errorf("%w: a resistivity of %q", err, f.Value)
		}
	}
	r.Low, r.High = r.Low.Shift(shift), r.High.Shift(shift)
	return r, nil
}

// inRow reads the resistivity in a row of the table: its one figure or the two of a
// range.
func inRow(says []string) (r electromagnetism.Range, err error) {
	var all []figures.Decimal
	for _, m := range valued.FindAllStringSubmatch(strings.Join(says, "\n"), -1) {
		digits, power := "1", ""
		for part := range strings.SplitSeq(m[1], "|") {
			if e, is := strings.CutPrefix(part, "e="); is {
				power = "E" + e
			} else {
				digits = part
			}
		}
		d, fault := figures.Parse(digits + power)
		err = errors.Join(err, fault)
		all = append(all, d)
	}
	if err != nil || len(all) == 0 || len(all) > 2 {
		return r, errors.Join(err, fmt.Errorf("%w: a row with %d figures", ErrMaterial, len(all)))
	}
	r.Low, r.High = all[0], all[len(all)-1]
	return r, nil
}

// Electromagnetism is every resistivity and magnetic order: those of the materials
// held, those of the elements that are none of them and those written down, each held
// to its page. A figure held wins over one written down.
func Electromagnetism(in WrittenElectromagnetism, pages map[string]string, held []materials.Material, table *elements.Table) (out electromagnetism.Atlas, faults error) {
	add := func(of electromagnetism.Named, f facts.Fact) {
		r, err := conducting(f)
		if err != nil {
			faults = errors.Join(faults, fmt.Errorf("%s: %w", of.Name, err))
		}
		out.Conductors = append(out.Conductors, electromagnetism.Conductor{Named: of, Resists: r, Note: f.Note})
	}
	last := func(of electromagnetism.Named, all []facts.Fact) {
		if m, ok := lasting(all); ok {
			m.Named = of
			out.Magnets = append(out.Magnets, m)
		}
	}
	for _, m := range held {
		of := electromagnetism.Named{Name: m.Name, Formula: m.Formula, Material: m.Key}
		if f, ok := facts.Find(m.Figures, facts.Resistivity); ok {
			add(of, f)
		}
		last(of, m.Figures)
	}
	for _, e := range table.All {
		if slices.ContainsFunc(held, func(m materials.Material) bool { return m.Element == e.Symbol }) {
			continue
		}
		of := electromagnetism.Named{Name: e.Name, Formula: e.Symbol, Element: e.Symbol}
		// Carbon's is graphite's, which is a material held.
		f, ok := facts.Find(e.More, facts.Resistivity)
		if ok && !slices.ContainsFunc(held, func(m materials.Material) bool { return strings.EqualFold(m.Name, f.Note) }) {
			add(of, f)
		}
		last(of, e.More)
	}
	for _, w := range in.Conductors {
		if slices.ContainsFunc(out.Conductors, func(c electromagnetism.Conductor) bool { return c.Name == w.Name }) {
			continue
		}
		r, err := inRow(w.Says)
		if err = errors.Join(err, w.holds(pages)); err != nil {
			faults = errors.Join(faults, fmt.Errorf("%s: %w", w.Name, err))
		}
		out.Conductors = append(out.Conductors, electromagnetism.Conductor{Named: electromagnetism.Named{Name: w.Name, Formula: w.Formula, Material: w.Material}, Resists: r})
	}
	for _, w := range in.Magnets {
		if slices.ContainsFunc(out.Magnets, func(m electromagnetism.Magnet) bool { return m.Name == w.Name }) {
			continue
		}
		m, err := w.read(pages)
		if err != nil {
			faults = errors.Join(faults, fmt.Errorf("%s: %w", w.Name, err))
		}
		out.Magnets = append(out.Magnets, m)
	}
	return out.Sorted(), faults
}

// lasting is the order a thing's own figures give with the temperature it lasts to;
// false where they give no temperature.
func lasting(all []facts.Fact) (m electromagnetism.Magnet, ok bool) {
	said, _ := facts.Find(all, facts.Magnetism)
	text := ""
	if at := ordered.FindStringSubmatch(said.Value); at != nil {
		m.Order, text = electromagnetism.Order(slices.Index(magnetics, at[1])), at[2]
	} else if f, has := facts.Find(all, facts.Curie); has {
		name, _ := strings.CutSuffix(said.Value, "magnetic")
		text = f.Value
		if m.Order = electromagnetism.Order(slices.Index(magnetics, name)); m.Order < 0 {
			m.Order = electromagnetism.Unknown
		}
	}
	d, err := figures.Parse(text)
	m.Lasts = electromagnetism.Range{Low: d, High: d}
	return m, err == nil
}

func (w WrittenMagnet) read(pages map[string]string) (m electromagnetism.Magnet, err error) {
	const atFreezing = 273.15 // kelvin at 0 °C
	m.Named = electromagnetism.Named{Name: w.Name, Formula: w.Formula, Material: w.Material, Element: w.Element}
	err = w.holds(pages, w.Lasts)
	order := slices.Index(magnetics, w.Order)
	if m.Order = electromagnetism.Order(order); order < 0 {
		err = errors.Join(err, fmt.Errorf("%w: an order called %q", ErrMaterial, w.Order))
	}
	if w.Order != "" {
		err = errors.Join(err, w.Kind.holds(pages))
	}
	low, high, fault := ReadRange(w.Lasts)
	if m.Lasts = (electromagnetism.Range{Low: low, High: high}); w.Celsius {
		// To the whole kelvin, since the source gives whole tens of degrees.
		warmer := func(d figures.Decimal) figures.Decimal {
			return figures.Decimal{Digits: int64(math.Round(d.Float() + atFreezing))}
		}
		m.Lasts = electromagnetism.Range{Low: warmer(low), High: warmer(high)}
	}
	return m, errors.Join(err, fault)
}
