package sources

import (
	"cmp"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"remarkablepro-common/domain/figures"
	"remarkablepro-common/infrastructure/wikibox"

	"inkmatter/internal/domain/facts"
)

// told is a figure of a box with what may stand round it: the form it is of before
// it, its unit and a remark after it.
var told = regexp.MustCompile(`^(?:([^:]*[^\d:\s.][^:]*): ?)?` +
	`(~|≈|est\. |ca\. |>)? ?([+−-]?\d[\d.,]*)(?:\((\d+)\))?` +
	`(?:([\x{2013}-]|±)(\d[\d.,]*))?(?: ?× ?10([⁻⁰¹²³⁴⁵⁶⁷⁸⁹]+))?` +
	`(?: ?(?:/K|K|GPa|pm|m·s⁻¹))?(?: ?\((.*)\))?$`)

// more are the figures of a box besides those the table is coloured by (FR-200):
// the unit each is in and how many powers of ten larger the box's own is.
var more = []struct {
	of            facts.Kind
	key, comment  string
	unit, holdsAt string
	shift         int
}{
	{facts.SecondIonisation, "ionization energy 2", "ionization energy 2 comment", "kJ/mol", "", 0},
	{facts.ThirdIonisation, "ionization energy 3", "ionization energy 3 comment", "kJ/mol", "", 0},
	{facts.AtomicRadius, "atomic radius", "atomic radius comment", "pm", "", 0},
	{facts.VanDerWaals, "Van der Waals radius", "Van der Waals radius comment", "pm", "", 0},
	{facts.TriplePoint, "triple point K", "triple point comment", "K", "", 0},
	{facts.TriplePoint, "triple point kPa", "triple point comment", "kPa", "", 0},
	{facts.CriticalPoint, "critical point K", "critical point comment", "K", "", 0},
	{facts.CriticalPoint, "critical point MPa", "critical point comment", "MPa", "", 0},
	{facts.Fusion, "heat fusion", "heat fusion comment", "kJ/mol", "", 0},
	{facts.Vaporisation, "heat vaporization", "heat vaporization comment", "kJ/mol", "", 0},
	{facts.HeatCapacity, "heat capacity", "heat capacity comment", "J/(mol·K)", "", 0},
	{facts.HeatCapacity, "heat capacity 2", "heat capacity 2 comment", "J/(mol·K)", "", 0},
	{facts.Expansion, "thermal expansion", "", "× 10⁻⁶ /K", "", 0},
	{facts.Expansion, "thermal expansion at 25", "", "× 10⁻⁶ /K", "at 25 °C", 0},
	{facts.VapourPressure, "vapor pressure 1", "vapor pressure comment", "K", "1 Pa", 0},
	{facts.VapourPressure, "vapor pressure 10", "vapor pressure comment", "K", "10 Pa", 0},
	{facts.VapourPressure, "vapor pressure 100", "vapor pressure comment", "K", "100 Pa", 0},
	{facts.VapourPressure, "vapor pressure 1 k", "vapor pressure comment", "K", "1 kPa", 0},
	{facts.VapourPressure, "vapor pressure 10 k", "vapor pressure comment", "K", "10 kPa", 0},
	{facts.VapourPressure, "vapor pressure 100 k", "vapor pressure comment", "K", "100 kPa", 0},
	{facts.MeltDensity, "density gpcm3mp", "", "kg/m³", "", toKilograms},
	{facts.BoilDensity, "density gpcm3bp", "", "kg/m³", "", toKilograms},
	{facts.Stiffness, "Young's modulus", "", "GPa", "Young's modulus", 0},
	{facts.Shear, "Shear modulus", "", "GPa", "shear modulus", 0},
	{facts.Bulk, "Bulk modulus", "", "GPa", "bulk modulus", 0},
	{facts.Poisson, "Poisson ratio", "", "", "", 0},
	{facts.Tensile, "tensile strength", "", "MPa", "", 0},
	{facts.Hardness, "Mohs hardness", "", "", mohs, 0},
	{facts.Hardness, "Mohs hardness 2", "", "", mohs, 0},
	{facts.Vickers, "Vickers hardness", "", "MPa", "", 0},
	{facts.Brinell, "Brinell hardness", "", "MPa", "", 0},
	{facts.Sound, "speed of sound", "speed of sound comment", "m/s", "", 0},
	{facts.Sound, "speed of sound rod at 20", "", "m/s", "thin rod, 20 °C", 0},
	{facts.Sound, "speed of sound rod at r.t.", "speed of sound rod at r.t. comment", "m/s", "thin rod", 0},
	{facts.Conductivity, "thermal conductivity 2", "", "W/(m·K)", "", 0},
	{facts.Curie, "Curie point K", "", "K", "Curie point", 0},
	{facts.Gap, "band gap", "", "eV", "", 0},
}

