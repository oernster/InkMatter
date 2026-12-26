package layout

import (
	"image"
	"math"

	"remarkablepro-common/domain/surface"

	"inkmatter/internal/domain/elements"
)

// Front is the front page: the icon beside the app's name over its tagline, then
// the subjects' tiles.
type Front struct {
	Mark        image.Rectangle
	NameY, TagY int
	Tiles       []Tile
}

// Tile is a subject's: its drawing over its name's baseline.
type Tile struct {
	Box, Art image.Rectangle
	NameY    int
}

// front places the tiles of the approved drawing; tall is the part of a table's
// width its height may take.
func front(tall float64, boxes ...image.Rectangle) Front {
	const nameUp, side, room, wordsTall, down = 50, 60, 200, 150, 10
	f := Front{Mark: rect(64, 34, 170, 170), NameY: 128, TagY: 196}
	for _, b := range boxes {
		w := b.Dx() - side - side
		h := min(b.Dy()-room, int(float64(w)*tall))
		f.Tiles = append(f.Tiles, Tile{Box: b, Art: rect(b.Min.X+side, b.Min.Y+(b.Dy()-wordsTall-h)/2+down, w, h), NameY: b.Max.Y - nameUp})
	}
	return f
}

// Cells is a periodic table: its corner, the size of a cell and the space over
// the two rows beneath it.
type Cells struct {
	Left, Top   int
	Wide, Tall  float64
	Gap         float64
	Number, Low int // baselines from a cell's top: its number's and its last line's
	Symbol      int
}

// CellsIn is a table that fills r.
func CellsIn(r image.Rectangle) Cells {
	const gap = 0.4 // of a cell
	tall := float64(r.Dy()) / (elements.Rows + gap)
	return Cells{Left: r.Min.X, Top: r.Min.Y, Wide: float64(r.Dx()) / elements.Columns, Tall: tall, Gap: gap * tall}
}

// Cell is the place of a cell by its column and row from 1.
func (c Cells) Cell(column, row int) image.Rectangle {
	down := 0.0
	if row > elements.Periods {
		down = c.Gap
	}
	x := func(i int) int { return c.Left + int(math.Round(float64(i)*c.Wide)) }
	y := func(i int) int { return c.Top + int(math.Round(float64(i)*c.Tall+down)) }
	return image.Rect(x(column-1), y(row-1), x(column), y(row))
}

// Buttons are a big button over two halves.
type Buttons struct{ Whole, First, Second image.Rectangle }

const between = 24 // two buttons

func buttons(x, y, w, h int) Buttons {
	half := (w - between) / 2
	return Buttons{rect(x, y, w, h), rect(x, y+h+between, half, h), rect(x+half+between, y+h+between, half, h)}
}

// row are n buttons side by side.
func row(x, y, w, h, n int) (out []image.Rectangle) {
	each := (w - (n-1)*between) / n
	for i := range n {
		out = append(out, rect(x+i*(each+between), y, each, h))
	}
	return out
}

// Table is the periodic table's page: the key stands in the space at its top and
// what is chosen goes under it.
type Table struct {
	Cells   Cells
	Key     image.Rectangle
	KeyStep int
	KeyPx   int
	Strip   Column
	Buttons Buttons
	// Note is the first baseline of the line about the key.
	Note     image.Point
	NoteRoom int
}

// keyRoom is the space over the d block: from the third column to the twelfth and
// down to the fourth period.
func (c Cells) keyRoom() image.Rectangle {
	const firstColumn, lastColumn, periods, side = 3, 12, 3, 40
	r := c.Cell(firstColumn, 1).Union(c.Cell(lastColumn, periods))
	r.Min.X += side
	return r
}

// Element is one element's page. Rows may start no higher than RowsTop and end by
// RowsFoot.
type Element struct {
	Name              Column
	WordsY, Lines     int
	Drawing           image.Rectangle
	Outer             int // the radius of the last shell
	NoteAt            image.Point
	NoteRoom          int
	Nature            Column
	RowsTop, RowsFoot int
	Earlier, Later    image.Rectangle
	PlaceY            int
	Nuclides, Compare image.Rectangle
	Read              image.Rectangle
}

// Compare is the page of two elements: Label is how much of a row its name takes
// and Each how wide a value's column is; a bar is BarDown under its value and a
// remark under the bar RemarkDown from its foot.
type Compare struct {
	Left, Top, Label, Each, Apart, Step int
	BarDown, RemarkDown, RemarkLines    int
	UnitBeside                          bool
	Note                                image.Point
	NoteRoom                            int
	Buttons                             []image.Rectangle
}

