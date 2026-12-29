package paint

import (
	"cmp"
	"image"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/solid"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/theme"
)

const (
	rankLabel   = "Sort them by a figure"
	allFamilies = "All the families"
	oneFamily   = "One family alone"
)

// titled is the line over a list: its name, with what is said of it or the
// question it asks at the right.
func (s *sheet) titled(at atlas.Column, name, says, asks string) {
	const apart = 40
	if used := s.WidthOf(name, s.Fitting(name, at.Room, canvas.SansBold, atlas.ReadPx, atlas.LongPx), canvas.SansBold) + apart; s.WidthOf(asks, atlas.AxisPx, canvas.SansBold) > at.Room-used {
		name = "" // the question is heading enough
	}
	end := s.Shrunk(name, image.Pt(at.X, at.TitleY), at.Room, canvas.SansBold, start, atlas.ReadPx, atlas.LongPx)
	right := image.Pt(at.X+at.Room, at.TitleY)
	if asks != "" {
		s.Shrunk(asks, right, right.X-end-apart, canvas.SansBold, canvas.End, atlas.FigurePx, atlas.AxisPx)
		return
	}
	s.Say(says, right, atlas.LongPx, sans, theme.Black, canvas.End)
}

// listFoot is what a list has along its foot: while it asks, only what leaves it.
func (s *sheet) listFoot(h worded.Head, asks string) atlas.Drawn {
	if asks != "" {
		return s.Controls(h, atlas.Contents, atlas.GoBack)
	}
	return s.Finish(h)
}

// tile draws a box with a drawing over two lines of words.
func (s *sheet) tile(r image.Rectangle, name, under string, draw func(image.Rectangle), act atlas.Act, at int) {
	const inside, side, top, foot, nameUp, underUp = 8, 16, 12, 116, 58, 16
	s.Panel(r, 0, screens.ButtonEdge, theme.White, theme.Black)
	draw(image.Rect(r.Min.X+side, r.Min.Y+top, r.Max.X-side, r.Max.Y-foot))
	mid, room := r.Min.X+r.Dx()/2, r.Dx()-inside-inside
	s.Shrunk(name, image.Pt(mid, r.Max.Y-nameUp), room, canvas.SansBold, canvas.Middle, atlas.KeyPx, atlas.LeastPx-2)
	s.Shrunk(under, image.Pt(mid, r.Max.Y-underUp), room, sans, canvas.Middle, atlas.AxisPx, atlas.LeastPx-2)
	s.Spot(r, act, at)
}

// Families draws the families of materials (FR-201).
func (p *Painter) Families(h worded.Head, of application.FamiliesPage) atlas.Drawn {
	s, at := p.head(h), p.g.Families
	s.titled(at.Title, of.Title, "", of.Asks)
	for i, f := range of.Tiles {
		draw := func(r image.Rectangle) { s.shape(r, f.Solid, tileView(f.Solid)) }
		if f.Chain {
			draw = s.chain
		}
		s.tile(at.Tiles[i], f.Name, worded.Count(f.Many), draw, OpenFamily, i)
	}
	if of.Asks == "" {
		s.Press(at.Rank, Rank, 1, rankLabel)
	}
	return s.listFoot(h, of.Asks)
}

// leaf is which page of a list to show, of how many: the one asked for, else the
// one with what was last looked at where that is less than nought.
func leaf(asked, each, all, last int) (page, pages int) {
	pages = (all + each - 1) / each
	if asked < 0 {
		asked = last / each
	}
	return min(asked, pages-1), pages
}

// Family draws a page of a family's list (FR-201), the one the material last
// looked at is on where page is less than nought.
func (p *Painter) Family(h worded.Head, of application.FamilyPage, page int) atlas.Drawn {
	s, at := p.head(h), p.g.Family
	each := len(at.Tiles)
	page, pages := leaf(page, each, len(of.Of), of.Chosen)
	s.titled(at.Title, of.Name, of.Many, of.Asks)
	for i, m := range of.Of[page*each : min(len(of.Of), (page+1)*each)] {
		s.tile(at.Tiles[i], m.Name, cmp.Or(m.Figure, m.Formula), func(r image.Rectangle) { s.shape(r, m.Solid, tileView(m.Solid)) }, OpenMaterial, m.At)
	}
	s.Pager(page, pages)
	if of.Asks == "" {
		s.Press(s.g.Pager.Rest, Rank, 0, rankLabel)
	}
	return s.listFoot(h, of.Asks)
}

