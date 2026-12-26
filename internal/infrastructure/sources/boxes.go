package sources

import (
	"cmp"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"inkmatter/internal/domain/facts"
	"inkmatter/internal/domain/figures"
)

var (
	index   = regexp.MustCompile(` (n[αβγωε₁₂₃ₑₒ] ?=)`)
	another = regexp.MustCompile(` or ([\x{2212}\d][\d.,]*[ °])`)
	beside  = regexp.MustCompile(`\), ([\x{2212}\d])`)
	// dashed is a dash between words.
	dashed   = regexp.MustCompile(` \x{2013} ([^\d ])`)
	between  = regexp.MustCompile(`(\d)\x{2013}(\d)`)
	common   = regexp.MustCompile(`\b[A-Z][a-z]{2,}`)
	leftLink = regexp.MustCompile(`\[\[(?:[^\[\]|]*\|)?|\]\]`)
	// charge is that of an ion however a box writes it.
	charge = regexp.MustCompile(`([A-Z][a-z]?)(\(?)([0-9₀-₉²³⁴-⁹]?)([+⁺⁻\x{2212}-])(\)?)(\)|,|$)`)
	// addressed is a space group written as the address of a page about it.
	// joined is a name run on to the one before it.
	joined    = regexp.MustCompile(`,([A-Z][a-z])`)
	addressed = regexp.MustCompile(`#[A-Za-z]`)
	// barred is a figure under a bar.
	barred = regexp.MustCompile(`<[uU] [^<>]*>(\d)</[uU]>`)
)

// measuredIn are the fields that hold a figure: their kind, the unit of one that
// names none and those it may be in.
var measuredIn = []struct {
	key    string
	of     facts.Kind
	usual  string
	wanted []string
}{
	{"MolarMass", facts.MolarMass, "g/mol", []string{"g/mol"}},
	{"molweight", facts.MolarMass, "g/mol", []string{"g/mol"}},
	{"Density", facts.Density, "", []string{"kg/m³"}},
	{"density", facts.Density, "", []string{"kg/m³"}},
	{"BandGap", facts.Gap, "", []string{"eV"}},
	{"ElectronMobility", facts.Mobility, "", []string{"cm²/(V·s)"}},
	{"HoleMobility", facts.HoleMobility, "", []string{"cm²/(V·s)"}},
	{"ThermalConductivity", facts.Conductivity, "", []string{"W/(m·K)"}},
	{"MagSus", facts.Susceptibility, "", []string{"cm³/mol"}},
	{"HeatCapacity", facts.HeatCapacity, "", []string{"J/(mol·K)", "J/(g·K)", "J/(kg·K)"}},
	{"Entropy", facts.Entropy, "", []string{"J/(mol·K)"}},
	{"DeltaHf", facts.Formation, "", []string{"kJ/mol"}},
	{"DeltaHform", facts.Formation, "", []string{"kJ/mol"}},
	{"DeltaGf", facts.FreeEnergy, "", []string{"kJ/mol"}},
	{"DeltaGfree", facts.FreeEnergy, "", []string{"kJ/mol"}},
	{"DeltaHfus", facts.Fusion, "", []string{"kJ/mol"}},
	{"Dielectric", facts.Dielectric, "", nil},
	{"UnitCellFormulas", facts.CellFormulas, "", nil},
	{"mohs", facts.Hardness, "", nil},
	{"gravity", facts.Density, "", nil},
	{"LattConst_a", facts.Edge, "", []string{"pm"}},
	{"LattConst_b", facts.Edge, "", []string{"pm"}},
	{"LattConst_c", facts.Edge, "", []string{"pm"}},
	{"LattConst_alpha", facts.Angle, "°", []string{"°"}},
	{"LattConst_beta", facts.Angle, "°", []string{"°"}},
	{"LattConst_gamma", facts.Angle, "°", []string{"°"}},
}