// Isometric is how the towers stand: Side is a cell's, Slab how thick a nuclide
// is, Slope how steeply the table lies and Pitch how many cells apart its rows
// are. Symbol is the size of the symbols, 0 for none.
type Isometric struct {
	X, Y, Side, Slab, Slope, Pitch, Line float64
	Symbol                               int
}

// Towers is the towers' page. Its key is in two parts.
type Towers struct {
	Stand       Isometric
	Count       Column
	Keys        [2]Column
	Steps       [2]int
	Note        image.Point
	NoteRoom    int
	Lines       int
	Whole, Pick image.Rectangle
}

// Chart is the whole chart's page.
type Chart struct {
	Box      image.Rectangle
	Count    Column
	Coloured image.Point
	Keys     [2]Column
	Split    int // how many of the key are in its first part
	KeyStep  int
	Hint     Column
	Pick     image.Rectangle
	Note     Column // Room is 0 where there is no room for it
}

// Plot is where the squares go on the chart, inside its axes' figures.
func (c Chart) Plot() image.Rectangle {
	const left, top, right, foot = 90, 40, 30, 80
	return image.Rect(c.Box.Min.X+left, c.Box.Min.Y+top, c.Box.Max.X-right, c.Box.Max.Y-foot)
}

// ChartWide and ChartTall are how many neutrons and protons the chart has room
// for.
const (
	ChartWide = 180
	ChartTall = 120
)

// Nuclide is one nuclide's page. Turns has the arrows between nuclides with the
// place between them; Mover the arrows between times.
type Nuclide struct {
	Name           Column
	WordsY, Lines  int
	Curve          image.Rectangle
	Mover, Turns   image.Rectangle
	ArrowW         int
	ChanceY        int
	Rows           Column // TitleY is the highest they start
	RowsFoot       int
	RowStep        int
	Chart, Element image.Rectangle
	Read           image.Rectangle
}

// Plot is where the curve goes inside its box.
func (n Nuclide) Plot() image.Rectangle {
	const left, top, right, foot = 130, 90, 50, 130
	return image.Rect(n.Curve.Min.X+left, n.Curve.Min.Y+top, n.Curve.Max.X-right, n.Curve.Max.Y-foot)
}

// Ends are the places of an arrow at each end of r.
func Ends(r image.Rectangle, w int) (left, right image.Rectangle) {
	return image.Rect(r.Min.X, r.Min.Y, r.Min.X+w, r.Max.Y), image.Rect(r.Max.X-w, r.Min.Y, r.Max.X, r.Max.Y)
}

// Region is the closer look: ten by eight nuclides with the one chosen beside
// them.
type Region struct {
	Corner                image.Point
	Wide, Tall            int
	Chosen                Column
	MadeY, RowsY, RowStep int
	RowPx                 int
	About, Whole          image.Rectangle
	Up, Down, Left, Right image.Rectangle
	Key                   image.Point
	KeyTo                 int
}

// Cell is a nuclide's square, across and down from 0.
func (r Region) Cell(across, down int) image.Rectangle {
	return rect(r.Corner.X+across*r.Wide, r.Corner.Y+down*r.Tall, r.Wide, r.Tall)
}

func (r *Region) arrows(middle, top int) {
	const w, h, apart, step = 150, 120, 20, 140
	r.Up, r.Down = rect(middle-w/2, top, w, h), rect(middle-w/2, top+2*step, w, h)
	r.Left, r.Right = rect(middle-w-w/2-apart, top+step, w, h), rect(middle+w/2+apart, top+step, w, h)
}

