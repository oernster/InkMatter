package paint

import (
	"image"
	"slices"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/solid"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/theme"
)

const (
	sans  = canvas.Sans
	start = canvas.Start
)

// tileView is how a solid shows where there is room for one drawing: a sheet from
// over it, since from a corner it is a line of balls.
func tileView(of application.Solid) view {
	if of.Shape == solid.Sheet {
		return squareOn
	}
	return fromCorner
}

// Material draws one material's page (FR-081 to FR-083). says is what came of
// asking for its article, empty for nothing.
func (p *Painter) Material(h worded.Head, of application.MaterialPage, says string) atlas.Drawn {
	s, at := p.head(h), p.g.Material
	s.matter(of)
	s.Press(at.Strip.Buttons[0], CompareMaterial, 1, "Compare")
	s.Press(at.Strip.Buttons[1], Everything, 0, atlas.EveryFigure, "All figures")
	s.ReadIt(at.Strip.Buttons[2], says)
	return s.Finish(h)
}

// matter draws all of a material's page but its buttons.
func (s *sheet) matter(of application.MaterialPage) {
	const inside, foot, captionUp, step, structureStep = 30, 90, 26, 44, 74
	at := s.g.Material
	s.heading(at.Name, of.Name, of.Formula)
	s.Passage(of.Words, image.Pt(at.Name.X, at.WordsY), at.Name.Room, at.Lines)
	if !of.Drawn {
		r := at.Views[0].Union(at.Views[1])
		s.Panel(r, 0, screens.ButtonEdge, theme.White, theme.Black)
		s.shape(r.Inset(inside), of.Solid, fromCorner)
	}
	for v, caption := range [2]string{fromCorner: "From a corner", squareOn: "Square on"} {
		if !of.Drawn {
			break
		}
		r := at.Views[v]
		s.Panel(r, 0, screens.ButtonEdge, theme.White, theme.Black)
		s.solid(image.Rect(r.Min.X+inside, r.Min.Y+inside, r.Max.X-inside, r.Max.Y-foot), of.Solid, view(v))
		s.StyledText(caption, r.Min.X+r.Dx()/2, r.Max.Y-captionUp, atlas.SmallPx, sans, theme.Black, canvas.Middle)
	}
	rows := of.Rows
	if at.Structure.Room > 0 {
		s.Rows(of.Built, at.Structure, at.Structure.TitleY, structureStep, at.Atoms.Y-step, atlas.LongPx)
	} else {
		rows = slices.Concat(of.Built, of.Rows)
	}
	end := s.atomsOf(at.Atoms, of.Atoms)
	note := at.Note
	if !at.AtomsApart {
		note.Room -= end - note.X
		note.X = end
	}
	s.Para(of.Note, image.Pt(note.X, note.TitleY), note.Room, at.NoteLines, atlas.AxisPx, step)
	first := at.Rows.TitleY
	if !at.AtomsApart { // the note may take more lines than one
		first += step * (len(s.Wrapped(of.Note, note.Room, at.NoteLines, atlas.AxisPx, sans)) - 1)
	}
	s.Rows(rows, at.Rows, first, at.RowStep, at.RowsFoot, atlas.LongPx)
	if of.Lacks != "" {
		s.Label(of.Lacks, at.Lacks, at.Rows.Room, atlas.LeastPx, sans, start)
	}
	s.steps(at.Strip, of.Place, of.Earlier, of.Later)
}

