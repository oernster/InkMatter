package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Scaled is a page of bars on a scale: its title, how many rows go between its top
// and its foot, the names' column with where the formulas start, how far across the
// bars go and where the values end. Under is whether a row has a second line for the
// formula and what else there is; where it has none, FormulaX is 0 for no formula.
type Scaled struct {
	Title       atlas.Column
	Rows        int
	Top, Bottom int
	Name        atlas.Column
	FormulaX    int
	From, To    int
	End         int
	Under       bool
}

// Step is how tall a row is.
func (s Scaled) Step() float64 { return float64(s.Bottom-s.Top) / float64(s.Rows) }

// Row is where row i answers a tap.
func (s Scaled) Row(i int) image.Rectangle {
	at := func(i int) int { return s.Top + int(s.Step()*float64(i)) }
	return image.Rect(s.Name.X, at(i), s.End, at(i+1))
}

// listTitleY is where the titles of these lists stand.
const listTitleY = 194
