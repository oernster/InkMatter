package layout

import (
	"cmp"
	"image"
	"math"
	"slices"

	"inkmatter/internal/domain/elements"
)

// Point is a place on a drawing.
type Point = [2]float64

// Standing is a tower where it stands: its cell's corners on the table.
type Standing struct {
	Place                    int // among those handed over
	left, right, back, front float64
	of                       Isometric
}

// What lies between the towers: how much of a cell is left free at each side and
// how far the two rows beneath stand from the rest, in cells.
const (
	free    = 0.04
	beneath = 0.6
)

// at is the place of a column and row of the table, both in cells, up pixels
// over it.
func (i Isometric) at(column, row, up float64) Point {
	across := math.Cos(math.Pi / 6)
	return Point{i.X + (column-row)*i.Side*across, i.Y + (column+row)*i.Side*i.Slope - up}
}

// Stand places a tower for each element, those further back first, which is the
// order to draw them in.
func (i Isometric) Stand(z []int) []Standing {
	out := make([]Standing, len(z))
	for n, of := range z {
		column, row := elements.Place(of)
		c, r := float64(column-1), float64(row-1)*i.Pitch
		if row > elements.Periods {
			r += beneath
		}
		out[n] = Standing{Place: n, left: c + free, right: c + 1 - free, back: r + free, front: r + 1 - free, of: i}
	}
	slices.SortStableFunc(out, func(a, b Standing) int { return cmp.Or(cmp.Compare(a.back, b.back), cmp.Compare(a.left, b.left)) })
	return out
}

// Left and Right are the tower's two sides that show from low to high and Top its
// top.
func (s Standing) Left(low, high float64) []Point {
	return []Point{s.of.at(s.left, s.front, low), s.of.at(s.right, s.front, low), s.of.at(s.right, s.front, high), s.of.at(s.left, s.front, high)}
}

func (s Standing) Right(low, high float64) []Point {
	return []Point{s.of.at(s.right, s.front, low), s.of.at(s.right, s.back, low), s.of.at(s.right, s.back, high), s.of.at(s.right, s.front, high)}
}

func (s Standing) Top(high float64) []Point {
	return []Point{s.of.at(s.left, s.back, high), s.of.at(s.right, s.back, high), s.of.at(s.right, s.front, high), s.of.at(s.left, s.front, high)}
}

// outline is all of a tower that shows.
func (s Standing) outline(high float64) []Point {
	return []Point{
		s.of.at(s.left, s.back, high), s.of.at(s.right, s.back, high), s.of.at(s.right, s.back, 0),
		s.of.at(s.right, s.front, 0), s.of.at(s.left, s.front, 0), s.of.at(s.left, s.front, high),
	}
}

// Crown is the middle of a tower's top, moved so many twentieths of a cell to the
// left.
func (s Standing) Crown(high float64, moved int) Point {
	const twentieths = 20
	return s.of.at((s.left+s.right)/2-float64(moved)/twentieths, (s.back+s.front)/2, high)
}

// Holds reports whether a tower high tall is at p.
func (s Standing) Holds(p Point, high float64) bool { return within(p, s.outline(high)) }

func within(p Point, shape []Point) bool {
	in := false
	last := shape[len(shape)-1]
	for _, at := range shape {
		if (at[1] > p[1]) != (last[1] > p[1]) && p[0] < (last[0]-at[0])*(p[1]-at[1])/(last[1]-at[1])+at[0] {
			in = !in
		}
		last = at
	}
	return in
}

// Tapped is the place of the front tower at a pixel among those handed to Stand,
// high being how tall each is there; false for none.
func Tapped(all []Standing, high func(place int) float64, at image.Point) (int, bool) {
	p := Point{float64(at.X), float64(at.Y)}
	for _, s := range slices.Backward(all) {
		if s.Holds(p, high(s.Place)) {
			return s.Place, true
		}
	}
	return 0, false
}

// Area is where the towers can be tapped: all of the page between its head and
// foot that they reach.
func Area(all []Standing, high func(place int) float64) (r image.Rectangle) {
	for _, s := range all {
		for _, p := range s.outline(high(s.Place)) {
			x, y := int(p[0]), int(p[1])
			r = r.Union(image.Rect(x, y, x+1, y+1))
		}
	}
	return r
}
