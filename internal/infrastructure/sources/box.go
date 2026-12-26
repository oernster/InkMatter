package sources

import (
	"cmp"
	"regexp"
	"strings"

	"inkmatter/internal/domain/figures"
)

// lowerDigits are figures that stand under the line.
var lowerDigits = strings.NewReplacer("0", "₀", "1", "₁", "2", "₂", "3", "₃", "4", "₄", "5", "₅", "6", "₆", "7", "₇", "8", "₈", "9", "₉")

var (
	lowered = regexp.MustCompile(`<sub>([^<]*)</sub>`)
	counted = regexp.MustCompile(`([A-Za-z)\]])(\d+)`)
	// raised is a charge or a number of one written over the line.
	raised = regexp.MustCompile(`<sup>([IVX]+)</sup>`)
	// pointed is how far off a figure may be, with no nought ahead of its point.
	pointed = regexp.MustCompile(`± ?\.(\d)`)
	// lineEnd is a line ended in a way of its own.
	lineEnd = regexp.MustCompile(`(?i)\{\{(?:br|break)\}\}|</?p>|<br[^<>]*>`)
	// calculated marks a figure that rests on a calculation, by the source it names.
	calculated = regexp.MustCompile(`(?i)<ref[^<>]*(?:mat(?:erials? ?)?project)[^<>]*/>|<ref[^<>]*>[^<]*(?i:materials ?project)[^<]*</ref>`)
	list       = regexp.MustCompile(`(?m)^[*:] *`)
)

// chemical writes what a template of a formula is given.
func chemical(given []string) string {
	return counted.ReplaceAllStringFunc(strings.Join(given, ""), func(m string) string { return m[:1] + lowerDigits.Replace(m[1:]) })
}

// braced puts brackets in place of the braces a mineral's faces are written in,
// which would end a template.
func braced(s string) string {
	const open, shut = "\x01", "\x02"
	return strings.NewReplacer(open, "{{", shut, "}}").Replace(strings.NewReplacer("{", "[", "}", "]").Replace(strings.NewReplacer("{{", open, "}}", shut).Replace(s)))
}

// inBox is what a template in a material's box writes.
func inBox(name string, given []string) string {
	if len(given) == 0 {
		given = []string{""}
	}
	switch strings.ToLower(name) {
	case "chem2", "chem", "chemical formula":
		return chemical(given)
	case "overline", "overbar":
		return given[0] + "\u0305"
	case "sm", "smallcaps":
		return strings.ToUpper(given[0])
	case "frac":
		if len(given) > 2 && given[1] == "1" && given[2] == "2" {
			return given[0] + ".5"
		}
	case "nbsp", "thinsp":
		return " "
	case "minus", "snd":
		return figures.Minus
	case "cvt", "convert":
		if unit := 1; len(given) > unit {
			if given[unit] == "+/-" && len(given) > unit+2 {
				return given[0] + offBy + given[unit+1] + " " + given[unit+2]
			}
			if given[unit] == "-" || given[unit] == "to" || given[unit] == "\u2013" {
				return given[0] + "\u2013" + given[unit+1] + " " + given[unit+2]
			}
			return given[0] + " " + cmp.Or(map[string]string{"C": "°C"}[given[unit]], given[unit])
		}
	case "val":
		if len(given) > 2 && given[1] == "-" {
			return given[0] + "\u2013" + given[2]
		}
		out := written("val", given)
		if of := strings.Split(out, "±"); len(of) > 1 && len(given) > 2 && !strings.Contains(given[2], "=") {
			out = of[0] + " (+" + given[1] + figures.Minus + given[2] + ")" // farther off one way than the other
		}
		for _, g := range given {
			if of, is := strings.CutPrefix(strings.TrimSpace(g), "u="); is {
				out += " " + strings.ReplaceAll(of, ".", "·")
			}
		}
		return out
	case "ubl", "unbulleted list", "plainlist", "flatlist":
		return strings.Join(given, "\n")
	case "sub":
		return lowerDigits.Replace(given[0])
	}
	return written(name, given)
}

// boxOf is what the first box of a material's article is given, by name.
func boxOf(wikitext string) map[string]string {
	return boxNamed(wikitext, func(name string) bool { return strings.HasPrefix(name, "chembox") || name == "infobox mineral" })
}

// boxNamed is what the boxes with some names in lower case are given.
func boxNamed(wikitext string, wanted func(name string) bool) map[string]string {
	out := map[string]string{}
	wikitext = lineEnd.ReplaceAllString(calculated.ReplaceAllString(braced(comments.ReplaceAllString(wikitext, "")), " (calculated)"), "\n")
	wikitext = pointed.ReplaceAllString(wikitext, "± 0.$1")
	wikitext = raised.ReplaceAllString(wikitext, " $1")
	wikitext = lowered.ReplaceAllStringFunc(wikitext, func(m string) string { return lowerDigits.Replace(lowered.FindStringSubmatch(m)[1]) })
	plain(wikitext, func(name string, given []string) string {
		if !wanted(strings.ToLower(name)) {
			return inBox(name, given)
		}
		for _, g := range given {
			key, value, _ := strings.Cut(g, "=")
			key, value = strings.TrimSpace(key), strings.TrimSpace(list.ReplaceAllString(value, ""))
			if _, has := out[key]; !has && value != "" {
				out[key] = value
			}
		}
		return ""
	})
	return out
}