const (
	mohs       = "Mohs' scale"
	resistance = "electrical resistivity"
)

// remarks puts a remark in the atlas's words.
var remarks = strings.NewReplacer("[[", "", "]]", "", "at r.t.", "at room temperature", "r.t.", "at room temperature", "poly", "of many crystals", "gray", "grey",
	" form", "", "alpha (α-S", "(α-S", "beta (β-S", "(β-S", "alpha", "α", "beta", "β", "at triple point", "at the triple point", "at t.p.", "at the triple point",
	"at m.p.", "at the melting point", ":", ",", "  ", " ", "\u2013", wikibox.UpTo)

// inFormula is a figure of a formula, which stand under the line.
var inFormula = regexp.MustCompile(`([A-Z][a-z]?)(\d)\b`)

func subscripts(s string) string {
	return inFormula.ReplaceAllStringFunc(s, func(m string) string { return m[:len(m)-1] + string(rune('₀'+rune(m[len(m)-1]-'0'))) })
}

// remarked is what stands beside a figure: its parts that say something, each once.
func remarked(parts ...string) string {
	var out []string
	for _, p := range parts {
		p = subscripts(strings.Trim(remarks.Replace(strings.TrimSpace(p)), " ,"))
		if strings.HasPrefix(p, "(") && strings.HasSuffix(p, ")") {
			p = strings.Trim(p, "() ")
		}
		if p == "?" {
			p = "in doubt"
		}
		if p != "" && !strings.Contains(strings.Join(out, ", "), p) {
			out = append(out, p)
		}
	}
	return strings.Join(out, ", ")
}

// Other ways a box writes a figure.
var (
	bracketed = regexp.MustCompile(`^\(([\d.]+)\)$`)
	formAhead = regexp.MustCompile(`^\(([^()]*)\) (.*)$`)
	linked    = regexp.MustCompile(` *\[http[^\]]*\]`)
	worked    = regexp.MustCompile(`^[^=\d]*\d*[A-Z][^=]*= `)
	formLine  = regexp.MustCompile(`^(\([^()]*\))\n`)
	ownLine   = regexp.MustCompile(`\n(\([^()]*\))(\n|$)`)
	alone     = regexp.MustCompile(`^(~?)10([⁻⁰¹²³⁴⁵⁶⁷⁸⁹]+)$`)
)

// inBrackets is what a figure in brackets says of itself: the source does not say
// why it brackets some.
const inBrackets = "in brackets in the source"

// neat is a line of a box as tell reads it, with what it says of itself; empty for
// one that says that there is no figure.
func neat(line string) (text, remark string) {
	line = worked.ReplaceAllString(linked.ReplaceAllString(strings.TrimSpace(line), ""), "")
	if m := bracketed.FindStringSubmatch(line); m != nil {
		return m[1], inBrackets
	}
	if m := formAhead.FindStringSubmatch(line); m != nil {
		line, remark = m[2], m[1]
	}
	switch {
	case line == "?":
		return "", ""
	case strings.HasPrefix(line, "."):
		line = "0" + line
	}
	return line, remark
}