// wordsIn are the fields that hold words.
var wordsIn = []struct {
	key string
	of  facts.Kind
}{
	{"CrystalStruct", facts.Built}, {"system", facts.Built}, {"SpaceGroup", facts.SpaceGroup}, {"symmetry", facts.SpaceGroup}, {"Coordination", facts.Neighbours},
	{"habit", facts.Habit}, {"Appearance", facts.Looks}, {"color", facts.Looks}, {"luster", facts.Lustre}, {"diaphaneity", facts.Clarity}, {"streak", facts.Streak},
	{"cleavage", facts.Cleaves}, {"fracture", facts.Breaks}, {"Solubility", facts.Dissolves}, {"solubility", facts.Dissolves}, {"CASNo", facts.Number}, {"OtherNames", facts.AlsoCalled},
}

var (
	cellEdge = regexp.MustCompile(`\b([abc]) ?= ?([\d.]+)(?:\((\d+)\))? ?(Å|nm|pm)`)
	cellTurn = regexp.MustCompile(`([αβγ]) ?= ?([\d.]+)(?:\((\d+)\))? ?°`)
	cellHas  = regexp.MustCompile(`Z ?= ?(\d+)`)
	inwards  = regexp.MustCompile(` {2,}`)
	// ways are the directions of light a box names a figure for.
	ways = strings.NewReplacer("nω", "the ordinary ray", "nₒ", "the ordinary ray", "no", "the ordinary ray", "nε", "the extraordinary ray", "nₑ", "the extraordinary ray", "ne", "the extraordinary ray",
		"nα", "the least of three", "nβ", "the middle of three", "nγ", "the greatest of three", "nₐ", "the least of three", "n₁", "one way", "n₂", "another way", "n₃", "a third way",
		"nD", "", "n", "")
	indexes = regexp.MustCompile(`(?:(n[^\d=\s(]{0,2}(?:₁|₂|₃)?|[ωε]) ?= ?)?(~)?(\d\.\d+)(?: ?(\x{2013}|-|to) ?(\d\.\d+))?([^\n;,]*)`)
)

const (
	onMohs    = "on Mohs' scale"
	byGravity = "by its specific gravity"
	ofWater   = 3 // powers of ten in the kilograms of a cubic metre of water
)

