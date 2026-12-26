package application

import (
	"fmt"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/figures"

	"inkmatter/internal/domain/nuclides"
)

// Units as they are written, whole and in short.
var units = [nuclides.Units]struct{ long, short string }{
	nuclides.Years: {"years", "y"}, nuclides.Days: {"days", "d"}, nuclides.Hours: {"hours", "h"}, nuclides.Minutes: {"minutes", "min"},
	nuclides.Seconds: {"seconds", "s"}, nuclides.Milliseconds: {"ms", "ms"}, nuclides.Microseconds: {"µs", "µs"}, nuclides.Nanoseconds: {"ns", "ns"},
	nuclides.Picoseconds: {"ps", "ps"}, nuclides.Attoseconds: {"as", "as"}, nuclides.MeV: {"MeV", "MeV"}, nuclides.KeV: {"keV", "keV"}, nuclides.EV: {"eV", "eV"},
}

// Powers of ten a long time is written by.
const (
	thousands = 3
	millions  = 6
	billions  = 9
	trillions = 12
)

// before is what a mark says ahead of a half-life (FR-044), whole and in short.
var before = [nuclides.Marks]struct{ long, short string }{
	nuclides.MoreThan: {"more than ", ">"}, nuclides.LessThan: {"less than ", "<"}, nuclides.AtLeast: {"at least ", "≥"}, nuclides.About: {"about ", "~"},
}

// tenTo is a power of ten as it follows a figure.
func tenTo(p int) string { return " × 10" + figures.Raise(fmt.Sprint(p)) }

// scaled is a time by the word its size is said with: a long one in years or one
// given in seconds that is far shorter.
func scaled(d figures.Decimal, u nuclides.Unit) (shift int, word string) {
	switch p := d.Power(); {
	case u == nuclides.Seconds && p < -thousands:
		return p, tenTo(p)
	case u != nuclides.Years:
		return 0, ""
	case p >= trillions:
		return p, tenTo(p)
	case p >= billions:
		return billions, " billion"
	case p >= millions:
		return millions, " million"
	}
	return 0, ""
}

// length is a time in its unit: "5,700 years", "4.463 billion years".
func length(d figures.Decimal, u nuclides.Unit) string {
	shift, word := scaled(d, u)
	return d.Shift(-shift).String() + word + " " + unitOf(d, u)
}

func unitOf(d figures.Decimal, u nuclides.Unit) string {
	long := units[u].long
	if d.Float() == 1 && u <= nuclides.Seconds {
		return strings.TrimSuffix(long, "s")
	}
	return long
}

// halfLife is how long a nuclide lasts with how far off that may be; short is the
// same without it and note says where one was not measured as a time.
func halfLife(l nuclides.Life) (whole, short, note string) {
	switch l.Kind {
	case nuclides.Unknown:
		return atlas.NotKnown, atlas.NotKnown, ""
	case nuclides.Stable:
		return "stable", "stable", ""
	case nuclides.ByWidth:
		whole = before[l.Mark].long + worked(l, 1, 1)
		return whole, whole, "worked out from a width of " + l.Of.Of.String() + " " + units[l.Unit].long
	}
	short = before[l.Mark].long + length(l.Of.Of, l.Unit)
	none := figures.Decimal{}
	if l.Of.Up == none && l.Of.Down == none {
		return short, short, ""
	}
	shift, word := scaled(l.Of.Of, l.Unit)
	up, down := l.Of.Up.Shift(-shift).String(), l.Of.Down.Shift(-shift).String()
	off := " ± " + up
	if up != down {
		off = " +" + up + " " + figures.Minus + down
	}
	if word != "" {
		return fmt.Sprintf("%s(%s%s)%s %s", before[l.Mark].long, l.Of.Of.Shift(-shift), off, word, units[l.Unit].long), short, ""
	}
	return before[l.Mark].long + l.Of.Of.String() + off + " " + unitOf(l.Of.Of, l.Unit), short, ""
}

// attosecond is the shortest a time is given in a unit of its own.
var attosecond = nuclides.Attoseconds.Length()

// worked is n over m half-lives as a time, to as many digits as the half-life
// has; two at least, else four half-lives of 3 days would be 10.
func worked(l nuclides.Life, n, m int64) string {
	if l.Kind != nuclides.ByWidth {
		return length(l.Of.Of.Times(n, m), l.Unit)
	}
	lasts := figures.Near(l.Lasts, l.Of.Of.Count()).Times(n, m)
	if v := lasts.Float(); v >= attosecond {
		for u := nuclides.Seconds; ; u++ {
			if v >= u.Length() {
				return figures.Near(v/u.Length(), lasts.Count()).String() + " " + units[u].long
			}
		}
	}
	if lasts.Digits == 0 {
		return "0 " + units[nuclides.Seconds].long
	}
	p := lasts.Power()
	return lasts.Shift(-p).String() + tenTo(p) + " " + units[nuclides.Seconds].long
}

// brief is a half-life for a square of the region, to three digits.
func brief(l nuclides.Life) string {
	const (
		digits       = 3
		inPicosecond = 1e6 // attoseconds
	)
	switch l.Kind {
	case nuclides.Unknown:
		return "?"
	case nuclides.Stable:
		return "stable"
	}
	if l.Lasts < attosecond {
		return "< 1 as"
	}
	if l.Kind == nuclides.ByWidth {
		n, unit := l.Lasts/attosecond, " as"
		if n >= inPicosecond {
			n, unit = n/inPicosecond, " ps"
		}
		return before[l.Mark].short + figures.Near(n, digits).String() + unit
	}
	d, u := l.Of.Of.Round(digits), units[l.Unit].short
	mark := before[l.Mark].short
	if l.Unit == nuclides.Milliseconds && d.Power() >= thousands {
		return mark + d.Shift(-thousands).String() + " " + units[nuclides.Seconds].short
	}
	if l.Unit == nuclides.Milliseconds && d.Power() < 0 {
		return mark + d.Shift(thousands).String() + " " + units[nuclides.Microseconds].short
	}
	if l.Unit == nuclides.Years {
		switch p := d.Power(); {
		case p >= trillions:
			return mark + "10" + figures.Raise(fmt.Sprint(p)) + " y"
		case p >= billions:
			return mark + d.Shift(-billions).String() + " Gy"
		case p >= millions:
			return mark + d.Shift(-millions).String() + " My"
		case p >= millions-1, p >= thousands && mark != "": // too long to write out in a square
			return mark + d.Shift(-thousands).String() + " ky"
		}
	}
	return mark + d.String() + " " + u
}
