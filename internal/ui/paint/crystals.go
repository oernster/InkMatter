package paint

import (
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/solid"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/theme"
)

// What a tap on a page of crystals asks for.
const (
	OpenCrystals    atlas.Act = CrystalsActs + iota // the list
	OpenComposition                                 // the forms of one side by side, that of At among them
	AnotherForm
	WhereStable
	OpenForm
	EveryForm
	FormFigures
)

// Crystals draws the compositions with their forms (FR-160).
func (p *Painter) Crystals(h worded.Head, title string, of []application.CompositionRow) atlas.Drawn {
	const formulaDown, nameUp, systemDown, inside = 46, 8, 34, 8
	s, at := p.head(h), p.g.Crystals
	s.titled(at.Title, title, "", "")
	forms := make([]int, len(of))
	for i, c := range of {
		forms[i] = len(c.Forms)
	}
	for i, line := range at.Lines(forms) {
		c, mid := of[i], line.Name.Min.Y+line.Name.Dy()/2
		s.Shrunk(c.Name, image.Pt(line.Name.Min.X, mid-nameUp), line.Name.Dx(), canvas.SansBold, start, at.NamePx, atlas.LeastPx)
		s.Label(c.Formula, image.Pt(line.Name.Min.X, mid-nameUp+formulaDown), line.Name.Dx(), atlas.AxisPx, sans, start)
		s.Spot(line.Name, OpenComposition, c.Forms[0].At)
		for n, f := range c.Forms {
			r := line.Forms[n]
			s.Panel(r, 0, screens.ButtonEdge, theme.White, theme.Black)
			at := image.Pt(r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2)
			s.Shrunk(f.Name, at.Sub(image.Pt(0, nameUp)), r.Dx()-inside-inside, canvas.SansBold, canvas.Middle, atlas.KeyPx, atlas.LeastPx)
			s.Shrunk(f.System, at.Add(image.Pt(0, systemDown)), r.Dx()-inside-inside, sans, canvas.Middle, atlas.AppNamePx, atlas.LeastPx)
			s.Spot(r, OpenComposition, f.At)
		}
	}
	s.Stepping("All of them", OpenCrystals, false, false, 0, 0)
	s.Press(s.g.Pager.Rest, EveryForm, 0, "All structures")
	return s.Finish(h)
}

// Forms draws a composition's forms side by side (FR-160). says is what came of
// asking for the article, empty for nothing.
func (p *Painter) Forms(h worded.Head, of application.FormsPage, says string) atlas.Drawn {
	const near, inside, foot, nameUp = 14, 20, 76, 24
	s, at := p.head(h), p.g.Crystals
	s.heading(at.Name, of.Title, of.Formula)
	n := len(of.Forms)
	each := (at.Boxes.Dx() - (n-1)*near) / n
	boxes := make([]image.Rectangle, n)
	for i, f := range of.Forms {
		r := screens.Rect(at.Boxes.Min.X+i*(each+near), at.Boxes.Min.Y, each, at.Boxes.Dy())
		boxes[i] = r
		s.Panel(r, 0, screens.ButtonEdge, theme.White, theme.Black)
		drawing := image.Rect(r.Min.X+inside, r.Min.Y+inside, r.Max.X-inside, r.Max.Y-foot)
		if f.Shape == solid.Undrawn {
			s.undrawn(drawing)
		} else {
			s.solid(drawing, f, tileView(f))
		}
		s.Shrunk(f.Name, image.Pt(r.Min.X+r.Dx()/2, r.Max.Y-nameUp), each-inside, canvas.SansBold, canvas.Middle, atlas.LongPx, atlas.AxisPx)
		s.Spot(r, OpenForm, f.At)
	}
	lines := len(s.Broken(of.Words, at.Name.Room, atlas.LongPx, sans))
	first := at.WordsFoot - (lines-1)*atlas.LongStep
	s.formRows(of.Rows, boxes, first-atlas.LongPx)
	s.Passage(of.Words, image.Pt(at.Name.X, first), at.Name.Room, lines)
	s.Stepping(of.Place, atlas.Move, of.Earlier, of.Later, -1, 1)
	s.formButtons(of, says)
	return s.Finish(h)
}

// formButtons draws those of a composition's page: one to what does not show and
// one to where each is stable only where there is such a thing.
func (s *sheet) formButtons(of application.FormsPage, says string) {
	type button struct {
		act    atlas.Act
		labels []string
	}
	var all []button
	if of.More {
		all = append(all, button{AnotherForm, []string{"Another form", "Another"}})
	}
	if of.Stable {
		all = append(all, button{WhereStable, []string{"Where each is stable", "Where stable", "Stable"}})
	}
	at := s.stripped(len(all) + 1)
	for i, b := range all {
		s.Press(at[i], b.act, 0, b.labels...)
	}
	s.ReadIt(at[len(all)], says)
}

