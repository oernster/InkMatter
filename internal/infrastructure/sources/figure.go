package sources

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"remarkablepro-common/domain/figures"
	"remarkablepro-common/infrastructure/wikibox"

	"inkmatter/internal/domain/elements"
)

// number is a figure as a box writes it, with what may stand round it: the form it
// is of, a mark, how far off it may be, the other end of a range, a power of ten
// and a remark.
var number = regexp.MustCompile(`^(?:([^:]*[^\d:\s.][^:]*): ?)?` +
	`(~|∼|≈|>|est\. )? ?` +
	`([−-]?\d[\d, ]*(?:\.[\d ]+)?)` +
	`(?:\((\d+)\))?` +
	`(?: ?± ?([\d.]+))?` +
	`(?: ?[\x{2013}-] ?([\d.,]+))?` +
	`(?: ?×10([⁻⁰¹²³⁴⁵⁶⁷⁸⁹]+))?` +
	` ?(?:g/cm³|pm|K)?` +
	`(?: ?\(([^()]*)\))?(.*)$`)

// The parts of number.
const (
	formPart = iota + 1
	markPart
	figurePart
	lastPart
	offPart
	upperPart
	powerPart
	remarkPart
	restPart
)

// marks are the signs before a figure in words.
var marks = map[string]string{"~": "about", "∼": "about", "≈": "about", ">": "more than"}

// doubts are what a source says of a figure it is not sure of, by the words it
// says it in.
var doubts = []struct{ words, said string }{
	{"all but first", ""}, {"extrapolated", "extrapolated"}, {"predicted", "predicted"}, {"calculated", "calculated"}, {"calc.", "calculated"},
	{"estimat", "estimated"}, {"est.", "estimated"}, {"disputed", "disputed"}, {"?", "in doubt"},
}

func doubt(of string) string {
	for _, d := range doubts {
		if strings.Contains(of, d.words) {
			return d.said
		}
	}
	return ""
}

// inState is the oxidation state an electronegativity is of.
const inState = "in +"

// figure reads a figure with a remark on it and makes it so many powers of ten
// larger, which adds no digit. Of several forms it takes the first. No figure is
// a Value not known.
func figure(text, remark string, shift int) (elements.Value, error) {
	text, _, _ = strings.Cut(strings.TrimSpace(text), "\n")
	if text == "" || text == "no data" {
		return elements.Value{}, nil
	}
	m := number.FindStringSubmatch(text)
	if m == nil {
		return elements.Value{}, fmt.Errorf("%w: %q is no figure", ErrSource, text)
	}
	if m[powerPart] != "" {
		power, err := strconv.Atoi(strings.Replace(figures.Lowered(m[powerPart]), figures.Minus, "-", 1))
		if err != nil {
			return elements.Value{}, fmt.Errorf("%w: %q", ErrSource, text)
		}
		shift += power
	}
	var fault error
	read := func(s string) figures.Decimal {
		d, err := figures.Parse(s)
		if err != nil {
			fault = fmt.Errorf("%w: %q in %q", ErrSource, s, text)
		}
		return d.Shift(shift)
	}
	d := read(m[figurePart])
	v := elements.Value{Text: d.String(), Low: d.Float(), Mark: marks[m[markPart]], Form: form(m[formPart]), Said: doubt(remark + m[markPart] + m[remarkPart])}
	switch {
	case m[lastPart] != "":
		off := read(m[lastPart])
		off.Places = d.Places
		v.Text += wikibox.OffBy + off.String()
	case m[offPart] != "":
		v.Text += wikibox.OffBy + read(m[offPart]).String()
	case m[upperPart] != "":
		v.Text += wikibox.UpTo + read(m[upperPart]).String()
	}
	switch {
	case strings.HasPrefix(m[remarkPart], inState):
		v.Form = m[remarkPart] + " state"
	case m[restPart] != "" || m[remarkPart] != "" && doubt(m[remarkPart]) == "":
		return v, fmt.Errorf("%w: %q after a figure in %q", ErrSource, m[remarkPart]+m[restPart], text)
	}
	return v, fault
}

var formWords = strings.NewReplacer("gray", "grey", "Low", "low")

// form is the form a figure is of, spelt as the atlas spells: a second name for it
// in brackets is left out, as is a formula before a comma.
func form(s string) string {
	s, _, _ = strings.Cut(s, " (")
	if _, after, two := strings.Cut(s, ", "); two {
		s = after
	}
	return formWords.Replace(strings.TrimSpace(s))
}

// year reads when an element was discovered: a year, before the common era below
// nothing. The words stay as they are written.
func year(text string) (elements.Value, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return elements.Value{}, nil
	}
	m := years.FindStringSubmatch(text)
	if m == nil {
		return elements.Value{}, fmt.Errorf("%w: %q is no year", ErrSource, text)
	}
	n, err := strconv.Atoi(m[1] + m[2])
	if m[2] != "" {
		n *= century
	}
	if m[3] != "" {
		n = -n
	}
	return elements.Value{Text: strings.ReplaceAll(text, "\u2013", wikibox.UpTo), Low: float64(n)}, err
}

const century = 100

var years = regexp.MustCompile(`(?:(\d{3,4})|(\d{2})th century)(?: (BCE?))?`)
