package paint

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
)

type point = [2]float64

// dashes are how long each is and the space after it.
type dashes struct{ on, off float64 }

// dashed draws a line in dashes that run on round its corners.
func (s *sheet) dashed(line stroke, width float64, d dashes, col color.Color) {
	along := 0.0 // from the start of the dash or space it is in
	drawing, piece := true, stroke{}
	if len(line) > 0 {
		piece = append(piece, line[0])
	}
	flush := func() {
		if len(piece) > 1 {
			screens.Strokes(s.Canvas, col, width, piece)
		}
		piece = nil
	}
	for i := 1; i < len(line); i++ {
		from, to := line[i-1], line[i]
		for {
			left, long := math.Hypot(to[0]-from[0], to[1]-from[1]), d.on
			if !drawing {
				long = d.off
			}
			if !(along+left >= long) { // a point that is no number ends the line too
				along += left
				if drawing {
					piece = append(piece, to)
				}
				break
			}
			part := (long - along) / left
			from = point{from[0] + part*(to[0]-from[0]), from[1] + part*(to[1]-from[1])}
			if drawing {
				piece = append(piece, from)
				flush()
			} else {
				piece = stroke{from}
			}
			drawing, along = !drawing, 0
		}
	}
	flush()
}

// around is the edge of r as a line.
func around(r image.Rectangle) stroke {
	x0, y0, x1, y1 := float64(r.Min.X), float64(r.Min.Y), float64(r.Max.X), float64(r.Max.Y)
	return stroke{{x0, y0}, {x1, y0}, {x1, y1}, {x0, y1}, {x0, y0}}
}

// placed is where a part across and up of a drawing's place is.
func placed(r image.Rectangle, across, up float64) point {
	return point{float64(r.Min.X) + across*float64(r.Dx()), float64(r.Max.Y) - up*float64(r.Dy())}
}

// drawn are points in parts of r as pixels.
func drawn(r image.Rectangle, of [][2]float64) stroke {
	out := make(stroke, len(of))
	for i, p := range of {
		out[i] = placed(r, p[0], p[1])
	}
	return out
}

// kept are the pieces of a line of parts that lie between the foot and the top of
// a drawing, cut where they cross them.
func kept(line [][2]float64) (out []stroke) {
	in := func(p point) bool { return p[1] >= 0 && p[1] <= 1 }
	cut := func(a, b point) point { // where the line from a, inside, leaves by b
		edge := 0.0
		if b[1] > 1 {
			edge = 1
		}
		return point{a[0] + (b[0]-a[0])*(edge-a[1])/(b[1]-a[1]), edge}
	}
	var piece stroke
	for i, p := range line {
		switch {
		case in(p):
			if i > 0 && !in(line[i-1]) {
				piece = stroke{cut(p, line[i-1])}
			}
			piece = append(piece, p)
		case i > 0 && in(line[i-1]):
			out, piece = append(out, append(piece, cut(line[i-1], p))), nil
		}
	}
	if len(piece) > 0 {
		out = append(out, piece)
	}
	return out
}

// dot marks a place on a drawing.
func (s *sheet) dot(at point, radius, edge float64, col, round color.Color) {
	s.Disc(at[0], at[1], radius, round)
	s.Disc(at[0], at[1], radius-edge, col)
}

// clamped is where words may start near x so that they stay on a drawing.
func (s *sheet) clamped(words string, x, px int, st canvas.Style, r image.Rectangle) int {
	const inside = 12
	return max(r.Min.X+inside, min(x, r.Max.X-inside-s.width(words, px, st)))
}
