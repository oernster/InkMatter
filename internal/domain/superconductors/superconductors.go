// Package superconductors holds the materials that lose all their electrical
// resistance in the cold: a list of them with the temperature each does so at and
// the reports of a published table.
package superconductors

import (
	"cmp"
	"slices"

	"remarkablepro-common/domain/figures"

	"remarkablepro-common/domain/passage"
)

// Family is a sort of superconductor. The packed file holds its number.
type Family int

const (
	Cuprate Family = iota // layers of copper and oxygen
	Iron                  // layers of iron with arsenic, selenium or the like
	Hydride               // hydrogen squeezed into a metal
	Other
	Families
)

// Report is one line of the table: the temperature in kelvin at which a sample's
// resistance goes, with the year it was reported, 0 where the table has none.
type Report struct {
	Year   int
	Kelvin figures.Decimal
}

// One is a superconductor of the list. Low and High are the temperature in kelvin
// its source gives, the same where it is no range.
type One struct {
	Key, Name, Formula string
	Family             Family
	Low, High          figures.Decimal
	// Pressure is as its source has it, empty where it gives none.
	Pressure string
	// Retracted is the year of a claim since withdrawn; 0 for any other.
	Retracted int
	// Reports are the table's of this formula, the coldest first; Loose says what
	// of the formula may differ among them.
	Reports []Report
	Loose   string
	// Fields are what the table gives for the magnetic field it bears at 0 K, in
	// tesla, the weakest first.
	Fields []figures.Decimal
	Built  string // how its atoms are arranged, as the table names it most often
	// Element or Material is the one held elsewhere whose words are used here.
	Element, Material string
	Words             passage.Passage
}

// Year is what the table reports of a family in a year, in kelvin.
type Year struct {
	Year   int
	Family Family
	Kelvin []float64
}

// Atlas is every superconductor with every report of the table. Zero is how many
// of its lines give 0 K and Undated how many have no year; neither are among Years.
type Atlas struct {
	All           []One
	Years         []Year
	Zero, Undated int
}

// middle is the one in the middle of some in order, the lower of two; false where
// there are none.
func middle[T any](of []T) (m T, ok bool) {
	if len(of) == 0 {
		return m, false
	}
	return of[(len(of)-1)/2], true
}

// Middle is the report in the middle when they stand by temperature.
func (o *One) Middle() (Report, bool) { return middle(o.Reports) }

// First is the year of the earliest report with one; 0 where none has.
func (o *One) First() (year int) {
	for _, r := range o.Reports {
		if r.Year > 0 && (year == 0 || r.Year < year) {
			year = r.Year
		}
	}
	return year
}

// AtZero is the field it bears at 0 K, the middle one of those given.
func (o *One) AtZero() (figures.Decimal, bool) { return middle(o.Fields) }

// Bears is the field in tesla it bears at so many kelvin, worked out: the field at
// 0 K falls with the square of the temperature to nothing where resistance returns.
func (o *One) Bears(kelvin float64) float64 {
	field, _ := o.AtZero()
	ends, ok := o.Middle()
	if !ok || kelvin >= ends.Kelvin.Float() {
		return 0
	}
	part := kelvin / ends.Kelvin.Float()
	return field.Float() * (1 - part*part)
}

// Order are the places of those that keep, the warmest first; a range goes by its
// upper end.
func (a Atlas) Order(keep func(*One) bool) (out []int) {
	for i := range a.All {
		if keep(&a.All[i]) {
			out = append(out, i)
		}
	}
	slices.SortStableFunc(out, func(i, j int) int { return cmp.Compare(a.All[j].High.Float(), a.All[i].High.Float()) })
	return out
}

// Top is the highest temperature of a family that is demonstrated.
func (a Atlas) Top(f Family) (kelvin float64) {
	for i := range a.All {
		if o := &a.All[i]; o.Family == f && o.Retracted == 0 {
			kelvin = max(kelvin, o.High.Float())
		}
	}
	return kelvin
}

// Dot is a report among the years.
type Dot struct {
	Year   int
	Family Family
	Kelvin float64
}

// Dots are the reports from a year on. Those over their family's top are left out:
// Over is how many, Before how many are from before that year.
func (a Atlas) Dots(from int) (dots []Dot, over, before int) {
	var tops [Families]float64
	for f := range Families {
		tops[f] = a.Top(f)
	}
	for _, y := range a.Years {
		for _, k := range y.Kelvin {
			switch {
			case k > tops[y.Family]:
				over++
			case y.Year < from:
				before++
			default:
				dots = append(dots, Dot{y.Year, y.Family, k})
			}
		}
	}
	return dots, over, before
}

// Many is how many reports there are among the years.
func (a Atlas) Many() (n int) {
	for _, y := range a.Years {
		n += len(y.Kelvin)
	}
	return n
}
