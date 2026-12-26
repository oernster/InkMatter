package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/keys"
)

// Strip is the arrows between the pages of a sort with the place between them
// and the buttons beside or beneath them.
type Strip struct {
	Earlier, Later image.Rectangle
	Place          image.Point
	Buttons        []image.Rectangle
}

// strip is the one along the foot of a page of one thing with n buttons.
func strip(wide bool, n int) Strip {
	s := Strip{Earlier: rect(40, 1284, 150, 100), Later: rect(610, 1284, 150, 100), Place: image.Pt(400, 1350)}
	if wide {
		// The last opens the article: what comes of asking stands in it.
		const x, y, room, tall, reads, apart = 810, 1284, 1310, 100, 400, 24
		s.Buttons = atlas.Row(x, y, room, tall, n)
		if s.Buttons[n-1].Dx() < reads {
			s.Buttons = append(atlas.Row(x, y, room-reads-apart, tall, n-1), rect(x+room-reads, y, reads, tall))
		}
		return s
	}
	s.Earlier, s.Later, s.Place = rect(atlas.Side, 1726, 130, 96), rect(480, 1726, 130, 96), image.Pt(335, 1790)
	s.Buttons = []image.Rectangle{rect(650, 1726, 910, 96)}
	if n > 1 {
		s.Buttons = append(s.Buttons, atlas.Row(atlas.Side, 1842, atlas.SideRoom, 96, n-1)...)
	}
	return s
}

// Phases is the page of the substances' small diagrams, under their key.
type Phases struct {
	Key   atlas.Column
	Apart int // from one phase of the key to the next
	Hint  bool
	Tiles []image.Rectangle
}

// Substance is one substance's page: its diagram's Plot, the band that names its
// phases, the three quantities from the top of the first and what is worked out
// from them, for one phase or for two.
type Substance struct {
	Name             atlas.Column
	Plot, Band       image.Rectangle
	Boxes            atlas.Column // TitleY is the top of the first
	Two, One         atlas.Column
	OneStep, TwoStep int
	UnitUnder        bool         // the unit of two phases' figures
	OneNote, TwoNote atlas.Column // TitleY is 0 where the note follows the figures
	Lowest           int          // the last baseline of a note
	Strip            Strip
}

// Setting is the page a quantity is typed on. The board's rows are three keys
// wide; Units and Then are the first baselines of what can be chosen.
type Setting struct {
	Title      atlas.Column
	Typed      image.Rectangle
	RangeY     int
	Board      image.Rectangle
	Units      atlas.Column
	Then       atlas.Column
	Note       int
	Leave, Set image.Rectangle
}

// Path is the page of a graph.
type Path struct {
	Name        atlas.Column
	Plot        image.Rectangle
	Cold, Warm  image.Rectangle // at one pressure and at one temperature
	Box         atlas.Column    // TitleY is its top
	Figures     []image.Rectangle
	Rows        atlas.Column // under the figures to choose from
	WarmRows    int          // where they start without those
	Step        int
	Note        atlas.Column // TitleY is 0 where it follows the rows
	NotePx      int
	Lowest      int
	Strip       Strip
	FiguresPx   int
	UpWordsDown int // the name of the axis up the side, from the plot's top
}

// Material is one material's page. Views has it from a corner and square on.
type Material struct {
	Name          atlas.Column
	WordsY, Lines int
	Views         [2]image.Rectangle
	Structure     atlas.Column // how it is built; Room 0 where that heads the figures
	Atoms         image.Point
	AtomsApart    bool // the note goes under the atoms, not beside them
	Note          atlas.Column
	NoteLines     int
	Rows          atlas.Column
	RowStep       int
	Lacks         image.Point
	RowsFoot      int
	Strip         Strip
}

// Solids is the page of two materials side by side.
type Solids struct {
	Left, Label, Each int
	Drawing           int // how tall a drawing is
	Step, WhyTall     int
	Buttons           []image.Rectangle
}

const (
	drawingsTop = 150
	underHead   = 212 // the baseline of a page's name
)