// Solids draws two materials side by side (FR-082).
func (p *Painter) Solids(h worded.Head, of application.MaterialsPage) atlas.Drawn {
	const (
		top, inset, nameDown, sortDown, ruleDown = 150, 60, 66, 116, 146
		down, inside, thin, noteUp               = 0.64, 20, 2, 18
		px, lineStep, whyLines, whyIn            = atlas.LongPx, 52, 2, 30
	)
	s, at := p.head(h), p.g.Solids
	left := func(i int) int { return at.Left + at.Label + i*at.Each }
	for i, m := range of.Solids {
		s.shape(screens.Rect(left(i)+inset, top, at.Each-inset-inset, at.Drawing), m, tileView(m))
		mid := left(i) + at.Each/2
		s.Shrunk(m.Name, image.Pt(mid, top+at.Drawing+nameDown), at.Each-inside, canvas.SansBold, canvas.Middle, atlas.TilePx, atlas.AxisPx)
		s.Label(of.Sorts[i], image.Pt(mid, top+at.Drawing+sortDown), at.Each-inside, atlas.SmallPx, sans, canvas.Middle)
	}
	y, right := top+at.Drawing+ruleDown, left(2)
	s.Fill(image.Rect(at.Left, y, right, y+screens.ButtonEdge), theme.Black)
	// The rows close up when there are many.
	foot := at.Buttons[0].Min.Y - atlas.LongStep
	whys := 0
	for _, r := range of.Rows {
		if r.Why != "" {
			whys++
		}
	}
	step := min(at.Step, (foot-y-whys*at.WhyTall)/max(1, len(of.Rows)-whys))
	if step < atlas.LongPx {
		s.Cut = append(s.Cut, "the rows of "+of.Solids[0].Name+" beside "+of.Solids[1].Name)
	}
	for _, r := range of.Rows {
		tall, base := step, y+int(down*float64(step))
		if r.Why != "" {
			tall = at.WhyTall
			base = y + tall/2 + screens.LabelDrop(px)
			room := at.Each + at.Each - whyIn
			lines := s.Wrapped(r.Why, room, whyLines, atlas.LabelPx, sans)
			s.Para(r.Why, image.Pt(left(0)+whyIn, y+(tall-(len(lines)-1)*lineStep)/2+screens.LabelDrop(px)), room, whyLines, atlas.LabelPx, lineStep)
		} else {
			for i, v := range r.Values {
				s.beneathComma(v, image.Pt(left(i)+at.Each/2, base), at.Each-inside, step)
			}
		}
		s.Shrunk(r.Label, image.Pt(at.Left, base), at.Label-inside, sans, start, px, atlas.LeastPx)
		y += tall
		s.Fill(image.Rect(at.Left, y, right, y+thin), theme.Line)
	}
	s.Label(of.Note, image.Pt(at.Left, at.Buttons[0].Min.Y-noteUp), right-at.Left, atlas.AxisPx, sans, start)
	for i, m := range of.Solids {
		s.Press(at.Buttons[i], AboutMaterial, m.At, m.Name, m.Formula)
	}
	s.Press(at.Buttons[2], CompareMaterial, 1, "Compare another", "Another")
	return s.Finish(h)
}

// beneathComma draws a figure with its condition after it, else under it where the
// two do not fit side by side.
func (s *sheet) beneathComma(words string, at image.Point, room, step int) {
	const under, needs = 38, 84
	figure, condition, conditioned := strings.Cut(words, ", ")
	const elsewhere = "conditions on its page"
	beside := s.WidthOf(words, atlas.LeastPx, canvas.SansBold) <= room
	if conditioned && !beside && s.WidthOf(condition, atlas.LeastPx, sans) > room {
		condition = elsewhere
	}
	if conditioned && !beside && step < needs {
		words = figure
	}
	if s.WidthOf(words, atlas.AxisPx, canvas.SansBold) <= room || !conditioned || step < needs {
		s.Shrunk(words, at, room, canvas.SansBold, canvas.Middle, atlas.LongPx, atlas.LeastPx)
		return
	}
	s.Shrunk(figure, at.Sub(image.Pt(0, under/2)), room, canvas.SansBold, canvas.Middle, atlas.LongPx, atlas.LeastPx)
	s.Shrunk(condition, at.Add(image.Pt(0, under/2)), room, sans, canvas.Middle, atlas.AxisPx, atlas.LeastPx)
}
