package layout

import (
	"image"
	"math"

	"remarkablepro-common/ui/atlas"
)

// Beside is where the words and the buttons of one tower's page go.
type Beside struct {
	Name                           atlas.Column
	Earlier, Later, Chart, Element image.Rectangle
}

// Upright is how one element's tower stands on a page of its own (FR-050). Most is
// how many nuclides one piece holds with the words beside it, how many two and so
// on; a tower of more stands across the page with the words over and under it.
// Side is how wide a tower of one piece may be, Part how wide each of several is
// and Room how far a slab's words may reach.
type Upright struct {
	Most             []int
	Narrow, Wide     image.Rectangle // where the pieces stand
	Side, Part, Room float64
	By, Around       Beside
}

// The thickness of a slab: room for its words at least and no more than looks like
// one.
const (
	LeastSlab = 54
	mostSlab  = 84
	fullSlab  = 56 // what a tower of one piece leaves for each before its side
)

// toWords is from a slab to its words.
const toWords = 20

// slope is how steeply the slabs' edges rise: at thirty degrees.
var slope = math.Tan(math.Pi / 6)

// Piece is a part of a tower: From is the first of its slabs among the tower's.
// The corner nearest the reader stands at the foot.
type Piece struct {
	From, Many              int
	X, Foot                 float64
	Side, Slab, Rise, Reach float64
}

// OneTower is where one element's tower goes. ByIt is whether the words are beside
// it.
type OneTower struct {
	Pieces []Piece
	Px     int // of the slabs' words
	Words  Beside
	ByIt   bool
}

// Tower places a tower of n slabs.
func (g Geometry) Tower(n int) OneTower {
	const between = 20 // a slab's words and the next piece
	u := g.Upright
	pieces := 1
	for _, most := range u.Most {
		if n > most {
			pieces++
		}
	}
	out := OneTower{Px: atlas.LongPx, ByIt: pieces <= len(u.Most), Words: u.Around}
	in := u.Wide
	if out.ByIt {
		in, out.Words = u.Narrow, u.By
	}
	each, side := (n+pieces-1)/pieces, u.Part
	if pieces == 1 {
		out.Px, side = atlas.FigurePx, min(u.Side, float64(in.Dy()-n*fullSlab)/slope)
	}
	column := float64(in.Dx()) / float64(pieces)
	slab := min(mostSlab, (float64(in.Dy())-side*slope)/float64(each))
	reach := min(column-side-toWords-between, u.Room)
	for i := range pieces {
		from := i * each
		out.Pieces = append(out.Pieces, Piece{
			From: from, Many: min(each, n-from), X: float64(in.Min.X) + float64(i)*column, Foot: float64(in.Max.Y),
			Side: side, Slab: slab, Rise: side / 2 * slope, Reach: reach,
		})
	}
	return out
}

// Left and Right are the two faces of the slabs from one up to another, counted
// from 0 at the foot; Top is the piece's top.
func (p Piece) Left(from, to int) []Point {
	low, high, half := p.up(from), p.up(to), p.Side/2
	return []Point{{p.X, low - p.Rise}, {p.X + half, low}, {p.X + half, high}, {p.X, high - p.Rise}}
}

func (p Piece) Right(from, to int) []Point {
	low, high, half := p.up(from), p.up(to), p.Side/2
	return []Point{{p.X + half, low}, {p.X + p.Side, low - p.Rise}, {p.X + p.Side, high - p.Rise}, {p.X + half, high}}
}

func (p Piece) Top() []Point {
	top, half := p.up(p.Many), p.Side/2
	return []Point{{p.X, top - p.Rise}, {p.X + half, top}, {p.X + p.Side, top - p.Rise}, {p.X + half, top - 2*p.Rise}}
}

// Crown is the middle of the top.
func (p Piece) Crown() Point { return Point{p.X + p.Side/2, p.up(p.Many) - p.Rise} }

// up is how high the slab's foot is at the corner nearest the reader.
func (p Piece) up(slab int) float64 { return p.Foot - float64(slab)*p.Slab }

// Words is the middle of the line for a slab's words, from its start to its end.
func (p Piece) Words(slab int) (from, to Point) {
	y := (p.up(slab)+p.up(slab+1))/2 - p.Rise
	return Point{p.X + p.Side + toWords, y}, Point{p.X + p.Side + toWords + p.Reach, y}
}

// Area is all the piece takes with its words.
func (p Piece) Area() image.Rectangle {
	return image.Rect(int(p.X), int(p.up(p.Many)-2*p.Rise), int(p.X+p.Side+toWords+p.Reach), int(p.Foot))
}

// SlabAt is the slab a pixel is on, by its face or by its words; false for none.
func (p Piece) SlabAt(at image.Point) (slab int, ok bool) {
	x, half := float64(at.X)-p.X, p.Side/2
	if x < 0 || x > p.Side+toWords+p.Reach {
		return 0, false
	}
	drop := p.Rise
	if x < p.Side {
		drop *= math.Abs(x-half) / half
	}
	slab = int(math.Floor((p.Foot - float64(at.Y) - drop) / p.Slab))
	return slab, slab >= 0 && slab < p.Many
}

// SlabAt is the tower's slab at a pixel; false for none.
func (t OneTower) SlabAt(at image.Point) (int, bool) {
	for _, p := range t.Pieces {
		if slab, ok := p.SlabAt(at); ok {
			return p.From + slab, true
		}
	}
	return 0, false
}