func landscape() Geometry {
	g := base(surface.Landscape)
	g.Front = front(0.72, rect(40, 250, 1028, 1180), rect(1092, 250, 1028, 1180))
	g.Table = Table{
		Cells: Cells{Left: 40, Top: 150, Wide: 2080.0 / elements.Columns, Tall: 96, Gap: 22, Number: 31, Symbol: 46, Low: 82}, KeyStep: 54, KeyPx: KeyPx,
		Strip: Column{X: 40, TitleY: 1128, Room: 1020}, Buttons: buttons(1110, 1070, 1010, 100), Note: image.Pt(1110, 1348), NoteRoom: 1010,
	}
	g.Table.Key = g.Table.Cells.keyRoom()
	across := row(810, 1284, 1310, 100, 3)
	g.Element = Element{
		Name: Column{X: 810, Room: 1310, TitleY: 214}, WordsY: 286, Lines: 4, Drawing: rect(40, 150, 720, 660), Outer: 300,
		NoteAt: image.Pt(40, 860), NoteRoom: 720, Nature: Column{X: 40, Room: 720, TitleY: 1010}, RowsTop: 544, RowsFoot: 1262,
		Earlier: rect(40, 1284, 150, 100), Later: rect(610, 1284, 150, 100), PlaceY: 1350, Nuclides: across[0], Compare: across[1], Read: across[2],
	}
	g.Compare = Compare{Left: 40, Top: 160, Label: 640, Each: 700, Apart: 20, Step: 110, BarDown: 14, RemarkDown: 28, RemarkLines: 1, UnitBeside: true, Note: image.Pt(40, 1210), NoteRoom: 2080, Buttons: row(40, 1280, 2080, 100, 3)}
	g.Towers = Towers{
		Stand: Isometric{X: 960, Y: 214, Side: 64, Slab: 2.3, Slope: 0.5, Pitch: 1.7, Line: 3, Symbol: LeastPx}, Count: Column{X: 40, TitleY: 204, Room: 700},
		Keys: [2]Column{{X: 1520, TitleY: 200, Room: 600}, {X: 1520, TitleY: 1134, Room: 600}}, Steps: [2]int{52, 48},
		Note: image.Pt(40, 1064), NoteRoom: 640, Lines: 4, Whole: rect(40, 1310, 640, 96), Pick: rect(1480, 1310, 640, 96),
	}
	g.Upright = Upright{
		Most: []int{19, 38}, Narrow: rect(50, 150, 1390, 1239), Wide: rect(50, 250, 2080, 1019), Side: 440, Part: 220, Room: 540,
		By:     Beside{Name: Column{X: 1500, Room: 620, TitleY: 220}, Chart: rect(1500, 1053, 620, 96), Element: rect(1500, 1173, 620, 96), Earlier: rect(1500, 1293, 140, 96), Later: rect(1980, 1293, 140, 96)},
		Around: Beside{Name: Column{X: 50, Room: 2070, TitleY: 212}, Earlier: rect(40, 1293, 140, 96), Later: rect(460, 1293, 140, 96), Chart: rect(640, 1293, 500, 96), Element: rect(1170, 1293, 950, 96)},
	}
	g.Chart = Chart{
		Box: rect(40, 150, 1380, 1110), Count: Column{X: 1460, Room: 660, TitleY: 204}, Coloured: image.Pt(1460, 262),
		Keys: [2]Column{{X: 1460, Room: 660, TitleY: 346}, {}}, Split: 9, KeyStep: 70, Hint: Column{X: 1460, Room: 660, TitleY: 998},
		Pick: rect(1460, 1160, 660, 100), Note: Column{X: 40, Room: 2080, TitleY: 1324},
	}
	g.Region = Region{
		Corner: image.Pt(130, 150), Wide: 138, Tall: 128, Chosen: Column{X: 1540, Room: 580, TitleY: 214}, MadeY: 280, RowsY: 357, RowStep: 74, RowPx: LongPx,
		About: rect(1540, 570, 580, 100), Whole: rect(1540, 1190, 580, 100), Key: image.Pt(130, 1320), KeyTo: 1530,
	}
	g.Region.arrows(1845, 740)
	pair := row(1270, 1280, 850, 100, 2)
	g.Nuclide = Nuclide{
		Name: Column{X: 1270, Room: 850, TitleY: 214}, WordsY: 286, Lines: 5, Curve: rect(40, 150, 1180, 860), Mover: rect(40, 1036, 1180, 100), Turns: rect(40, 1280, 1180, 100), ArrowW: 150,
		ChanceY: 1204, Rows: Column{X: 1270, Room: 850, TitleY: 490}, RowsFoot: 1080, RowStep: 74, Read: rect(1270, 1100, 850, 100), Chart: pair[0], Element: pair[1],
	}
	return g
}

