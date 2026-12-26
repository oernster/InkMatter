package layout

import (
	"image"

	"remarkablepro-common/ui/atlas"
)

// Crystals is where the parts of that subject's pages sit. The list's rows fill
// List, whose first Names are the compositions'. Forms fill Boxes side by side with
// what the figures are called at their left, else, where Over says so, over the
// figures; the words end at WordsFoot.
type Crystals struct {
	Title, Name atlas.Column
	List, Boxes image.Rectangle
	Names       int
	NamePx      int
	Folds       bool // a row of many forms takes two lines
	Labels      int
	Over        bool
	Step        int // the most from one figure to the next
	WordsFoot   int
}

func (g *Geometry) crystals() {
	const title, name, top = 194, 206, 226
	x, w := atlas.Margin, g.Room()
	g.Crystals = Crystals{Names: 450, NamePx: atlas.LabelPx, Labels: 340, Step: 72, Boxes: rect(x+340, 236, w-340, 400)}
	if !g.Wide() {
		x, w = atlas.Side, atlas.SideRoom
		g.Crystals = Crystals{Names: 390, NamePx: atlas.AxisPx, Folds: true, Over: true, Step: 118, Boxes: rect(x, 240, w, 560)}
	}
	c := &g.Crystals
	c.Title, c.Name = atlas.Column{X: x, Room: w, TitleY: title}, atlas.Column{X: x, Room: w, TitleY: name}
	c.List = image.Rect(x, top, x+w, g.ListFoot())
	c.WordsFoot = g.ListFoot() - tail
}

// tail is what the letters of a last line reach under it.
const tail = 12

// Line is a row of the list: where its composition's name goes and the box of each
// form.
type Line struct {
	Name  image.Rectangle
	Forms []image.Rectangle
}

// Lines are the rows of the list for compositions of so many forms.
func (c Crystals) Lines(forms []int) (out []Line) {
	const (
		apart, near = 12, 10
		many        = 4    // as many forms take two lines
		both        = 1.75 // of one line's height
	)
	shares := 0.0
	folds := func(n int) bool { return c.Folds && n >= many }
	for _, n := range forms {
		if folds(n) {
			shares += both
		} else {
			shares++
		}
	}
	each := float64(c.List.Dy()-apart*(len(forms)-1)) / shares
	y := float64(c.List.Min.Y)
	for _, n := range forms {
		tall, down := each, 1
		if folds(n) {
			tall, down = each*both, 2
		}
		r := image.Rect(c.List.Min.X+c.Names, int(y), c.List.Max.X, int(y+tall))
		out = append(out, Line{Name: image.Rect(c.List.Min.X, r.Min.Y, r.Min.X-near, r.Max.Y), Forms: atlas.Grid(r, (n+down-1)/down, down, near)[:n]})
		y += tall + apart
	}
	return out
}
