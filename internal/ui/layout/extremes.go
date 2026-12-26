package layout

import "image"

// Extremes is the page of one substance's phases: its name over or beside the drawing in Plot, its
// figures down Columns to Foot and Note under them.
type Extremes struct {
	Name      Column
	Plot      image.Rectangle
	Columns   []Column
	Foot      int
	Note      Column
	NoteLines int
	NotePx    int
	NoteStep  int
}

func (g *Geometry) extremes() {
	if g.Wide() {
		const side, room = 1330, 790
		g.Extremes = Extremes{
			Name: Column{X: side, Room: room, TitleY: 206}, Plot: rect(170, 170, 1100, 1010), Columns: []Column{{X: side, Room: room, TitleY: 236}}, Foot: 960,
			Note: Column{X: side, Room: room, TitleY: 1012}, NoteLines: 6, NotePx: AxisPx, NoteStep: 42,
		}
		return
	}
	const apart, each, top = 60, 720, 1258
	g.Extremes = Extremes{
		Name: Column{X: Side, Room: sideRoom, TitleY: 206}, Plot: rect(210, 246, 1330, 900), Columns: []Column{{X: Side, Room: each, TitleY: top}, {X: Side + each + apart, Room: each, TitleY: top}},
		Foot: 1642, Note: Column{X: Side, Room: sideRoom, TitleY: 1694}, NoteLines: 3, NotePx: AxisPx, NoteStep: 44,
	}
}
