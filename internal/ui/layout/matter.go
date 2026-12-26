package layout

import (
	"image"

	"remarkablepro-common/ui/keys"

	"inkmatter/internal/application"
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
		s.Buttons = row(810, 1284, 1310, 100, n)
		return s
	}
	s.Earlier, s.Later, s.Place = rect(Side, 1726, 130, 96), rect(480, 1726, 130, 96), image.Pt(335, 1790)
	s.Buttons = []image.Rectangle{rect(650, 1726, 910, 96)}
	if n > 1 {
		s.Buttons = append(s.Buttons, row(Side, 1842, sideRoom, 96, n-1)...)
	}
	return s
}

// sideRoom is a portrait page's room between its wider edges.
const sideRoom = 1500

// Phases is the page of the substances' small diagrams, under their key.
type Phases struct {
	Key   Column
	Apart int // from one phase of the key to the next
	Hint  bool
	Tiles []image.Rectangle
}

// Substance is one substance's page: its diagram's Plot, the band that names its
// phases, the three quantities from the top of the first and what is worked out
// from them, for one phase or for two.
type Substance struct {
	Name             Column
	Plot, Band       image.Rectangle
	Boxes            Column // TitleY is the top of the first
	Two, One         Column
	OneStep, TwoStep int
	UnitUnder        bool   // the unit of two phases' figures
	OneNote, TwoNote Column // TitleY is 0 where the note follows the figures
	Lowest           int    // the last baseline of a note
	Strip            Strip
}

// Setting is the page a quantity is typed on. The board's rows are three keys
// wide; Units and Then are the first baselines of what can be chosen.
type Setting struct {
	Title      Column
	Typed      image.Rectangle
	RangeY     int
	Board      image.Rectangle
	Units      Column
	Then       Column
	Note       int
	Leave, Set image.Rectangle
}

// Path is the page of a graph.
type Path struct {
	Name        Column
	Plot        image.Rectangle
	Cold, Warm  image.Rectangle // at one pressure and at one temperature
	Box         Column          // TitleY is its top
	Figures     []image.Rectangle
	Rows        Column // under the figures to choose from
	WarmRows    int    // where they start without those
	Step        int
	Note        Column // TitleY is 0 where it follows the rows
	NotePx      int
	Lowest      int
	Strip       Strip
	FiguresPx   int
	UpWordsDown int // the name of the axis up the side, from the plot's top
}

// Shelves is the page of every material: Tiles by family, each under its name.
type Shelves struct {
	Names  []image.Point
	Tiles  [][]image.Rectangle
	NamePx int
	Asks   image.Point
	Room   int
}