// boxed are the figures of a box; what it holds that is no figure the atlas knows is
// told, so that nothing is passed over unseen.
func boxed(b map[string]string) (out []facts.Fact, passed error) {
	pass := func(key string, err error) {
		if err != nil {
			passed = errors.Join(passed, fmt.Errorf("%s: %w", key, err))
		}
	}
	for _, w := range wordsIn {
		text := spaced(b[w.key])
		if w.of == facts.SpaceGroup {
			text = strings.ReplaceAll(barred.ReplaceAllString(text, "$1\u0305"), "#", "No. ")
			if addressed.MatchString(b[w.key]) {
				text = ""
			}
		}
		if w.of == facts.Neighbours {
			text = charge.ReplaceAllStringFunc(text, func(m string) string {
				p := charge.FindStringSubmatch(m)
				if p[2] != "" { // its own brackets, not those round the ion
					p[5] = ""
				}
				return p[1] + figures.Raise(figures.Lowered(p[3])) + strings.NewReplacer("+", "⁺", "-", "⁻", figures.Minus, "⁻").Replace(p[4]) + p[5] + p[6]
			})
		}
		if w.of != facts.AlsoCalled && w.of != facts.SpaceGroup {
			text = common.ReplaceAllStringFunc(text, strings.ToLower)
		}
		text = joined.ReplaceAllString(text, ", $1")
		if slices.Contains([]string{"see text", "n/a", "none"}, text) {
			text = ""
		}
		if text != "" {
			out = append(out, facts.Fact{Of: w.of, Value: text})
		}
		if w.of == facts.SpaceGroup && b["unit cell"] != "" && w.key == "symmetry" {
			out = append(out, cell(b["unit cell"])...)
		}
	}
	for _, m := range measuredIn {
		for _, line := range parts(b[m.key]) {
			f, err := read(m.of, line, m.usual, m.wanted...)
			if err != nil {
				pass(m.key, err)
				continue
			}
			switch {
			case m.key == "gravity":
				d, fault := scaled(f.Value, ofWater)
				pass(m.key, fault)
				f.Value, f.Unit, f.Note = d, "kg/m³", remarksOf(byGravity, f.Note)
			case m.key == "mohs":
				f.Unit = onMohs
			case strings.HasPrefix(m.key, "LattConst_"):
				_, letter, _ := strings.Cut(m.key, "_")
				f.Note = remarksOf(cmp.Or(greek[letter], letter), f.Note)
			}
			out = append(out, f)
		}
	}
	for _, t := range []struct {
		key string
		of  facts.Kind
	}{{"MeltingPt", facts.Melting}, {"BoilingPt", facts.Boiling}} {
		out = append(out, turning(b, t.key, t.of, pass)...)
	}
	for _, line := range parts(cmp.Or(b["melt"])) {
		f, err := read(facts.Melting, line, "", "°C", "K")
		pass("melt", err)
		if err == nil {
			out = append(out, f)
		}
	}
	for _, key := range []string{"RefractIndex", "refractive"} {
		found := indexes.FindAllStringSubmatch(index.ReplaceAllString(b[key], "\n$1"), -1)
		for _, m := range found {
			if m[3][0] == '0' { // how far apart two of them are
				continue
			}
			f := facts.Fact{Of: facts.Refraction, Value: strings.Replace(m[2], "~", "about ", 1) + m[3], Note: remarksOf(ways.Replace(m[1]), m[6])}
			if m[5] != "" {
				f.Value += upTo + m[5]
			}
			out = append(out, f)
		}
		if b[key] != "" && len(found) == 0 {
			f, err := read(facts.Refraction, b[key], "")
			if pass(key, err); err == nil {
				out = append(out, f)
			}
		}
	}
	return out, passed
}

var greek = map[string]string{"alpha": "α", "beta": "β", "gamma": "γ"}

// apart splits what a line has side by side: a semicolon outside brackets and a
// figure after the remark on another.
func apart(text string) string {
	deep := 0
	text = strings.Map(func(r rune) rune {
		switch {
		case r == '(':
			deep++
		case r == ')':
			deep--
		case r == ';' && deep <= 0:
			return '\n'
		}
		return r
	}, text)
	return beside.ReplaceAllString(another.ReplaceAllString(text, "\n$1"), ")\n$1")
}

// parts are the figures of a field, each on a line of its own.
func parts(text string) (out []string) {
	for _, l := range strings.Split(apart(text), "\n") {
		if l = strings.Trim(l, " ,."); l != "" {
			out = append(out, l)
		}
	}
	return out
}

// scaled is a value of digits, with a range or a mark, by a power of ten.
func scaled(value string, by int) (string, error) {
	var faults error
	return digits.ReplaceAllStringFunc(value, func(n string) string {
		d, err := figures.Parse(strings.ReplaceAll(n, ",", ""))
		faults = errors.Join(faults, err)
		return d.Shift(by).String()
	}), faults
}

// cell reads the edges, the angles and the formulas of a mineral's cell.
func cell(text string) (out []facts.Fact) {
	add := func(of facts.Kind, unit, name, value, off string, shift int) {
		d, _ := figures.Parse(value) // digits and a point, as the patterns have them
		f := facts.Fact{Of: of, Value: d.Shift(shift).String(), Unit: unit, Note: name}
		if off != "" {
			by, _ := figures.Parse(off)
			by.Places = d.Places
			f.Value += offBy + by.Shift(shift).String()
		}
		out = append(out, f)
	}
	for _, m := range cellEdge.FindAllStringSubmatch(text, -1) {
		u, _ := unitOf(m[4])
		add(facts.Edge, u.shown, m[1], m[2], m[3], u.shift)
	}
	for _, m := range cellTurn.FindAllStringSubmatch(text, -1) {
		add(facts.Angle, "°", m[1], m[2], m[3], 0)
	}
	if m := cellHas.FindStringSubmatch(text); m != nil {
		out = append(out, facts.Fact{Of: facts.CellFormulas, Value: m[1]})
	}
	return out
}

