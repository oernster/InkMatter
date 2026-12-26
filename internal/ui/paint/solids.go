package paint

import (
	"cmp"
	"image"
	"image/color"
	"math"
	"slices"

	"remarkablepro-common/ui/screens"

	"inkmatter/internal/application"
	"inkmatter/internal/domain/materials"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/theme"
)

// view is how a solid is looked at.
type view int

const (
	fromCorner view = iota
	squareOn
)

// place is a point turned to face the reader: across, down and how near it is.
type place [3]float64

// facing answers how to turn a solid's points for a view.
func facing(shape materials.Shape, v view) func(materials.Point) place {
	const about, tilt, turned = 0.42, 0.32, 0.35 // radians
	switch {
	case shape == materials.Sheet && v == squareOn: // from over it
		return func(p materials.Point) place { return place{p[0], -p[1], p[2]} }
	case shape == materials.Molecule && v == fromCorner:
		sin, cos := math.Sincos(turned)
		return func(p materials.Point) place { return place{p[0]*cos + p[2]*sin, -p[1], p[2]*cos - p[0]*sin} }
	case shape == materials.Molecule:
		return func(p materials.Point) place { return place{p[0], -p[1], p[2]} }
	}
	sa, ca, sb, cb := 0.0, 1.0, 0.0, 1.0
	if v == fromCorner {
		sa, ca = math.Sincos(about)
		sb, cb = math.Sincos(tilt)
	}
	return func(p materials.Point) place {
		u, w := p[0]*ca+p[1]*sa, p[1]*ca-p[0]*sa
		return place{u, -(p[2]*cb + w*sb), p[2]*sb - w*cb}
	}
}

// part is a ball of the drawing or a join of so many lines, nearer or further.
type part struct {
	near  float64
	lines int // none for a ball
	size  float64
	col   color.RGBA
	a, b  place
}

// solid draws a structure inside r (FR-081): the balls all of one size, a share of
// how far the nearest two are apart. Those of a molecule are as its own size asks,
// its hydrogens smaller, with a line for each time two are joined.
func (s *sheet) solid(r image.Rectangle, of application.Solid, v view) {
	const (
		rim                    = 1.2 // left round the balls, in their radii
		cell, least            = 0.16, 2.5
		join, thinnest, tucked = 0.3, 3, 0.92
		several, spaced        = 0.2, 0.5 // the lines of a double join
		closest                = 7        // from one to the next
		smaller                = 0.72     // a molecule's hydrogen
	)
	m, turn := of.Model, facing(of.Shape, v)
	lo, hi := place{math.Inf(1), math.Inf(1)}, place{math.Inf(-1), math.Inf(-1)}
	turned := func(p materials.Point) place {
		q := turn(p)
		for i := range 2 {
			lo[i], hi[i] = min(lo[i], q[i]), max(hi[i], q[i])
		}
		return q
	}
	balls := make([]place, len(m.Balls))
	for i, b := range m.Balls {
		balls[i] = turned(b.At)
	}
	edges := make([][2]place, len(m.Edges))
	for i, e := range m.Edges {
		edges[i] = [2]place{turned(e[0]), turned(e[1])}
	}
	w, h := float64(r.Dx()), float64(r.Dy())
	wide, tall := hi[0]-lo[0], hi[1]-lo[1]
	radius := ballSize(balls, min(w/wide, h/tall), min(w, h))
	scale := min((w-2*rim*radius)/wide, (h-2*rim*radius)/tall)
	molecule := m.Orders != nil
	if molecule {
		radius, scale = moleculeSize(wide, tall, w, h)
	}
	size := func(b materials.Ball) float64 {
		if molecule && b.Element == hydrogen {
			return radius * smaller
		}
		return radius
	}
	at := func(p place) point {
		return point{float64(r.Min.X) + w/2 + (p[0]-(lo[0]+hi[0])/2)*scale, float64(r.Min.Y) + h/2 + (p[1]-(lo[1]+hi[1])/2)*scale}
	}
	line := func(a, b place, width float64, col color.RGBA) {
		screens.Strokes(s.Canvas, col, width, stroke{at(a), at(b)})
	}
	for _, e := range edges {
		line(e[0], e[1], max(least, radius*cell), theme.Line)
	}
	var parts []part
	for i, b := range m.Balls {
		col, ok := theme.Atom(b.Element)
		if !ok {
			s.Cut = append(s.Cut, "the colour of "+b.Element)
		}
		parts = append(parts, part{near: balls[i][2], size: size(b), col: col, a: balls[i]})
	}
	for i, j := range m.Joins {
		// From the skin of one ball to that of the other.
		a, b := balls[j[0]], balls[j[1]]
		long := math.Sqrt((a[0]-b[0])*(a[0]-b[0]) + (a[1]-b[1])*(a[1]-b[1]) + (a[2]-b[2])*(a[2]-b[2]))
		skin := func(of int) float64 { return size(m.Balls[of]) * tucked / scale / long }
		from, to := skin(j[0]), skin(j[1])
		var c, d place
		for i := range a {
			c[i], d[i] = a[i]+(b[i]-a[i])*from, b[i]+(a[i]-b[i])*to
		}
		lines := 1
		if molecule {
			lines = m.Orders[i]
		}
		parts = append(parts, part{near: (a[2] + b[2]) / 2, lines: lines, a: c, b: d})
	}
	slices.SortStableFunc(parts, func(a, b part) int { return cmp.Compare(a.near, b.near) })
	for _, p := range parts {
		switch p.lines {
		case 0:
			s.ball(at(p.a), p.size, p.col)
		case 1:
			line(p.a, p.b, max(thinnest, radius*join), theme.Black)
		default:
			s.joins(at(p.a), at(p.b), p.lines, max(thinnest, radius*several), max(closest, radius*spaced))
		}
	}
}

