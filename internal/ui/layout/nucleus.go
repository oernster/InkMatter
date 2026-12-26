package layout

import "image"

// Nucleus is the page of every figure of a nuclide: the curve of how firmly nuclei
// are held in Plot with its title over it, then the figures down Rows to Foot.
type Nucleus struct {
	Name  Column
	Title image.Point
	Plot  image.Rectangle
	Rows  Column // TitleY is their top
	Foot  int
}

// Chain is the page of what a nuclide becomes. Where Grid is not empty, boxes
// stand in it by their protons across and by mass down, Wide and Tall each, with
// the key and the note in the first of Keys that no box is on; a chain too long
// for that is a list down Lists.
type Chain struct {
	Name       Column
	Grid       image.Rectangle
	Wide, Tall int // a box
	Down       int // from one mass to the next
	Keys       []image.Rectangle
	Lists      []Column // TitleY is the top of the first line
	ListFoot   int
	Note       Column
	NoteLines  int
}

func (g *Geometry) nuclei() {
	if g.Wide() {
		g.Nucleus = Nucleus{
			Name: Column{X: Margin, Room: 1020, TitleY: 206}, Title: image.Pt(Margin, 266), Plot: rect(130, 300, 880, 820),
			Rows: Column{X: 1110, Room: 1010, TitleY: 214}, Foot: 1270,
		}
		g.Chain = Chain{
			Name: Column{X: Margin, Room: g.Room(), TitleY: 206}, Grid: rect(Margin, 237, g.Room(), 1025), Wide: 176, Tall: 106, Down: 113,
			Keys:  []image.Rectangle{rect(Margin, 700, 790, 540), rect(1330, 236, 790, 540), rect(1330, 700, 790, 540)},
			Lists: []Column{{X: Margin, Room: 1010, TitleY: 236}, {X: 1110, Room: 1010, TitleY: 236}}, ListFoot: 1144,
			Note: Column{X: Margin, Room: g.Room(), TitleY: 1180}, NoteLines: 3,
		}
		return
	}
	g.Nucleus = Nucleus{
		Name: Column{X: Side, Room: sideRoom, TitleY: 206}, Title: image.Pt(Side, 266), Plot: rect(150, 290, 1410, 262),
		Rows: Column{X: Side, Room: sideRoom, TitleY: 676}, Foot: 1826,
	}
	g.Chain = Chain{
		Name:  Column{X: Side, Room: sideRoom, TitleY: 206},
		Lists: []Column{{X: Side, Room: sideRoom, TitleY: 236}}, ListFoot: 1696, Note: Column{X: Side, Room: sideRoom, TitleY: 1730}, NoteLines: 3,
	}
}
