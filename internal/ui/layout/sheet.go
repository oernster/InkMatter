package layout

import "image"

// Pager is the arrows between the pages of a long list with the place between
// them; the buttons go in Rest.
type Pager struct {
	Earlier, Later image.Rectangle
	Place          Column // X is its middle
	Rest           image.Rectangle
}

// Buttons are n side by side after the arrows.
func (p Pager) Buttons(n int) []image.Rectangle {
	return row(p.Rest.Min.X, p.Rest.Min.Y, p.Rest.Dx(), p.Rest.Dy(), n)
}

// Sheet is the page of every figure of a thing: its columns, each from its top,
// which is their TitleY, to Foot.
type Sheet struct {
	Name    Column // with the symbol at its right end
	UnderY  int
	Columns []Column
	Foot    int
}

// sheets places both.
func (g *Geometry) sheets() {
	const (
		top, apart         = 280, 60
		arrowW, arrowH     = 130, 96
		later, rest        = 420, 590
		place, room, down  = 275, 280, 64
		overPager          = 22
		wideFoot, tallFoot = 1284, 1842
	)
	x, w, y, columns := Margin, g.Room(), wideFoot, 2
	if !g.Wide() {
		x, w, y, columns = Side, sideRoom, tallFoot, 1
	}
	g.Pager = Pager{
		Earlier: rect(x, y, arrowW, arrowH), Later: rect(x+later, y, arrowW, arrowH),
		Place: Column{X: x + place, Room: room, TitleY: y + down}, Rest: rect(x+rest, y, w-rest, arrowH),
	}
	g.Sheet = Sheet{Name: Column{X: x, Room: w, TitleY: 206}, UnderY: 262, Foot: y - overPager}
	each := (w - (columns-1)*apart) / columns
	for i := range columns {
		g.Sheet.Columns = append(g.Sheet.Columns, Column{X: x + i*(each+apart), Room: each, TitleY: top})
	}
}