// markWords are the marks before a figure.
var markWords = map[string]string{">": "more than "}

// tell reads one figure of a box.
func tell(of facts.Kind, text, remark, holdsAt, unit string, shift int) (facts.Fact, error) {
	text, own := neat(text)
	if m := alone.FindStringSubmatch(text); m != nil {
		return facts.Fact{Of: of, Value: strings.Replace(m[1], "~", "about ", 1) + "10" + m[2], Unit: unit, Note: remarked(holdsAt, remark)}, nil
	}
	m := told.FindStringSubmatch(text)
	if m == nil {
		return facts.Fact{}, fmt.Errorf("%w: %q is no figure", ErrSource, text)
	}
	const (
		form = iota + 1
		mark
		value
		loose
		joint
		other
		power
		after
	)
	read := func(s string) (figures.Decimal, error) {
		d, err := figures.Parse(strings.TrimPrefix(strings.Replace(s, "-", figures.Minus, 1), "+"))
		return d.Shift(shift), err
	}
	d, err := read(m[value])
	f := facts.Fact{Of: of, Value: d.String(), Unit: unit, Note: remarked(holdsAt, own, m[form], m[after], remark)}
	if m[mark] != "" {
		f.Value = cmp.Or(markWords[m[mark]], "about ") + f.Value
	}
	if m[loose] != "" {
		off, fault := read(m[loose])
		off.Places = d.Places
		f.Value, err = f.Value+wikibox.OffBy+off.String(), errors.Join(err, fault)
	}
	if m[other] != "" {
		off, fault := read(m[other])
		by := wikibox.UpTo
		if m[joint] == "±" {
			by = wikibox.OffBy
		}
		f.Value, err = f.Value+by+off.String(), errors.Join(err, fault)
	}
	if m[power] != "" {
		f.Value += " × 10" + m[power]
	}
	return f, err
}

// further are the rest of a box's figures. A line of a field that is no figure is a
// fault, so that nothing is passed over unseen.
func further(b map[string]string) (out []facts.Fact, faults error) {
	add := func(f facts.Fact, key string, err error) {
		if err != nil {
			faults = errors.Join(faults, fmt.Errorf("%s: %w", key, err))
			return
		}
		out = append(out, f)
	}
	words := func(of facts.Kind, key, note string) {
		if text := strings.Join(strings.Fields(strings.ReplaceAll(b[key], "\n", ", ")), " "); text != "" {
			out = append(out, facts.Fact{Of: of, Value: spelt.Replace(text), Note: note})
		}
	}
	words(facts.Shells, "electrons per shell", remarked(b["electrons per shell comment"]))
	built(b, &out)
	for _, m := range more {
		// A form on a line ahead of its figure and a remark on one after it belong
		// to it.
		for _, line := range strings.Split(ownLine.ReplaceAllString(formLine.ReplaceAllString(b[m.key], "$1 "), " $1$2"), "\n") {
			if text, _ := neat(line); text != "" {
				f, err := tell(m.of, line, b[m.comment], m.holdsAt, m.unit, m.shift)
				add(f, m.key, err)
			}
		}
	}
	for _, line := range strings.Split(b["thermal expansion comment"], "\n") {
		if strings.Contains(line, "/K") {
			f, err := tell(facts.Expansion, line, "", "", "/K", 0)
			add(f, "thermal expansion comment", err)
		}
	}
	for _, at := range []struct{ key, when string }{{resistance, ""}, {resistance + " at 0", "at 0 °C"}, {resistance + " at 20", "at 20 °C"}} {
		if b[at.key] != "" {
			f, err := tell(facts.Resistivity, b[at.key], b[at.key+" comment"], at.when, b[resistance+" unit prefix"]+"Ω·m", 0)
			add(f, at.key, err)
		}
	}
	for _, line := range strings.Split(b["magnetic ordering"], "\n") {
		if form, kind, _ := cutBack(line, ": "); kind != "" {
			kind, _, _ = strings.Cut(kind, " (")
			out = append(out, facts.Fact{Of: facts.Magnetism, Value: spelt.Replace(strings.ToLower(kind[:1]) + kind[1:]), Note: remarked(form, b["magnetic ordering comment"])})
		}
	}
	for _, line := range strings.Split(b["magnetic susceptibility"], "\n") {
		if line = strings.TrimSpace(line); line != "" {
			f, err := tell(facts.Susceptibility, strings.Replace(line, " cm³/mol", "", 1), b["magnetic susceptibility comment"], "", "cm³/mol", 0)
			add(f, "magnetic susceptibility", err)
		}
	}
	words(facts.Discovered, "discovered by", "")
	words(facts.Discovered, "discovery and first isolation by", "and isolated")
	words(facts.Isolated, "first isolation by", b["first isolation date"])
	number, _, _ := strings.Cut(b["CAS number"], "\n")
	if number != "" {
		form, own, _ := cutBack(number, ": ")
		out = append(out, facts.Fact{Of: facts.Number, Value: own, Note: remarked(form)})
	}
	return out, faults
}

