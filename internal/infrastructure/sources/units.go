package sources

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"inkmatter/internal/domain/facts"
	"inkmatter/internal/domain/figures"
)

// unit is how the atlas writes one and how many powers of ten larger the source's
// own is.
type unit struct {
	shown string
	shift int
}

// boxUnits are those the boxes of the materials use, each by its factors with their
// powers in the order of the alphabet, however a box writes it.
var boxUnits = map[string]unit{
	"cm-3 g1": {"kg/m³", 3}, "g1 mL-1": {"kg/m³", 3}, "g1 ml-1": {"kg/m³", 3}, "kg1 m-3": {"kg/m³", 0}, "L-1 g1": {"kg/m³", 0}, "Mg1 m-3": {"kg/m³", 3},
	"g1 mol-1": {"g/mol", 0}, "cm3 mol-1": {"cm³/mol", 0}, "kJ1 mol-1": {"kJ/mol", 0},
	"J1 K-1 mol-1": {"J/(mol·K)", 0}, "JK-1 mol-1": {"J/(mol·K)", 0}, "J1 K-1 g-1": {"J/(g·K)", 0}, "J1 K-1 kg-1": {"J/(kg·K)", 0},
	"K-1 W1 m-1": {"W/(m·K)", 0}, "K-1 W1 cm-1": {"W/(m·K)", 2}, "K-1 W1 m-2 m1": {"W/(m·K)", 0}, "K-1 m-1 mW1": {"W/(m·K)", -3}, "K-1 cm-1 mW1": {"W/(m·K)", -1},
	"eV1": {"eV", 0}, "V-1 cm2 s-1": {"cm²/(V·s)", 0}, "g-1 mC1 s1": {"cm²/(V·s)", 4}, "Å1": {"pm", 2}, "Angstroms1": {"pm", 2}, "nm1": {"pm", toPicometres}, "pm1": {"pm", 0}, "°C1": {"°C", 0}, "˚C1": {"°C", 0}, "C1": {"°C", 0}, "K1": {"K", 0}, "°1": {"°", 0},
}

var factor = regexp.MustCompile(`([A-Za-zµÅΩ°˚]+)([⁺⁻⁰¹²³⁴⁵⁶⁷⁸⁹]+|-?\d)?`)

// unitOf reads a unit; false for one not in the list.
func unitOf(text string) (unit, bool) {
	var all []string
	for i, part := range strings.Split(text, "/") {
		for _, f := range factor.FindAllStringSubmatch(part, -1) {
			power := 1
			if f[2] != "" {
				power, _ = strconv.Atoi(strings.Replace(figures.Lowered(f[2]), figures.Minus, "-", 1))
			}
			if i > 0 {
				power = -power
			}
			all = append(all, f[1]+strconv.Itoa(power))
		}
	}
	slices.Sort(all)
	u, ok := boxUnits[strings.Join(all, " ")]
	return u, ok
}

// amount is a figure at the head of a line: a name for it, a mark, its digits with
// how far off they may be or the end of a range and a power of ten.
var amount = regexp.MustCompile(`^(?:([^\d:=]*[^\d:=\s(~][^:=]*?) ?[:=] ?)?` +
	`(~|≈|≥|≤|>|<|c\.|ca\.|circa|about|approx\.|around)? ?([+\x{2212}\x{2013}-]?\d[\d,]*(?:\.\d+)?)(?:\((\d+)\))?` +
	`(?: ?(\x{2013}|-|±|to) ?([\x{2212}-]?\d[\d,]*(?:\.\d+)?))?(?: ?[×·⋅*x] ?10 ?([⁻⁰¹²³⁴⁵⁶⁷⁸⁹]+))?(.*)$`)

// byPower is a power of ten as programs write it.
var byPower = regexp.MustCompile(`e[-\x{2212}]?\d+`)

