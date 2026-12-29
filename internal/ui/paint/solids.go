package paint

import (
	"image"
	"image/color"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/solids"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/theme"
)

// view is how a solid is looked at.
type view = solids.View

const (
	fromCorner = solids.FromCorner
	squareOn   = solids.SquareOn
)

const hydrogen = "H"

// look is how the atlas has its solids drawn.
var look = solids.Look{Colour: theme.Atom, Edges: theme.Line}

// solid draws a structure inside r (FR-083).
func (s *sheet) solid(r image.Rectangle, of application.Solid, v view) {
	for _, element := range look.Draw(s.Canvas, r, of.Shape, of.Model, v) {
		s.Cut = append(s.Cut, "the colour of "+element)
	}
}

// ball draws an atom with an edge that shows on what is behind it.
func (s *sheet) ball(at point, radius float64, col color.RGBA) {
	solids.Ball(s.Canvas, at, radius, col)
}

// atomsOf is a key of the balls: one of each colour with its element's name. It
// answers where it ends.
func (s *sheet) atomsOf(at image.Point, of []application.AtomKind) int {
	const radius, first, words, up, apart, px = 20, 26, 64, 14, 40, atlas.SmallPx
	x := at.X
	for _, a := range of {
		col, _ := theme.Atom(a.Symbol)
		s.ball(point{float64(x + first), float64(at.Y - up)}, radius, col)
		x = apart + s.Say(a.Name, image.Pt(x+words, at.Y), px, sans, theme.Black, start)
	}
	return x
}