// turning is where a material melts or boils, breaks up or turns to gas, by what
// its box says beside the figure.
func turning(b map[string]string, key string, of facts.Kind, pass func(string, error)) (out []facts.Fact) {
	remark := b[key+"_notes"]
	field, text, usual := key+"C", b[key+"C"], "°C"
	if text == "" {
		field, text, usual = key+"K", b[key+"K"], "K"
	}
	if text == "" {
		field, text, usual = key, b[key], ""
	}
	for i, line := range parts(text) {
		if low := strings.ToLower(line); strings.HasPrefix(low, "decompos") || strings.HasPrefix(low, "sublim") {
			out = append(out, facts.Fact{Of: of, Value: low})
			continue
		}
		f, err := read(of, line, usual, "°C", "K")
		if err != nil {
			pass(field, err)
			continue
		}
		if i == 0 {
			f.Note = remarksOf(f.Note, strings.ReplaceAll(remark, "\n", ", "))
		}
		low := strings.ToLower(f.Note)
		if m := breaksAt.FindStringSubmatch(low); m != nil { // a figure of its own, past this one
			out = append(out, facts.Fact{Of: facts.BreaksUp, Value: m[1], Unit: strings.ToUpper(m[2])})
			f.Note = strings.TrimPrefix(f.Note[len(m[0]):], ", ")
			low = strings.ToLower(f.Note)
		}
		for _, end := range []struct {
			says string
			of   facts.Kind
		}{{"decompos", facts.BreaksUp}, {"sublim", facts.Sublimes}} {
			if strings.HasPrefix(low, end.says) {
				f.Of = end.of
				_, f.Note, _ = strings.Cut(f.Note, ", ")
			}
		}
		for _, one := range split(f) {
			if of == facts.Boiling && one.Of == facts.BreaksUp {
				one.Note = remarksOf(one.Note, "rather than boil")
			}
			out = append(out, one)
		}
	}
	return out
}

// degrees is a temperature among the remarks of another.
var degrees = regexp.MustCompile(`^(\d[\d,]*(?:\.\d+)?) (°C|K)$`)

// breaksAt is a remark that says where else a material breaks up.
var breaksAt = regexp.MustCompile(`^decomposes at (\d[\d,]*(?:\.\d+)?) (°c|k)`)

// split takes the temperatures in a remark for figures of their own, as a box has
// them that gives one to each form.
func split(f facts.Fact) []facts.Fact {
	all := strings.Split(f.Note, ", ")
	f.Note = ""
	out := []facts.Fact{f}
	for _, a := range all {
		if m := degrees.FindStringSubmatch(a); m != nil {
			out = append(out, facts.Fact{Of: f.Of, Value: m[1], Unit: m[2]})
			continue
		}
		last := &out[len(out)-1]
		if a == "decomposes" {
			last.Of = facts.BreaksUp
			continue
		}
		last.Note = strings.TrimPrefix(last.Note+", "+a, ", ")
	}
	return out
}

// spaced is the words of a field on one line.
func spaced(text string) string {
	text = strings.ReplaceAll(british.Replace(leftLink.ReplaceAllString(text, "")), "\n", ", ")
	text = dashed.ReplaceAllString(text, ", $1")
	text = strings.ReplaceAll(between.ReplaceAllString(text, "$1"+upTo+"$2"), "\u2013", figures.Minus)
	text = strings.NewReplacer(" ,", ",", ",,", ",", ", ,", ",", "( ", "(", " )", ")").Replace(inwards.ReplaceAllString(text, " "))
	return strings.Trim(text, " ,;.")
}
