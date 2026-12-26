package paint

import (
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/theme"
)

const signStroke = 6

type stroke = [][2]float64

// sign is one of the controls' signs.
type sign int

const (
	squares sign = iota
	glass
	ribbon
	stacks
)

// control is one of a page's along the foot: nav is what it is among the
// layout's.
type control struct {
	label string
	sign  sign
	nav   int
}

var (
	contents  = control{"Contents", squares, layout.NavContents}
	find      = control{"Find", glass, layout.NavFind}
	bookmarks = control{"Bookmarks", ribbon, layout.NavBookmarks}
	// firsts go from a page of a subject to the one it opens on.
	firsts = map[application.Subject]control{
		application.Elements: {"Table", stacks, layout.NavFirst},
		application.Nuclides: {"Towers", stacks, layout.NavFirst},
	}
)

var square = stroke{{-26, -26}, {-6, -26}, {-6, -6}, {-26, -6}, {-26, -26}}

func shifted(l stroke, x, y float64) stroke {
	out := make(stroke, len(l))
	for i, p := range l {
		out[i] = [2]float64{p[0] + x, p[1] + y}
	}
	return out
}

func (k sign) draw(c canvas.Canvas) {
	const across = 32
	strokes := func(lines ...stroke) { screens.Strokes(c, theme.Black, signStroke, lines...) }
	switch k {
	case squares:
		strokes(square, shifted(square, across, 0), shifted(square, 0, across), shifted(square, across, across))
	case glass:
		screens.GlassSign(c, signStroke)
	case ribbon:
		strokes(stroke{{-18, -28}, {18, -28}, {18, 28}, {0, 12}, {-18, 28}, {-18, -28}})
	case stacks:
		strokes(stroke{{-28, 26}, {-28, -26}, {-10, -26}, {-10, 26}}, stroke{{-10, -8}, {10, -8}, {10, 26}}, stroke{{10, -20}, {28, -20}, {28, 26}, {-28, 26}})
	}
}

// cross draws a cross about x, y, its arms reaching reach along each side.
func cross(c canvas.Canvas, x, y, reach float64) {
	const wide = 9
	screens.Strokes(c, theme.Black, wide, stroke{{x - reach, y - reach}, {x + reach, y + reach}}, stroke{{x + reach, y - reach}, {x - reach, y + reach}})
}
