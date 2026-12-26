package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Nucleus is the page of every figure of a nuclide: the curve of how firmly nuclei
// are held in Plot with its title over it, then the figures down Rows to Foot.
type Nucleus struct {
	Name  atlas.Column
	Title image.Point
	Plot  image.Rectangle
	Rows  atlas.Column // TitleY is their top
	Foot  int
}

// Chain is the page of what a nuclide becomes. Where Grid is not empty, boxes
// stand in it by their protons across and by mass down, Wide and Tall each, with
// the key and the note in the first of Keys that no box is on; a chain too long
// for that is a list down Lists.
type Chain struct {
	Name       atlas.Column
	Grid       image.Rectangle
	Wide, Tall int // a box
	Down       int // from one mass to the next
	Keys       []image.Rectangle
	Lists      []atlas.Column // TitleY is the top of the first line
	ListFoot   int
	Note       atlas.Column
	NoteLines  int
}

func (g *Geometry) nuclei() {
	if g.Wide() {
		g.Nucleus = Nucleus{
			Name: atlas.Column{X: atlas.Margin, Room: 1020, TitleY: 206}, Title: image.Pt(atlas.Margin, 266), Plot: rect(130, 300, 880, 820),
			Rows: atlas.Column{X: 1110, Room: 1010, TitleY: 214}, Foot: 1270,
		}
		g.Chain = Chain{
			Name: atlas.Column{X: atlas.Margin, Room: g.Room(), TitleY: 206}, Grid: rect(atlas.Margin, 237, g.Room(), 1025), Wide: 176, Tall: 106, Down: 113,
			Keys:  []image.Rectangle{rect(atlas.Margin, 700, 790, 540), rect(1330, 236, 790, 540), rect(1330, 700, 790, 540)},
			Lists: []atlas.Column{{X: atlas.Margin, Room: 1010, TitleY: 236}, {X: 1110, Room: 1010, TitleY: 236}}, ListFoot: 1144,
			Note: atlas.Column{X: atlas.Margin, Room: g.Room(), TitleY: 1180}, NoteLines: 3,
		}
		return
	}
	g.Nucleus = Nucleus{
		Name: atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: 206}, Title: image.Pt(atlas.Side, 266), Plot: rect(150, 290, 1410, 262),
		Rows: atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: 676}, Foot: 1826,
	}
	g.Chain = Chain{
		Name:  atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: 206},
		Lists: []atlas.Column{{X: atlas.Side, Room: atlas.SideRoom, TitleY: 236}}, ListFoot: 1696, Note: atlas.Column{X: atlas.Side, Room: atlas.SideRoom, TitleY: 1730}, NoteLines: 3,
	}
}