// tail is what follows the digits: the unit, then a remark.
var tail = regexp.MustCompile(`^(.*?)(?:(?: \(|,|;| at | @ |\[)(.*))?$`)

var boxMarks = map[string]string{">": "more than ", "≥": "at least ", "<": "less than ", "≤": "at most "}

// read reads a line of a box as a figure in one of the units wanted; none are for a
// bare number. usual is the unit of one that names none.
func read(of facts.Kind, line, usual string, wanted ...string) (facts.Fact, error) {
	refused := fmt.Errorf("%w: %q", ErrSource, line)
	const (
		name = iota + 1
		mark
		digits
		off
		joint
		other
		power
		rest
	)
	line = byPower.ReplaceAllStringFunc(strings.TrimSpace(line), func(m string) string { return " × 10" + figures.Raise(strings.TrimPrefix(m, "e")) })
	if inside := strings.TrimSuffix(strings.TrimPrefix(line, "("), ")"); len(inside) == len(line)-2 && !strings.Contains(inside, "(") {
		line = inside
	}
	m := amount.FindStringSubmatch(line)
	if m == nil {
		return facts.Fact{}, refused
	}
	after := tail.FindStringSubmatch(m[rest])
	text, remark, u := strings.TrimSpace(after[1]), after[2], unit{}
	if len(wanted) == 0 {
		text, remark = "", m[rest]
	}
	switch {
	case text != "" || usual != "":
		var ok bool
		if u, ok = unitOf(cmp.Or(text, usual)); !ok || !slices.Contains(wanted, u.shown) {
			return facts.Fact{}, refused
		}
	case len(wanted) > 0:
		return facts.Fact{}, refused
	}
	number := func(s string) string {
		s = strings.TrimPrefix(strings.NewReplacer("-", figures.Minus, "\u2013", figures.Minus).Replace(strings.ReplaceAll(s, ",", "")), "+")
		d, _ := figures.Parse(s) // digits, as the pattern has them
		return d.Shift(u.shift).String()
	}
	f := facts.Fact{Of: of, Unit: u.shown, Value: number(m[digits])}
	if m[mark] != "" {
		f.Value = cmp.Or(boxMarks[m[mark]], "about ") + f.Value
	}
	if m[off] != "" {
		d, _ := figures.Parse(strings.ReplaceAll(m[digits], ",", ""))
		by, _ := figures.Parse(m[off])
		by.Places = d.Places
		f.Value += offBy + by.Shift(u.shift).String()
	}
	if m[other] != "" {
		by := upTo
		if m[joint] == "±" {
			by = offBy
		}
		f.Value += by + number(m[other])
	}
	if m[power] != "" {
		f.Value += " × 10" + m[power]
	}
	f.Note = remarksOf(strings.TrimSpace(m[name]), remark)
	return f, nil
}

// colder is a remark that begins with a figure less than nought.
var colder = regexp.MustCompile(`^\x{2212}\d`)

// remarksOf joins what stands round a figure into one remark.
func remarksOf(parts ...string) string {
	var out []string
	for _, p := range parts {
		p = strings.Trim(spaced(strings.NewReplacer(") (", ", ", " (", ", ", "(", "", ")", "", "]", "", "[", "", "（", "", "）", "").Replace(p)), " ,;:")
		if !colder.MatchString(p) {
			p = strings.TrimPrefix(p, figures.Minus)
		}
		p = strings.TrimSuffix(p, figures.Minus)
		if p != "" && !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	return strings.Join(out, ", ")
}

// british puts a box's words in the atlas's spelling.
var british = strings.NewReplacer("Colorless", "colourless", "colorless", "colourless", "Color", "Colour", "color", "colour", "Luster", "lustre", "gray", "grey", "Gray", "Grey", "fiber", "fibre", " luster", " lustre",
	"centered", "centred", "evapor", "evapor", "vapor", "vapour", "odor", "odour", "@", "at ", "r.t.", "room temperature")