// cutBack is what stands before the last joint of s and after it; all of it is after
// where there is none.
func cutBack(s, joint string) (before, after string, ok bool) {
	if i := strings.LastIndex(s, joint); i >= 0 {
		return s[:i], strings.TrimSpace(s[i+len(joint):]), true
	}
	return "", strings.TrimSpace(s), false
}

// spelt puts American spellings in the atlas's.
var spelt = strings.NewReplacer("centered", "centred", "gray", "grey", " (hcp)", "", " (dhcp)", "", " (fcc)", "", " (bcc)", "", " & ", " and ", "facecentered", "face-centred ", "facecentred", "face-centred ", "bodycentred", "body-centred ", "bodycentered", "body-centred ",
	"face centered", "face-centred", "body-centered-", "body-centred ", "cubic body-centered", "body-centred cubic", "close packed", "close-packed", "nonmagnetic", "non-magnetic", "\u2013", wikibox.UpTo)

// edges are a cell's in a box: the letter with r or h where the source gives both
// the cell on a rhombus and that on hexagons.
var (
	edges = regexp.MustCompile(`([abcαβγ])([rhᵣₕ]?) ?= ?([\d.]+)(?:\(\d+\))? ?(pm|nm|°)`)
	when  = regexp.MustCompile(`\((at[^()]*|estimated|predicted|extrapolated)\)`)
)

// built reads how the atoms lie, in the first form and in the second.
func built(b map[string]string, out *[]facts.Fact) {
	for _, n := range []string{"", " 2"} {
		name := b["crystal structure"+n]
		if name == "" {
			continue
		}
		form := remarked(strings.TrimSuffix(b["crystal structure"+n+" prefix"], ":"), b["crystal structure"+n+" comment"])
		*out = append(*out, facts.Fact{Of: facts.Built, Value: spelt.Replace(name), Note: form})
		text := b["lattice constant"+n] + b["lattice constants"+n]
		at := ""
		if m := when.FindStringSubmatch(text); m != nil {
			at = m[1]
		}
		for _, m := range edges.FindAllStringSubmatch(text, -1) {
			d, _ := figures.Parse(m[3]) // digits and a point, as the pattern has them
			f := facts.Fact{Of: facts.Edge, Unit: "pm", Note: remarked(m[1]+map[string]string{"h": " on hexagons", "ₕ": " on hexagons"}[m[2]], at)}
			switch m[4] {
			case "nm":
				d = d.Shift(toPicometres)
			case "°":
				f.Of, f.Unit = facts.Angle, "°"
			}
			f.Value = d.String()
			*out = append(*out, f)
		}
	}
}

const toPicometres = 3 // powers of ten from nanometres