// stripped are n buttons after the arrows, the last of three wider than the others:
// it is the one that may say what came of asking for an article.
func (s *sheet) stripped(n int) []image.Rectangle {
	const three, given = 3, 36 // what each of the others gives it
	at := s.g.Pager.Buttons(n)
	if n == three {
		at[0].Max.X -= given
		at[1] = at[1].Sub(image.Pt(given, 0))
		at[1].Max.X -= given
		at[2].Min.X -= given + given
	}
	return at
}

// undrawn says in place of a drawing that a form's atoms are not known (FR-162).
func (s *sheet) undrawn(r image.Rectangle) {
	const px, step = atlas.LabelPx, 52
	lines := s.Broken("Its atoms are not drawn: tap to see why.", r.Dx(), px, sans)
	y := r.Min.Y + (r.Dy()-(len(lines)-1)*step)/2 + screens.LabelDrop(px)
	for _, l := range lines {
		s.Label(l, image.Pt(r.Min.X+r.Dx()/2, y), r.Dx(), px, sans, canvas.Middle)
		y += step
	}
}

// formRows draws the figures of each form under its box down to foot.
func (s *sheet) formRows(rows []application.FormsRow, boxes []image.Rectangle, foot int) {
	const least, inside, rule, thin, labelDown = 50, 12, 0.3, 2, 0.42
	at := s.g.Crystals
	top := boxes[0].Max.Y
	step := min(at.Step, (foot-top)/len(rows))
	if step < least {
		s.Cut = append(s.Cut, "the figures under "+rows[0].Label)
	}
	under := int(rule * float64(min(step, least))) // from the figures to the line under them
	y := top
	for _, r := range rows {
		label := y + int(labelDown*float64(step))
		y += step
		base, room, px := y-under, at.Labels, atlas.KeyPx
		if at.Over {
			px, room = atlas.AxisPx, at.Name.Room
		} else {
			label = base
		}
		s.Shrunk(r.Label, image.Pt(at.Name.X, label), room-inside, sans, start, px, atlas.LeastPx)
		for i, v := range r.Values {
			s.Shrunk(v, image.Pt(boxes[i].Min.X+boxes[i].Dx()/2, base), boxes[i].Dx()-inside, canvas.SansBold, canvas.Middle, atlas.LongPx, atlas.AxisPx)
		}
		s.Fill(image.Rect(at.Name.X, y, at.Name.X+at.Name.Room, y+thin), theme.Line)
	}
}

// EveryForm draws a page of the forms' structures, the one last looked at on it
// where page is less than nought.
func (p *Painter) EveryForm(h worded.Head, title string, of []application.Solid, last, page int) atlas.Drawn {
	s, at := p.head(h), p.g.Family
	each := len(at.Tiles)
	page, pages := leaf(page, each, len(of), last)
	s.titled(at.Title, title, worded.Count(len(of)), "")
	for i, f := range of[page*each : min(len(of), (page+1)*each)] {
		s.tile(at.Tiles[i], f.Name, f.Formula, func(r image.Rectangle) {
			if f.Shape == solid.Undrawn {
				s.Shrunk("not drawn", image.Pt(r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2), r.Dx(), sans, canvas.Middle, atlas.LabelPx, atlas.LeastPx)
				return
			}
			s.solid(r, f, tileView(f))
		}, OpenForm, f.At)
	}
	s.Pager(page, pages)
	s.Press(s.g.Pager.Rest, OpenCrystals, 0, "One recipe, several crystals", "By recipe")
	return s.Finish(h)
}

// Form draws one form's page (FR-161, FR-162).
func (p *Painter) Form(h worded.Head, of application.MaterialPage, says string) atlas.Drawn {
	s, at := p.head(h), p.g.Material
	s.matter(of)
	s.Press(at.Strip.Buttons[0], OpenComposition, of.At, "Beside the others", "Beside others", "Others")
	s.Press(at.Strip.Buttons[1], FormFigures, 0, atlas.EveryFigure, "All figures")
	s.ReadIt(at.Strip.Buttons[2], says)
	return s.Finish(h)
}

// crystalsTile draws two forms of one substance.
func (s *sheet) crystalsTile(r image.Rectangle, of application.CrystalsTile) {
	const near = 16
	each := (r.Dx() - near) / len(of.Halves)
	for i, half := range of.Halves {
		s.solid(screens.Rect(r.Min.X+i*(each+near), r.Min.Y, each, r.Dy()), half, tileView(half))
	}
}
