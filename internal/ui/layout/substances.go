package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Substances is a page of the list of the substances: their names from Title's
// left, their formulas from Formulas, their bars over Bars and their words to
// Title's right.
type Substances struct {
	Title    atlas.Column
	Formulas int
	Bars     image.Rectangle
	Rows     int
}

func (g *Geometry) substances() {
	const (
		title, top, names    = 194, 276, 430
		wideRows, tallRows   = 16, 24
		formulaWide, wordsWd = 190, 400
		formulaTall, wordsTl = 170, 330
	)
	x, w, rows, formula, words := atlas.Margin, g.Room(), wideRows, formulaWide, wordsWd
	if !g.Wide() {
		x, w, rows, formula, words = atlas.Side, atlas.SideRoom, tallRows, formulaTall, wordsTl
	}
	g.Substances = Substances{
		Title: atlas.Column{X: x, Room: w, TitleY: title}, Formulas: x + names, Rows: rows,
		Bars: image.Rect(x+names+formula, top, x+w-words, g.ListFoot()-6),
	}
}
