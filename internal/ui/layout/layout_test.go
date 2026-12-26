package layout

import (
	"image"
	"slices"
	"testing"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/keys"

	"inkmatter/internal/application"
	"inkmatter/internal/domain/elements"
)

var both = []Geometry{Landscape, Portrait}

// apart fails when any two of the places named overlap or one leaves within.
func apart(t *testing.T, screen string, within image.Rectangle, places ...image.Rectangle) {
	t.Helper()
	for i, r := range places {
		if r.Empty() || !r.In(within) {
			t.Errorf("%s: place %d at %v leaves %v", screen, i, r, within)
		}
		for j, o := range places[:i] {
			if r.Overlaps(o) {
				t.Errorf("%s: places %d at %v and %d at %v overlap", screen, j, o, i, r)
			}
		}
	}
}

func boxes(board []keys.Key) (out []image.Rectangle) {
	for _, k := range board {
		out = append(out, k.Box)
	}
	return out
}

// Nothing on a screen lies on anything else or on the controls along the foot.
func TestThePartsOfEachScreenStayApart(t *testing.T) {
	t.Parallel()
	for _, g := range both {
		name := string(g.Layout)
		page := image.Rect(Margin, 0, g.Width-Margin, g.Foot())
		body := image.Rect(Margin, HeadRule, g.Width-Margin, g.NavRule)
		bar := []image.Rectangle{g.Reader.StoryBack, g.Reader.StoryNext}

		tiles := []image.Rectangle{g.Front.Mark}
		for _, f := range g.Front.Tiles {
			tiles = append(tiles, f.Box)
			if !f.Art.In(f.Box) || f.NameY > f.Box.Max.Y || f.NameY < f.Art.Max.Y {
				t.Errorf("%s: a tile's parts leave it", name)
			}
		}
		apart(t, name+" front", image.Rect(Margin, 0, g.Width-Margin, g.NavRule), tiles...)
		if len(g.Front.Tiles) != len(application.Subjects) {
			t.Errorf("%s: %d tiles", name, len(g.Front.Tiles))
		}

		of := g.Table
		table := []image.Rectangle{g.Icon, of.Key, of.Buttons.Whole, of.Buttons.First, of.Buttons.Second}
		for z := range elements.Count {
			column, row := elements.Place(z + 1)
			table = append(table, of.Cells.Cell(column, row))
		}
		apart(t, name+" table", page, table...)

		e := g.Element
		apart(t, name+" element", page, g.Icon, e.Drawing, e.Earlier, e.Later, e.Nuclides, e.Compare, e.Read)
		apart(t, name+" compared", page, append(slices.Clone(g.Compare.Buttons), g.Icon)...)
		apart(t, name+" towers", page, g.Icon, g.Towers.Whole, g.Towers.Pick)
		apart(t, name+" chart", page, g.Icon, g.Chart.Box, g.Chart.Pick)
		if !g.Chart.Plot().In(g.Chart.Box) {
			t.Errorf("%s: the chart leaves its box", name)
		}

		r := g.Region
		region := []image.Rectangle{g.Icon, r.About, r.Whole, r.Up, r.Down, r.Left, r.Right}
		for i := range application.RegionWide * application.RegionTall {
			region = append(region, r.Cell(i%application.RegionWide, i/application.RegionWide))
		}
		apart(t, name+" region", page, region...)

		n := g.Nuclide
		apart(t, name+" nuclide", page, g.Icon, n.Curve, n.Mover, n.Turns, n.Chart, n.Element, n.Read)
		if !n.Plot().In(n.Curve) {
			t.Errorf("%s: the curve leaves its box", name)
		}
		for _, bar := range []image.Rectangle{n.Mover, n.Turns} {
			left, right := Ends(bar, n.ArrowW)
			apart(t, name+" arrows", bar, left, right)
		}

		apart(t, name+" bookmarks", body, slices.Concat([]image.Rectangle{g.Lists.Action}, g.Lists.Rows, bar)...)
		apart(t, name+" find", body, slices.Concat([]image.Rectangle{g.Lists.Typed}, g.Lists.Found, boxes(g.Lists.Keys), bar)...)
		apart(t, name+" show", body, append(slices.Clone(g.Lists.Shades), g.Reader.StoryBack)...)
		if len(g.Lists.Shades) != int(elements.Properties) {
			t.Errorf("%s: %d buttons for %d properties", name, len(g.Lists.Shades), elements.Properties)
		}
		if !g.MenuControl.In(image.Rect(0, g.NavRule, g.Width, g.Height)) {
			t.Errorf("%s: the menu's button is at %v", name, g.MenuControl)
		}
	}
	if For(surface.Portrait).Wide() || !For(surface.Landscape).Wide() {
		t.Error("the layouts are the wrong way round")
	}
}

// Every key enters or does something of its own.
func TestEveryKeyAnswers(t *testing.T) {
	t.Parallel()
	type answer struct {
		types string
		does  keys.Doing
	}
	for _, g := range both {
		seen := map[answer]bool{}
		for _, k := range g.Lists.Keys {
			a := answer{k.Types, k.Does}
			if seen[a] || k.Types == "" && (k.Does == keys.Typing || k.Label == "") {
				t.Errorf("%s: the key %+v", g.Layout, k)
			}
			seen[a] = true
		}
	}
}

// NFR-LEGIBLE-001: sentences, buttons and figures are 44 px or more; nothing is
// under 30.
func TestTheSizesOfTheWords(t *testing.T) {
	t.Parallel()
	const read, least = 44, 30
	if min(ReadPx, NamePx, TitlePx, FigurePx, LongPx) < read || Landscape.Region.RowPx < read || Portrait.Region.RowPx < read {
		t.Error("something read is too small")
	}
	if min(LabelPx, SmallPx, KeyPx, AxisPx, AppNamePx, LeastPx) < least {
		t.Error("a label is too small")
	}
}
