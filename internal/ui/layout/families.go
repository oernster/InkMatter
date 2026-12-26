package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"

	"inkmatter/internal/domain/materials"
)

// Families is the page of the families of materials.
type Families struct {
	Title atlas.Column
	Tiles []image.Rectangle
	Rank  image.Rectangle
}

// Family is a page of one family's list.
type Family struct {
	Title atlas.Column
	Tiles []image.Rectangle
}

// Ranked is the page of the bars: the figures to choose from, the page's words
// under or beside them and Bars, whose names take Names and whose values Values.
type Ranked struct {
	Title         atlas.Column
	Choices       []image.Rectangle
	Note          atlas.Column
	NoteLines     int
	NotePx, Step  int
	Bars          image.Rectangle
	Names, Values int
	Rows          int
}

// ranked is how many bars a page has in both layouts, so that a turn of the tablet
// keeps the page.
const ranked = 21

func (g *Geometry) families() {
	const (
		title, listTop, apart, tileGap = 194, 218, 14, 18
		tilesTop, rankTall, rankGap    = 226, 96, 16
		names, values, choices         = 430, 170, 6
	)
	x, w, foot := atlas.Margin, g.Room(), g.Pager.Earlier.Min.Y
	across, down, listAcross, listDown := 4, materials.Families/4, 4, 3
	g.Ranked = Ranked{Choices: atlas.Grid(rect(1720, tilesTop, 400, 676), 1, choices, 20), Note: atlas.Column{X: 1720, Room: 400, TitleY: 982}, NoteLines: 6, NotePx: atlas.AxisPx, Step: 46, Bars: image.Rect(x, tilesTop, 1670, 1262)}
	if !g.Wide() {
		x, w = atlas.Side, atlas.SideRoom
		across, down, listAcross, listDown = 2, materials.Families/2, 3, 5
		g.Ranked = Ranked{Choices: atlas.Grid(rect(x, 222, w, 200), 3, choices/3, 16), Note: atlas.Column{X: x, Room: w, TitleY: 1780}, NoteLines: 2, NotePx: atlas.LeastPx, Step: 40, Bars: image.Rect(x, 446, x+w, 1740)}
	}
	head := atlas.Column{X: x, Room: w, TitleY: title}
	g.Ranked.Title, g.Ranked.Names, g.Ranked.Values, g.Ranked.Rows = head, names, values, ranked
	rank := rect(x, foot, w, rankTall)
	g.Families = Families{Title: head, Rank: rank, Tiles: atlas.Grid(image.Rect(x, tilesTop, x+w, foot-rankGap), across, int(down), tileGap)}
	g.Family = Family{Title: head, Tiles: atlas.Grid(image.Rect(x, listTop, x+w, foot-rankGap), listAcross, listDown, apart)}
}
