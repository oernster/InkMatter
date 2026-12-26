package layout

import (
	"image"
	"testing"

	"remarkablepro-common/ui/atlas"

	"inkmatter/internal/application"
	"inkmatter/internal/domain/spectra"
)

// down is a column from its top with so many rows of a step.
func down(c atlas.Column, n, step int) image.Rectangle { return rect(c.X, c.TitleY, c.Room, n*step) }

// The parts of the pages of spectra stay apart and over the pager.
func TestThePartsOfSpectraStayApart(t *testing.T) {
	t.Parallel()
	for _, g := range both {
		name, s := string(g.Layout), g.Spectra
		page := image.Rect(atlas.Margin, atlas.HeadRule, g.Width-atlas.Margin, g.Pager.Earlier.Min.Y)
		apart(t, name+" list", page, s.Rows...)
		if len(s.Rows) != application.SpectraEach || s.Rows[len(s.Rows)-1].Max.Y > s.Ruler {
			t.Errorf("%s: %d rows end at %v", name, len(s.Rows), s.Rows[len(s.Rows)-1])
		}
		parts := []image.Rectangle{s.Strip, s.Chart, s.Hues}
		for _, c := range s.Lines {
			parts = append(parts, down(c, s.LineRows, LineStep))
		}
		if s.Words.Room > 0 {
			parts = append(parts, image.Rect(s.Words.X, s.Words.TitleY-atlas.LongPx, s.Words.X+s.Words.Room, s.Words.TitleY+(s.WordLines-1)*atlas.LongStep))
		}
		apart(t, name+" one", page, append(parts, rect(s.Note.X, s.Note.TitleY-atlas.LeastPx, s.Note.Room, s.NoteLines*atlas.LeastPx))...)

		every := append([]image.Rectangle{}, s.Jumps...)
		for _, c := range s.Every {
			every = append(every, down(c, s.EveryRows, s.EveryStep))
		}
		apart(t, name+" every line", page, every...)
		if len(s.Jumps) != int(spectra.Hues) || s.EveryRows*len(s.Every) != application.LinesEach {
			t.Errorf("%s: %d buttons over %d rows in %d columns", name, len(s.Jumps), s.EveryRows, len(s.Every))
		}
		match := append(boxes(s.Match.Keys(false)), s.Match.Typed)
		apart(t, name+" match", page, append(match, s.Found...)...)
	}
}