const hydrogen = "H"

// joins draws a double join or a triple one: lines side by side, apart from one to the
// next.
func (s *sheet) joins(a, b point, lines int, wide, apart float64) {
	long := math.Hypot(b[0]-a[0], b[1]-a[1])
	if long == 0 { // seen end on
		return
	}
	across := point{(a[1] - b[1]) / long, (b[0] - a[0]) / long}
	for i := range lines {
		off := (float64(i) - float64(lines-1)/2) * apart
		by := point{across[0] * off, across[1] * off}
		screens.Strokes(s.Canvas, theme.Black, wide, stroke{{a[0] + by[0], a[1] + by[1]}, {b[0] + by[0], b[1] + by[1]}})
	}
}

// moleculeSize is the radius of a molecule's balls in pixels with how many a
// picometre takes.
func moleculeSize(wide, tall, w, h float64) (radius, scale float64) {
	const ball, rim, largest = 36, 1.2, 0.13 // picometres; radii left round it; a share of the drawing's side
	scale = min(w/(wide+2*rim*ball), h/(tall+2*rim*ball), largest*min(w, h)/ball)
	return ball * scale, scale
}

// ballSize is a ball's radius in pixels, scale being about how many a picometre
// takes and side the shorter of the drawing's.
func ballSize(balls []place, scale, side float64) float64 {
	const share, smallest, largest = 0.2, 0.032, 0.13
	nearest := math.Inf(1)
	for i, a := range balls {
		for _, b := range balls[:i] {
			nearest = min(nearest, math.Sqrt((a[0]-b[0])*(a[0]-b[0])+(a[1]-b[1])*(a[1]-b[1])+(a[2]-b[2])*(a[2]-b[2])))
		}
	}
	return min(max(share*nearest*scale, smallest*side), largest*side)
}

// ball draws an atom with an edge that shows on what is behind it.
func (s *sheet) ball(at point, radius float64, col color.RGBA) {
	const edge = 2.5
	round := theme.Black
	if col == theme.Black {
		round = theme.White
	}
	s.dot(at, radius, edge, col, round)
}

// atomsOf is a key of the balls: one of each colour with its element's name. It
// answers where it ends.
func (s *sheet) atomsOf(at image.Point, of []application.AtomKind) int {
	const radius, first, words, up, apart, px = 20, 26, 64, 14, 40, layout.SmallPx
	x := at.X
	for _, a := range of {
		col, _ := theme.Atom(a.Symbol)
		s.ball(point{float64(x + first), float64(at.Y - up)}, radius, col)
		x = apart + s.line(a.Name, image.Pt(x+words, at.Y), px, sans, theme.Black, start)
	}
	return x
}
