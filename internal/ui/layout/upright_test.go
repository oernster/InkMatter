package layout

import (
	"image"
	"testing"

	"remarkablepro-common/ui/atlas"
)

// mostNuclides is more than any element has.
const mostNuclides = 60

// towers runs a test over a tower of every height in both layouts.
func towers(test func(g Geometry, n int, of OneTower)) {
	for _, g := range both {
		for n := 1; n <= mostNuclides; n++ {
			test(g, n, g.Tower(n))
		}
	}
}

// FR-050: every slab has its place, filled from the lightest; the pieces stay
// apart from one another and from the buttons.
func TestATowerStandsInItsPlace(t *testing.T) {
	t.Parallel()
	towers(func(g Geometry, n int, of OneTower) {
		page := image.Rect(atlas.Margin, atlas.HeadRule, g.Width-atlas.Margin, g.Foot())
		places := []image.Rectangle{of.Words.Earlier, of.Words.Later, of.Words.Chart, of.Words.Element}
		slabs := 0
		for _, p := range of.Pieces {
			if p.From != slabs {
				t.Errorf("%s: a piece of %d starts at %d, not %d", g.Layout, n, p.From, slabs)
			}
			slabs += p.Many
			places = append(places, p.Area())
		}
		if slabs != n {
			t.Errorf("%s: %d slabs of %d", g.Layout, slabs, n)
		}
		apart(t, string(g.Layout)+" tower", page, places...)
	})
	for _, c := range []struct{ n, landscape, portrait int }{{14, 1, 1}, {31, 2, 2}, {47, 3, 2}} {
		if l, p := len(Landscape.Tower(c.n).Pieces), len(Portrait.Tower(c.n).Pieces); l != c.landscape || p != c.portrait {
			t.Errorf("%d nuclides stand in %d and %d pieces", c.n, l, p)
		}
	}
}

// FR-050: the middle of each face of a slab and of its words answers for it; the
// top, the ground before it and the space between pieces do not.
func TestASlabIsTappedWhereItIsDrawn(t *testing.T) {
	t.Parallel()
	middle := func(shape []Point) image.Point {
		var x, y float64
		for _, p := range shape {
			x, y = x+p[0], y+p[1]
		}
		return image.Pt(int(x)/len(shape), int(y)/len(shape))
	}
	towers(func(g Geometry, n int, of OneTower) {
		for _, p := range of.Pieces {
			for i := range p.Many {
				from, to := p.Words(i)
				for _, at := range []image.Point{middle(p.Left(i, i+1)), middle(p.Right(i, i+1)), middle([]Point{from, to})} {
					if got, ok := of.SlabAt(at); !ok || got != p.From+i {
						t.Errorf("%s, %d nuclides: slab %d answers as %d, %v", g.Layout, n, p.From+i, got, ok)
					}
				}
			}
			for _, at := range []image.Point{middle(p.Top()), image.Pt(int(p.X)+1, int(p.Foot)-1), image.Pt(int(p.X)-1, int(p.Foot)-1)} {
				if got, ok := of.SlabAt(at); ok {
					t.Errorf("%s, %d nuclides: %v answers as slab %d", g.Layout, n, at, got)
				}
			}
		}
	})
}
