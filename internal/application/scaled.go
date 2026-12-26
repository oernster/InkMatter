package application

import (
	"remarkablepro-common/domain/figures"
)

// Tick is a place along a scale, from 0 to 1, with what stands at it.
type Tick struct {
	At    float64
	Label string
}

// ScaledRow is a bar of a list on a scale: solid to Low and dashed on to High, both
// from 0 to 1. At is what a tap opens, NoRow for nothing; Of is which of the keys it
// has the colour and the letter of.
type ScaledRow struct {
	At            int
	Name, Formula string
	Aside         string // a condition, beside the bar
	Low, High     float64
	Of            int
	Value         string
	Standing      string // said beside the value, if anything
	Withdrawn     bool   // a claim, drawn as an outline in dashes
}

// NoRow is no row of a list.
const NoRow = -1

// ScaledPage is a list of bars on a scale (FR-120, FR-170, FR-171). Marks stand
// across every bar. Last is the place among Rows of the one last looked at, NoRow for
// none.
type ScaledPage struct {
	Title string
	Keys  []ScaleKey
	Ticks []Tick
	Marks []Tick
	Rows  []ScaledRow
	Last  int
}

// ScaleKey is a colour's meaning with the letter that says it without the colour, none
// where the rows say it in words.
type ScaleKey struct{ Letter, Name string }

// spanned is a figure or a range with its unit, each end written by say.
func spanned(low, high figures.Decimal, unit string, say func(figures.Decimal) string) string {
	if low == high {
		return say(low) + unit
	}
	return say(low) + " to " + say(high) + unit
}

// inDecimal is a number as its source has it.
func inDecimal(d figures.Decimal) string { return d.String() }

// wholePowers are the powers of ten between which a number is written out.
const (
	leastWritten = -2
	mostWritten  = 3
)

// inPowers is a number written out where it is neither tiny nor huge, else with a
// power of ten.
func inPowers(d figures.Decimal) string {
	power := d.Power()
	if power >= leastWritten && power <= mostWritten {
		return d.String()
	}
	if d.Digits == 1 {
		return tenTo(power)[len(" × "):]
	}
	return figures.Decimal{Digits: d.Digits, Places: d.Count() - 1}.String() + tenTo(power)
}