func portrait() Geometry {
	g := base(surface.Portrait)
	const room = 1500
	g.Front = front(0.42, rect(40, 250, 1540, 850), rect(40, 1124, 1540, 850))
	g.Table = Table{
		Cells: Cells{Left: 40, Top: 150, Wide: 1540.0 / elements.Columns, Tall: 118, Gap: 22, Number: 31, Symbol: 40, Low: 109}, KeyStep: 64, KeyPx: AppNamePx,
		Strip: Column{X: Side, TitleY: 1392, Room: room}, Buttons: buttons(Side, 1690, room, 100), Note: image.Pt(Side, 1274), NoteRoom: room,
	}
	g.Table.Key = g.Table.Cells.keyRoom()
	low := row(Side, 1842, room, 96, 2)
	g.Element = Element{
		Name: Column{X: Side, Room: room, TitleY: 214}, WordsY: 284, Lines: 4, Drawing: rect(Side, 500, 640, 540), Outer: 250,
		NoteAt: image.Pt(750, 890), NoteRoom: 810, Nature: Column{X: 750, Room: 810, TitleY: 546}, RowsTop: 1094, RowsFoot: 1706,
		Earlier: rect(Side, 1726, 130, 96), Later: rect(480, 1726, 130, 96), PlaceY: 1790, Nuclides: rect(650, 1726, 910, 96), Compare: low[0], Read: low[1],
	}
	g.Compare = Compare{Left: Side, Top: 170, Label: 400, Each: 545, Apart: 10, Step: 164, BarDown: 18, RemarkDown: 46, RemarkLines: 2, Note: image.Pt(Side, 1690), NoteRoom: room, Buttons: row(Side, 1810, room, 100, 3)}
	g.Towers = Towers{
		Stand: Isometric{X: 770, Y: 330, Side: 50, Slab: 2, Slope: 0.62, Pitch: 1.8, Line: 3, Symbol: LeastPx}, Count: Column{X: Side, TitleY: 204, Room: room},
		Keys: [2]Column{{X: Side, TitleY: 1560, Room: 720}, {X: 840, TitleY: 1560, Room: 720}}, Steps: [2]int{60, 60},
		Note: image.Pt(Side, 1440), NoteRoom: room, Lines: 2, Whole: rect(60, 1846, 738, 96), Pick: rect(822, 1846, 738, 96),
	}
	g.Upright = Upright{
		Most: []int{24}, Narrow: rect(50, 150, 850, 1779), Wide: rect(50, 250, 1530, 1559), Side: 340, Part: 250, Room: 480,
		By:     Beside{Name: Column{X: 980, Room: 580, TitleY: 220}, Chart: rect(980, 1593, 580, 96), Element: rect(980, 1713, 580, 96), Earlier: rect(980, 1833, 140, 96), Later: rect(1420, 1833, 140, 96)},
		Around: Beside{Name: Column{X: 50, Room: 1530, TitleY: 212}, Earlier: rect(40, 1833, 140, 96), Later: rect(460, 1833, 140, 96), Chart: rect(640, 1833, 350, 96), Element: rect(1020, 1833, 560, 96)},
	}
	g.Chart = Chart{
		Box: rect(Side, 150, room, 1140), Count: Column{X: Side, Room: 800, TitleY: 1366}, Coloured: image.Pt(1096, 1366),
		Keys: [2]Column{{X: Side, Room: 720, TitleY: 1446}, {X: 840, Room: 720, TitleY: 1446}}, Split: 5, KeyStep: 66, Hint: Column{X: Side, Room: room, TitleY: 1790},
		Pick: rect(Side, 1830, room, 100),
	}
	g.Region = Region{
		Corner: image.Pt(130, 150), Wide: 143, Tall: 122, Chosen: Column{X: Side, Room: 860, TitleY: 1310}, MadeY: 1370, RowsY: 1450, RowStep: 74, RowPx: FigurePx,
		About: rect(Side, 1672, 418, 100), Whole: rect(502, 1672, 418, 100), Key: image.Pt(Side, 1830), KeyTo: 1560,
	}
	g.Region.arrows(1260, 1290)
	three := row(Side, 1814, room, 96, 3)
	g.Nuclide = Nuclide{
		Name: Column{X: Side, Room: room, TitleY: 214}, WordsY: 286, Lines: 3, Curve: rect(Side, 440, room, 600), Mover: rect(Side, 1062, room, 100), Turns: rect(Side, 1700, room, 90), ArrowW: 150,
		ChanceY: 1214, Rows: Column{X: Side, Room: room, TitleY: 1294}, RowsFoot: 1682, RowStep: 66, Chart: three[0], Element: three[1], Read: three[2],
	}
	return g
}
