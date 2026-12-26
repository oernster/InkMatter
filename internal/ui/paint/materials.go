package paint

import (
	"image"
	"slices"
	"strings"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkmatter/internal/application"
	"inkmatter/internal/domain/materials"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/theme"
)

const (
	sans  = canvas.Sans
	start = canvas.Start
)

// tileView is how a solid shows where there is room for one drawing: a sheet from
// over it, since from a corner it is a line of balls.
func tileView(of application.Solid) view {
	if of.Shape == materials.Sheet {
		return squareOn
	}
	return fromCorner
}

// Shelves draws every material by family, else with the question that the next one
// tapped answers (FR-080).
func (p *Painter) Shelves(h application.Head, of application.ShelvesPage) Drawn {
	const side, top, foot, nameUp, inside, apart = 14, 10, 64, 18, 8, 40
	s, at := p.head(h), p.g.Shelves
	for i, shelf := range of.Shelves {
		from := at.Names[i]
		end := s.StyledText(shelf.Name, from.X, from.Y, layout.LabelPx, canvas.SansBold, theme.Black, start)
		if i == 0 && of.Asks != "" {
			s.shrunk(of.Asks, at.Asks, at.Asks.X-end-apart, canvas.SansBold, canvas.End, layout.FigurePx, layout.LongPx)
		}
		for j, m := range shelf.Of {
			r := at.Tiles[i][j]
			s.Panel(r, 0, screens.ButtonEdge, theme.White, theme.Black)
			s.shrunk(m.Name, image.Pt(r.Min.X+r.Dx()/2, r.Max.Y-nameUp), r.Dx()-inside-inside, sans, canvas.Middle, at.NamePx, layout.AxisPx)
			s.solid(image.Rect(r.Min.X+side, r.Min.Y+top, r.Max.X-side, r.Max.Y-foot), m, tileView(m))
			s.Spot(r, OpenMaterial, m.At)
		}
	}
	if of.Asks != "" {
		return s.controls(h, contents, goBack)
	}
	return s.foot(h)
}

// Material draws one material's page (FR-081 to FR-083). says is what came of
// asking for its article, empty for nothing.
func (p *Painter) Material(h application.Head, of application.MaterialPage, says string) Drawn {
	const inside, foot, captionUp, step, structureStep = 30, 90, 26, 44, 74
	s, at := p.head(h), p.g.Material
	s.heading(at.Name, of.Name, of.Formula)
	s.passage(of.Words, image.Pt(at.Name.X, at.WordsY), at.Name.Room, at.Lines)
	for v, caption := range [2]string{fromCorner: "From a corner", squareOn: "Square on"} {
		r := at.Views[v]
		s.Panel(r, 0, screens.ButtonEdge, theme.White, theme.Black)
		s.solid(image.Rect(r.Min.X+inside, r.Min.Y+inside, r.Max.X-inside, r.Max.Y-foot), of.Solid, view(v))
		s.StyledText(caption, r.Min.X+r.Dx()/2, r.Max.Y-captionUp, layout.SmallPx, sans, theme.Black, canvas.Middle)
	}
	rows := of.Rows
	if at.Structure.Room > 0 {
		s.rows(of.Built, at.Structure, at.Structure.TitleY, structureStep, at.Atoms.Y-step, layout.LongPx)
	} else {
		rows = slices.Concat(of.Built, of.Rows)
	}
	end := s.atomsOf(at.Atoms, of.Atoms)
	note := at.Note
	if !at.AtomsApart {
		note.Room -= end - note.X
		note.X = end
	}
	s.para(of.Note, image.Pt(note.X, note.TitleY), note.Room, at.NoteLines, layout.AxisPx, step)
	first := at.Rows.TitleY
	if !at.AtomsApart { // the note may take more lines than one
		first += step * (len(s.Wrapped(of.Note, note.Room, at.NoteLines, layout.AxisPx, sans)) - 1)
	}
	s.rows(rows, at.Rows, first, at.RowStep, at.RowsFoot, layout.LongPx)
	if of.Lacks != "" {
		s.label(of.Lacks, at.Lacks, at.Rows.Room, layout.LeastPx, sans, start)
	}
	s.steps(at.Strip, of.Place, of.Earlier, of.Later)
	s.press(at.Strip.Buttons[0], CompareMaterial, 1, "Compare")
	s.read(at.Strip.Buttons[1], says)
	return s.foot(h)
}

