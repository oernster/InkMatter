package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Extremes is the page of one substance's phases: its name over or beside the drawing in Plot, its
// figures down Columns to Foot and Note under them.
type Extremes struct {
	Name      atlas.Column
	Plot      image.Rectangle
	Columns   []atlas.Column
	Foot      int
	Note      atlas.Column
	NoteLines int
	NotePx    int
	NoteStep  int
}

func (g *Geometry) extremes() {
	if g.Wide() {
		const side, room = 1330, 790
		g.Extremes = Extremes{
			Name: atlas.Column{X: side, Room: room, TitleY: 206}, Plot: rect(170, 170, 1100, 1010), Columns: []atlas.Column{{X: side, Room: room, TitleY: 236}}, Foot: 960,
			Note: atlas.Column{X: side, Room: room, TitleY: 1012}, NoteLines: 6, NotePx: atlas.AxisPx, NoteStep: 42,
		}
		return
	}
	const apart, each, top = 60, 720, 1258
	g.Extremes = Extremes{
		Name: atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: 206}, Plot: rect(210, 246, 1330, 900), Columns: []atlas.Column{{X: atlas.Side, Room: each, TitleY: top}, {X: atlas.Side + each + apart, Room: each, TitleY: top}},
		Foot: 1642, Note: atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: 1694}, NoteLines: 3, NotePx: atlas.AxisPx, NoteStep: 44,
	}
}