func (g *Geometry) matterWide() {
	const left, side, sideWide = 40, 1320, 800
	g.Phases = Phases{Key: atlas.Column{X: left, Room: g.Room(), TitleY: 186}, Apart: 110, Hint: true, Tiles: atlas.Grid(image.Rect(left, 212, left+2080, g.ListFoot()), 3, 2, 20)}
	g.Substance = Substance{
		Name: atlas.Column{X: side, Room: sideWide, TitleY: underHead}, Plot: rect(170, 160, 1090, 1030), Band: rect(side, 246, sideWide, 84),
		Boxes: atlas.Column{X: side, Room: sideWide, TitleY: 356}, One: atlas.Column{X: side, Room: sideWide, TitleY: 726}, Two: atlas.Column{X: side, Room: sideWide, TitleY: 716},
		OneStep: 72, TwoStep: 72, OneNote: atlas.Column{X: side, Room: sideWide}, TwoNote: atlas.Column{X: side, Room: sideWide}, Lowest: 1264, Strip: strip(true, 3),
	}
	foot := atlas.Row(left, 1284, 2080, 100, 2)
	g.Setting = Setting{
		Title: atlas.Column{X: left, Room: 2080, TitleY: 222}, Typed: rect(left, 256, 2080, 150), RangeY: 470, Board: rect(left, 520, 1000, 580),
		Units: atlas.Column{X: 1110, Room: 1010, TitleY: 564}, Then: atlas.Column{X: 1110, Room: 1010, TitleY: 770}, Note: 954, Leave: foot[0], Set: foot[1],
	}
	pair := atlas.Row(side, 246, sideWide, 90, 2)
	g.Path = Path{
		Name: atlas.Column{X: side, Room: sideWide, TitleY: underHead}, Plot: rect(190, 160, 1070, 1030), Cold: pair[0], Warm: pair[1], Box: atlas.Column{X: side, Room: sideWide, TitleY: 362},
		Figures: atlas.Grid(rect(side, 482, sideWide, 284), 2, 3, 16), FiguresPx: atlas.LabelPx, Rows: atlas.Column{X: side, Room: sideWide, TitleY: 846}, WarmRows: 536, Step: 74,
		Note: atlas.Column{X: side, Room: sideWide}, NotePx: atlas.KeyPx, Lowest: 1264, Strip: strip(true, 2), UpWordsDown: 200,
	}
	g.Material = Material{
		Name: atlas.Column{X: 1110, Room: 1010, TitleY: underHead}, WordsY: 290, Lines: 6, Views: [2]image.Rectangle{rect(left, drawingsTop, 505, 640), rect(left+525, drawingsTop, 505, 640)},
		Structure: atlas.Column{X: left, Room: 1030, TitleY: 850}, Atoms: image.Pt(left, 1010), AtomsApart: true, Note: atlas.Column{X: left, Room: 1030, TitleY: 1076}, NoteLines: 4,
		Rows: atlas.Column{X: 1110, Room: 1010, TitleY: 640}, RowStep: 84, Lacks: image.Pt(1110, 1252), RowsFoot: 1200, Strip: strip(true, 3),
	}
	g.Solids = Solids{Left: left, Label: 500, Each: 790, Drawing: 330, Step: 84, WhyTall: 124, Buttons: atlas.Row(left, 1284, 2080, 100, 3)}
}

func (g *Geometry) matterTall() {
	const left, half, second = atlas.Side, 730, 830
	g.Phases = Phases{Key: atlas.Column{X: left, Room: atlas.SideRoom, TitleY: 186}, Apart: 70, Tiles: atlas.Grid(image.Rect(left, 212, left+atlas.SideRoom, g.ListFoot()), 2, 3, 20)}
	g.Substance = Substance{
		Name: atlas.Column{X: left, Room: atlas.SideRoom, TitleY: 215}, Plot: rect(190, 250, 1370, 730), Band: rect(left, 1052, atlas.SideRoom, 84),
		Boxes: atlas.Column{X: left, Room: half, TitleY: 1168}, One: atlas.Column{X: second, Room: half, TitleY: 1226}, Two: atlas.Column{X: second, Room: half, TitleY: 1188},
		OneStep: 80, TwoStep: 112, UnitUnder: true, OneNote: atlas.Column{X: left, Room: half, TitleY: 1518}, TwoNote: atlas.Column{X: left, Room: half, TitleY: 1514}, Lowest: 1716, Strip: strip(false, 3),
	}
	foot := atlas.Row(left, 1842, atlas.SideRoom, 100, 2)
	g.Setting = Setting{
		Title: atlas.Column{X: left, Room: atlas.SideRoom, TitleY: 222}, Typed: rect(left, 256, atlas.SideRoom, 150), RangeY: 470, Board: rect(left, 530, atlas.SideRoom, 620),
		Units: atlas.Column{X: left, Room: atlas.SideRoom, TitleY: 1230}, Then: atlas.Column{X: left, Room: atlas.SideRoom, TitleY: 1436}, Note: 1620, Leave: foot[0], Set: foot[1],
	}
	pair := atlas.Row(left, 1036, atlas.SideRoom, 90, 2)
	g.Path = Path{
		Name: atlas.Column{X: left, Room: atlas.SideRoom, TitleY: 215}, Plot: rect(210, 250, 1350, 680), Cold: pair[0], Warm: pair[1], Box: atlas.Column{X: left, Room: half, TitleY: 1152},
		Figures: atlas.Grid(rect(left, 1410, atlas.SideRoom, 90), 6, 1, 16), FiguresPx: atlas.KeyPx, Rows: atlas.Column{X: left, Room: atlas.SideRoom, TitleY: 1556}, WarmRows: 1530, Step: 66,
		Note: atlas.Column{X: second, Room: half, TitleY: 1182}, NotePx: atlas.AxisPx, Lowest: 1396, Strip: strip(false, 2), UpWordsDown: 170,
	}
	g.Material = Material{
		Name: atlas.Column{X: left, Room: atlas.SideRoom, TitleY: underHead}, WordsY: 290, Lines: 4, Views: [2]image.Rectangle{rect(left, 500, 740, 560), rect(left+760, 500, 740, 560)},
		Atoms: image.Pt(left, 1118), Note: atlas.Column{X: left, Room: atlas.SideRoom, TitleY: 1118}, NoteLines: 3,
		Rows: atlas.Column{X: left, Room: atlas.SideRoom, TitleY: 1194}, RowStep: 64, Lacks: image.Pt(left, 1706), RowsFoot: 1668, Strip: strip(false, 3),
	}
	g.Solids = Solids{Left: left, Label: 330, Each: 585, Drawing: 420, Step: 108, WhyTall: 180, Buttons: atlas.Row(left, 1842, atlas.SideRoom, 100, 3)}
}

// Keys are the figures in Board; signed adds the sign of one under nothing.
func (s Setting) Keys(signed bool) []keys.Key { return keys.Figures(s.Board, signed) }

// Halves are two places side by side under a baseline, for a choice of two.
func Halves(c atlas.Column) [2]image.Rectangle {
	const under, tall, apart = 26, 100, 20
	at := atlas.Grid(rect(c.X, c.TitleY+under, c.Room, tall), 2, 1, apart)
	return [2]image.Rectangle{at[0], at[1]}
}
