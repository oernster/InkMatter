package layout

import (
	"image"
	"slices"
	"testing"

	"remarkablepro-common/ui/atlas"

	"inkmatter/internal/domain/superconductors"
)

// The rows of the lists on a scale stand under one another, clear of the pictures,
// the choices and the controls along the foot, in both layouts.
func TestTheListsOnAScaleStayApart(t *testing.T) {
	t.Parallel()
	for _, g := range both {
		name := string(g.Layout)
		page := image.Rect(atlas.Side, 0, g.Width-atlas.Margin, g.Foot())
		if g.Wide() {
			page.Min.X = atlas.Margin
		}
		rows := func(s Scaled) (out []image.Rectangle) {
			for i := range s.Rows {
				out = append(out, s.Row(i))
			}
			return out
		}
		of := g.Superconductors
		apart(t, name+" superconductors", page, append(append(rows(of.List), of.Picks...), g.Pager.Earlier, g.Pager.Later, g.Pager.Rest)...)
		apart(t, name+" years", page, of.Years, g.Pager.Earlier, g.Pager.Later, g.Pager.Rest)
		apart(t, name+" conductors", page, append(rows(g.Electromagnetism.Conductors), g.Pager.Earlier, g.Pager.Later, g.Pager.Rest)...)
		apart(t, name+" magnets", page, append(slices.Clone(g.Electromagnetism.Kinds), append(rows(g.Electromagnetism.Magnets), g.Pager.Earlier, g.Pager.Later, g.Pager.Rest)...)...)
	}
	if SuperconductorFamilies != superconductors.Families {
		t.Error("there is a family that cannot be picked")
	}
}