// Ranked draws a page of the materials as bars (FR-204).
func (p *Painter) Ranked(h worded.Head, of application.RankedPage, page int) atlas.Drawn {
	const (
		head, bandDown                    = 64, 46
		baseline, barTop, barTall         = .72, .18, .64
		edge, after, tallest, between     = 3, 14, 60, 10
		namePx, valuePx, leastWide    int = atlas.KeyPx, atlas.AxisPx, 4
	)
	s, at := p.head(h), p.g.Ranked
	s.Shrunk(of.Title, image.Pt(at.Title.X, at.Title.TitleY), at.Title.Room, canvas.SansBold, start, atlas.ReadPx, atlas.LongPx)
	for i, c := range of.By {
		s.pick(at.Choices[i], c.Label, c.On, RankBy, c.By, atlas.LabelPx)
	}
	y := at.Note.TitleY
	for _, n := range of.Notes {
		y = s.Para(n, image.Pt(at.Note.X, y), at.Note.Room, at.NoteLines, at.NotePx, at.Step)
	}
	pages := (len(of.Bars) + at.Rows - 1) / at.Rows
	page = min(page, pages-1)
	bars := of.Bars[page*at.Rows : min(len(of.Bars), (page+1)*at.Rows)]
	values := at.Values
	for _, b := range of.Bars { // the longest value fits after the longest bar
		values = max(values, after+after+s.WidthOf(b.Value, valuePx, canvas.SansBold))
	}
	left, room := at.Bars.Min.X+at.Names, at.Bars.Dx()-at.Names-values
	along := func(size float64) int { return left + int(size*float64(room)) }
	step := min(tallest, float64(at.Bars.Dy()-head)/float64(at.Rows))
	if of.Seen[1] > 0 {
		from, to := along(of.Seen[0]), along(of.Seen[1])
		s.Fill(image.Rect(from, at.Bars.Min.Y+head, to, at.Bars.Min.Y+head+int(step*float64(len(bars)))), theme.Seen)
		s.StyledText("light we can see", (from+to)/2, at.Bars.Min.Y+bandDown, atlas.AxisPx, canvas.SansBold, theme.Black, canvas.Middle)
	}
	for i, b := range bars {
		top := float64(at.Bars.Min.Y+head) + step*float64(i)
		base := int(top + step*baseline)
		s.Shrunk(b.Name, image.Pt(at.Bars.Min.X, base), at.Names-between, sans, start, namePx, atlas.LeastPx-4)
		end := max(left+leastWide, along(b.Size))
		s.Panel(image.Rect(left, int(top+step*barTop), end, int(top+step*(barTop+barTall))), 0, edge, theme.Bar, theme.Black)
		s.Shrunk(b.Value, image.Pt(end+after, base), at.Bars.Max.X-end-after, canvas.SansBold, start, valuePx, atlas.LeastPx-6)
		s.Spot(image.Rect(at.Bars.Min.X, int(top), at.Bars.Max.X, int(top+step)), OpenMaterial, b.At)
	}
	s.Pager(page, pages)
	if of.Whole {
		s.Press(s.g.Pager.Rest, ToFamilies, 0, oneFamily)
	} else {
		s.Press(s.g.Pager.Rest, Rank, 1, allFamilies)
	}
	return s.Finish(h)
}

// shape draws a solid; its formula where its structure was not checked (FR-203).
func (s *sheet) shape(r image.Rectangle, of application.Solid, v view) {
	if of.Shape != solid.Undrawn {
		s.solid(r, of, v)
		return
	}
	const largest, share = 96, 3
	px := min(largest, r.Dy()/share)
	s.Shrunk(of.Formula, image.Pt(r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2+screens.LabelDrop(px)), r.Dx(), canvas.SansBold, canvas.Middle, px, atlas.LeastPx-6)
}

// chain draws a piece of a plastic: carbons along a line, each with two hydrogens.
func (s *sheet) chain(r image.Rectangle) {
	const (
		links              = 8
		size, small        = .055, .7
		first, last        = .09, .91
		up, sideways, away = .09, .035, .19
		joined, thinnest   = .3, 3
	)
	w, h := float64(r.Dx()), float64(r.Dy())
	radius := size * min(w, h)
	x0, mid := float64(r.Min.X), float64(r.Min.Y)+h/2
	join := func(a, b point) { screens.Strokes(s.Canvas, theme.Black, max(thinnest, radius*joined), stroke{a, b}) }
	var carbons []point
	for i := range links {
		side := 1.
		if i%2 == 0 {
			side = -1
		}
		c := point{x0 + w*(first+(last-first)*float64(i)/(links-1)), mid + side*up*h}
		for _, x := range []float64{-sideways, sideways} {
			hydrogen := point{c[0] + x*w, c[1] + side*away*h}
			join(c, hydrogen)
			defer s.dot(hydrogen, radius*small, 2, theme.White, theme.Black)
		}
		if i > 0 {
			join(carbons[i-1], c)
		}
		carbons = append(carbons, c)
	}
	for _, c := range carbons {
		s.ball(c, radius, theme.Black)
	}
}
