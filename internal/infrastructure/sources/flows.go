package sources

import (
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"strings"

	"inkmatter/internal/domain/fluids"
	"inkmatter/internal/domain/formula"
)

// Formulas are the equations of flow that CoolProp has in its program and its files
// only name, by those names (flows.json). A line `use X` stands for the lines of X.
type Formulas map[string]struct {
	Text    []string
	Numbers map[string]float64
	Lists   map[string][]float64
}

// oneOf is an equation of flow in a file, the first where it has several.
type oneOf map[string]json.RawMessage

func (o *oneOf) UnmarshalJSON(b []byte) error {
	var all []map[string]json.RawMessage
	if b[0] != '[' {
		b = []byte("[" + string(b) + "]")
	}
	if err := json.Unmarshal(b, &all); err != nil {
		return err
	}
	if len(all) > 0 {
		*o = all[0]
	}
	return nil
}

func word(raw json.RawMessage) (s string) {
	_ = json.Unmarshal(raw, &s) // one that is no word is none
	return s
}

// flowParts are the parts an equation of flow may have, a thin gas's first.
var flowParts = []string{"dilute", "initial_density", "higher_order", "residual", "critical"}

// cited finds a paper's first author and its year in the name CoolProp gives it.
var cited = regexp.MustCompile(`^([^-]+)-[^,]*?(\d{4})`)

// read is an equation of a kind, viscosity or conductivity; it has no parts where
// the file has none.
func (o oneOf) read(kind string, at fluids.Reduce, written Formulas) (out fluids.Flow, err error) {
	if o == nil {
		return out, nil
	}
	paper := cited.FindStringSubmatch(word(o["BibTeX"]))
	if paper == nil {
		return out, fmt.Errorf("%w: %s by no paper", ErrFluid, kind)
	}
	out.Paper = paper[1] + ", " + paper[2]
	if whole := word(o["hardcoded"]); whole != "" {
		f, err := written.formula(kind+" "+whole, formula.Formula{})
		out.Parts = []formula.Formula{f}
		return out, err
	}
	for _, name := range flowParts {
		raw, ok := o[name]
		if !ok {
			continue
		}
		var part oneOf
		if err := json.Unmarshal(raw, &part); err != nil {
			return out, err
		}
		f, err := part.formula(kind+" "+name, o, at, written)
		if err != nil {
			return out, err
		}
		out.Parts = append(out.Parts, f)
	}
	return out, nil
}

// formula is a part of an equation. Its numbers are its own, those of its whole
// or those the form it names has of itself.
func (o oneOf) formula(of string, whole oneOf, at fluids.Reduce, written Formulas) (f formula.Formula, err error) {
	if own := word(o["hardcoded"]); own != "" {
		return written.formula(of+" "+own, f)
	}
	kind := word(o["type"])
	if kind == "expression" {
		f.Text = word(o["formula"])
		if raw, ok := o["constants"]; ok {
			err = json.Unmarshal(raw, &f.Numbers)
		}
		if raw, ok := o["arrays"]; ok && err == nil {
			err = json.Unmarshal(raw, &f.Lists)
		}
		return f, err
	}
	const start = 1.5 // of the reducing temperature, where nothing else is said
	f.Numbers, f.Lists = map[string]float64{"T_ref": start * at.T}, map[string][]float64{}
	for _, from := range []oneOf{whole, o} {
		for name, raw := range from {
			var one float64
			var list []float64
			if json.Unmarshal(raw, &one) == nil {
				f.Numbers[name] = one
			} else if json.Unmarshal(raw, &list) == nil {
				f.Lists[name] = list
			}
		}
	}
	f, err = written.formula(kind, f)
	if !strings.Contains(f.Text, "T_ref") {
		delete(f.Numbers, "T_ref")
	}
	return f, err
}

// formula is a written one with the numbers of a file beside its own.
func (w Formulas) formula(name string, with formula.Formula) (formula.Formula, error) {
	lines, err := w.lines(name)
	with.Text = strings.Join(lines, "\n")
	of := w[name]
	numbers := maps.Clone(of.Numbers)
	if numbers == nil {
		numbers = with.Numbers
	} else {
		maps.Copy(numbers, with.Numbers)
	}
	with.Numbers = numbers
	if with.Lists == nil {
		with.Lists = of.Lists
	}
	return with, err
}

func (w Formulas) lines(name string) (out []string, err error) {
	of, ok := w[name]
	if !ok {
		return nil, fmt.Errorf("%w: no formula for %s", ErrFluid, name)
	}
	for _, l := range of.Text {
		used, ok := strings.CutPrefix(l, "use ")
		if !ok {
			out = append(out, l)
			continue
		}
		more, err := w.lines(used)
		if err != nil {
			return nil, err
		}
		out = append(out, more...)
	}
	return out, nil
}

// flowing works a substance's equations of flow out once, so that one that cannot be
// read never leaves here.
func flowing(s *fluids.Substance) error {
	const warm, thin = 1.2, .5 // of the critical point: a gas under every equation
	t := s.Critical.T * warm
	_, err := s.Flows(t, s.ByPressure(t, s.Critical.P*thin).Of[0])
	return err
}