// Material is one material's page. Views has it from a corner and square on.
type Material struct {
	Name          Column
	WordsY, Lines int
	Views         [2]image.Rectangle
	Structure     Column // how it is built; Room 0 where that heads the figures
	Atoms         image.Point
	AtomsApart    bool // the note goes under the atoms, not beside them
	Note          Column
	NoteLines     int
	Rows          Column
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

// Notes is the list of everything written.
type Notes struct {
	Rows           []image.Rectangle
	Words          int // how much of a row its words take
	Earlier, Later image.Rectangle
	PlaceY         int
}

const (
	drawingsTop = 150
	underHead   = 212 // the baseline of a page's name
)

func (g *Geometry) matterWide() {
	const left, side, sideWide = 40, 1320, 800
	g.Phases = Phases{Key: Column{X: left, Room: g.Room(), TitleY: 186}, Apart: 110, Hint: true, Tiles: grid(rect(left, 212, 2080, 1186), 3, 2, 20)}
	g.Substance = Substance{
		Name: Column{X: side, Room: sideWide, TitleY: underHead}, Plot: rect(170, 160, 1090, 1030), Band: rect(side, 246, sideWide, 84),
		Boxes: Column{X: side, Room: sideWide, TitleY: 356}, One: Column{X: side, Room: sideWide, TitleY: 726}, Two: Column{X: side, Room: sideWide, TitleY: 716},
		OneStep: 72, TwoStep: 72, OneNote: Column{X: side, Room: sideWide}, TwoNote: Column{X: side, Room: sideWide}, Lowest: 1264, Strip: strip(true, 2),
	}
	foot := row(left, 1284, 2080, 100, 2)
	g.Setting = Setting{
		Title: Column{X: left, Room: 2080, TitleY: 222}, Typed: rect(left, 256, 2080, 150), RangeY: 470, Board: rect(left, 520, 1000, 580),
		Units: Column{X: 1110, Room: 1010, TitleY: 564}, Then: Column{X: 1110, Room: 1010, TitleY: 770}, Note: 954, Leave: foot[0], Set: foot[1],
	}
	pair := row(side, 246, sideWide, 90, 2)
	g.Path = Path{
		Name: Column{X: side, Room: sideWide, TitleY: underHead}, Plot: rect(190, 160, 1070, 1030), Cold: pair[0], Warm: pair[1], Box: Column{X: side, Room: sideWide, TitleY: 362},
		Figures: grid(rect(side, 482, sideWide, 284), 2, 3, 16), FiguresPx: LabelPx, Rows: Column{X: side, Room: sideWide, TitleY: 846}, WarmRows: 536, Step: 74,
		Note: Column{X: side, Room: sideWide}, NotePx: KeyPx, Lowest: 1264, Strip: strip(true, 2), UpWordsDown: 200,
	}
	g.Shelves = shelves(rect(left, 142, 2080, 1266), SmallPx)
	g.Material = Material{
		Name: Column{X: 1110, Room: 1010, TitleY: underHead}, WordsY: 290, Lines: 6, Views: [2]image.Rectangle{rect(left, drawingsTop, 505, 640), rect(left+525, drawingsTop, 505, 640)},
		Structure: Column{X: left, Room: 1030, TitleY: 850}, Atoms: image.Pt(left, 1010), AtomsApart: true, Note: Column{X: left, Room: 1030, TitleY: 1076}, NoteLines: 4,
		Rows: Column{X: 1110, Room: 1010, TitleY: 640}, RowStep: 84, Lacks: image.Pt(1110, 1252), RowsFoot: 1200, Strip: strip(true, 2),
	}
	g.Solids = Solids{Left: left, Label: 500, Each: 790, Drawing: 330, Step: 84, WhyTall: 124, Buttons: row(left, 1284, 2080, 100, 3)}
	g.Notes = notes(rect(left, drawingsTop, 2080, 1120), 280, 1284)
}

func (g *Geometry) matterTall() {
	const left, half, second = Side, 730, 830
	g.Phases = Phases{Key: Column{X: left, Room: sideRoom, TitleY: 186}, Apart: 70, Tiles: grid(rect(left, 212, sideRoom, 1726), 2, 3, 20)}
	g.Substance = Substance{
		Name: Column{X: left, Room: sideRoom, TitleY: 215}, Plot: rect(190, 250, 1370, 730), Band: rect(left, 1052, sideRoom, 84),
		Boxes: Column{X: left, Room: half, TitleY: 1168}, One: Column{X: second, Room: half, TitleY: 1226}, Two: Column{X: second, Room: half, TitleY: 1188},
		OneStep: 80, TwoStep: 112, UnitUnder: true, OneNote: Column{X: left, Room: half, TitleY: 1518}, TwoNote: Column{X: left, Room: half, TitleY: 1514}, Lowest: 1716, Strip: strip(false, 2),
	}
	foot := row(left, 1842, sideRoom, 100, 2)
	g.Setting = Setting{
		Title: Column{X: left, Room: sideRoom, TitleY: 222}, Typed: rect(left, 256, sideRoom, 150), RangeY: 470, Board: rect(left, 530, sideRoom, 620),
		Units: Column{X: left, Room: sideRoom, TitleY: 1230}, Then: Column{X: left, Room: sideRoom, TitleY: 1436}, Note: 1620, Leave: foot[0], Set: foot[1],
	}
	pair := row(left, 1036, sideRoom, 90, 2)
	g.Path = Path{
		Name: Column{X: left, Room: sideRoom, TitleY: 215}, Plot: rect(210, 250, 1350, 680), Cold: pair[0], Warm: pair[1], Box: Column{X: left, Room: half, TitleY: 1152},
		Figures: grid(rect(left, 1410, sideRoom, 90), 6, 1, 16), FiguresPx: KeyPx, Rows: Column{X: left, Room: sideRoom, TitleY: 1556}, WarmRows: 1530, Step: 66,
		Note: Column{X: second, Room: half, TitleY: 1182}, NotePx: AxisPx, Lowest: 1396, Strip: strip(false, 2), UpWordsDown: 170,
	}
	g.Shelves = shelves(rect(left, 142, sideRoom, 1796), AxisPx)
	g.Material = Material{
		Name: Column{X: left, Room: sideRoom, TitleY: underHead}, WordsY: 290, Lines: 4, Views: [2]image.Rectangle{rect(left, 500, 740, 560), rect(left+760, 500, 740, 560)},
		Atoms: image.Pt(left, 1118), Note: Column{X: left, Room: sideRoom, TitleY: 1118}, NoteLines: 3,
		Rows: Column{X: left, Room: sideRoom, TitleY: 1194}, RowStep: 64, Lacks: image.Pt(left, 1706), RowsFoot: 1668, Strip: strip(false, 2),
	}
	g.Solids = Solids{Left: left, Label: 330, Each: 585, Drawing: 420, Step: 108, WhyTall: 180, Buttons: row(left, 1842, sideRoom, 100, 3)}
	g.Notes = notes(rect(left, drawingsTop, sideRoom, 1680), 330, 1842)
}

// grid is places side by side in rows, apart from each other, that fill r.
func grid(r image.Rectangle, across, down, apart int) (out []image.Rectangle) {
	w, h := (r.Dx()-(across-1)*apart)/across, (r.Dy()-(down-1)*apart)/down
	for i := range across * down {
		out = append(out, rect(r.Min.X+i%across*(w+apart), r.Min.Y+i/across*(h+apart), w, h))
	}
	return out
}

func shelves(r image.Rectangle, px int) Shelves {
	const across, apart, head, nameDown, under = 4, 14, 52, 42, 12
	down := len(application.FamilyNames)
	s := Shelves{NamePx: px, Asks: image.Pt(r.Max.X, r.Min.Y+nameDown), Room: r.Dx()}
	tall := r.Dy() / down
	for i := range down {
		y := r.Min.Y + i*tall
		s.Names = append(s.Names, image.Pt(r.Min.X, y+nameDown))
		s.Tiles = append(s.Tiles, grid(rect(r.Min.X, y+head, r.Dx(), tall-head-under), across, 1, apart))
	}
	return s
}

func notes(r image.Rectangle, step, foot int) Notes {
	const words, apart, w, h, placeDown = 480, 20, 150, 100, 66
	n := Notes{Words: words, Earlier: rect(r.Min.X, foot, w, h), Later: rect(r.Max.X-w, foot, w, h), PlaceY: foot + placeDown}
	for y := r.Min.Y; y+step <= r.Max.Y; y += step {
		n.Rows = append(n.Rows, rect(r.Min.X, y, r.Dx(), step-apart))
	}
	return n
}

// Keys are the figures in Board with what takes the last one off. Signed adds the
// sign of a figure under nothing beside the point.
func (s Setting) Keys(signed bool) (out []keys.Key) {
	const across, down, apart = 3, 4, 20
	at := grid(s.Board, across, down, apart)
	for i, types := range []string{"7", "8", "9", "4", "5", "6", "1", "2", "3", ".", "0"} {
		k := keys.Key{Box: at[i], Types: types}
		if types == "." && signed {
			halves := grid(k.Box, 2, 1, apart)
			k.Box = halves[0]
			out = append(out, keys.Key{Box: halves[1], Types: "-"})
		}
		out = append(out, k)
	}
	return append(out, keys.Key{Box: at[len(at)-1], Does: keys.Delete, Label: "Delete"})
}

// Halves are two places side by side under a baseline, for a choice of two.
func (c Column) Halves() [2]image.Rectangle {
	const under, tall, apart = 26, 100, 20
	at := grid(rect(c.X, c.TitleY+under, c.Room, tall), 2, 1, apart)
	return [2]image.Rectangle{at[0], at[1]}
}