// Solids draws two materials side by side (FR-082).
func (p *Painter) Solids(h application.Head, of application.MaterialsPage) Drawn {
	const (
		top, inset, nameDown, sortDown, ruleDown = 150, 60, 66, 116, 146
		down, inside, thin, noteUp               = 0.64, 20, 2, 18
		px, lineStep, whyLines, whyIn            = layout.LongPx, 52, 2, 30
	)
	s, at := p.head(h), p.g.Solids
	left := func(i int) int { return at.Left + at.Label + i*at.Each }
	for i, m := range of.Solids {
		s.solid(screens.Rect(left(i)+inset, top, at.Each-inset-inset, at.Drawing), m, tileView(m))
		mid := left(i) + at.Each/2
		s.shrunk(m.Name, image.Pt(mid, top+at.Drawing+nameDown), at.Each-inside, canvas.SansBold, canvas.Middle, layout.TilePx, layout.LongPx)
		s.label(of.Sorts[i], image.Pt(mid, top+at.Drawing+sortDown), at.Each-inside, layout.SmallPx, sans, canvas.Middle)
	}
	y, right := top+at.Drawing+ruleDown, left(2)
	s.Fill(image.Rect(at.Left, y, right, y+screens.ButtonEdge), theme.Black)
	// The rows close up when there are many.
	foot := at.Buttons[0].Min.Y - layout.LongStep
	whys := 0
	for _, r := range of.Rows {
		if r.Why != "" {
			whys++
		}
	}
	step := min(at.Step, (foot-y-whys*at.WhyTall)/max(1, len(of.Rows)-whys))
	if step < layout.LongPx {
		s.Cut = append(s.Cut, "the rows of "+of.Solids[0].Name+" beside "+of.Solids[1].Name)
	}
	for _, r := range of.Rows {
		tall, base := step, y+int(down*float64(step))
		if r.Why != "" {
			tall = at.WhyTall
			base = y + tall/2 + screens.LabelDrop(px)
			room := at.Each + at.Each - whyIn
			lines := s.Wrapped(r.Why, room, whyLines, layout.LabelPx, sans)
			s.para(r.Why, image.Pt(left(0)+whyIn, y+(tall-(len(lines)-1)*lineStep)/2+screens.LabelDrop(px)), room, whyLines, layout.LabelPx, lineStep)
		} else {
			for i, v := range r.Values {
				s.beneathComma(v, image.Pt(left(i)+at.Each/2, base), at.Each-inside, step)
			}
		}
		s.shrunk(r.Label, image.Pt(at.Left, base), at.Label-inside, sans, start, px, layout.LeastPx)
		y += tall
		s.Fill(image.Rect(at.Left, y, right, y+thin), theme.Line)
	}
	s.label(of.Note, image.Pt(at.Left, at.Buttons[0].Min.Y-noteUp), right-at.Left, layout.AxisPx, sans, start)
	for i, m := range of.Solids {
		s.press(at.Buttons[i], AboutMaterial, m.At, m.Name, m.Formula)
	}
	s.press(at.Buttons[2], CompareMaterial, 1, "Compare another", "Another")
	return s.foot(h)
}

// beneathComma draws a figure with its condition after it, else under it where the
// two do not fit side by side.
func (s *sheet) beneathComma(words string, at image.Point, room, step int) {
	const under, needs = 38, 84
	figure, condition, conditioned := strings.Cut(words, ", ")
	if s.width(words, layout.AxisPx, canvas.SansBold) <= room || !conditioned || step < needs {
		s.shrunk(words, at, room, canvas.SansBold, canvas.Middle, layout.LongPx, layout.LeastPx)
		return
	}
	s.shrunk(figure, at.Sub(image.Pt(0, under/2)), room, canvas.SansBold, canvas.Middle, layout.LongPx, layout.LeastPx)
	s.shrunk(condition, at.Add(image.Pt(0, under/2)), room, sans, canvas.Middle, layout.AxisPx, layout.LeastPx)
}
