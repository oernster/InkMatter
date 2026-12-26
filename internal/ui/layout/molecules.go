package layout

import "image"

// Molecules is where the parts of that subject's pages sit: the tiles of a list and
// those of the families; the shape, the structural formula, the figures from the
// top of Figures to Foot and Note, whose TitleY is 0 where there is no room for it.
type Molecules struct {
	Title           Column
	Tiles, Families []image.Rectangle

	Name           Column
	Shape, Formula image.Rectangle
	Figures        Column
	Foot, Step     int
	Note           Column
}

func (g *Geometry) molecules() {
	const (
		title, name, top  = 194, 206, 222
		long, short, near = 5, 3, 14 // a grid's tiles each way and what is between them
	)
	x, w, across, down := Margin, g.Room(), long, short
	g.Molecules = Molecules{
		Name: Column{X: 1110, Room: 1010, TitleY: name}, Shape: rect(x, drawingsTop, 1030, 560), Formula: rect(x, 726, 1030, 536),
		Figures: Column{X: 1110, Room: 1010, TitleY: 236}, Foot: 1262, Step: 61,
	}
	if !g.Wide() {
		x, w, across, down = Side, sideRoom, short, long
		g.Molecules = Molecules{
			Name: Column{X: x, Room: w, TitleY: name}, Shape: rect(x, 240, 740, 570), Formula: rect(x+760, 240, 740, 570),
			Figures: Column{X: x, Room: w, TitleY: 818}, Foot: 1772, Step: 56, Note: Column{X: x, Room: w, TitleY: 1810},
		}
	}
	m := &g.Molecules
	m.Title = Column{X: x, Room: w, TitleY: title}
	m.Tiles = grid(image.Rect(x, top, x+w, listFoot(g)), across, down, near)
	m.Families = grid(image.Rect(x, top, x+w, g.Foot()-near), across, down, near)
}
