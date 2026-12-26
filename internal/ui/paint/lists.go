package paint

import (
	"image"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/screens"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/theme"
)

// titled is a sheet with a title at its head.
func (p *Painter) titled(title string) *sheet {
	s := p.sheet()
	s.StyledText(title, s.g.Width/2, screens.StoryTitleY, screens.StoryTitlePx, canvas.SansBold, theme.Black, canvas.Middle)
	return s
}

// bar draws the buttons that leave and turn pages.
func (s *sheet) bar(page, pages int) {
	s.p.reader.PageBar(s.Canvas, page, pages, screens.BackLabel)
	s.Turns(s.g.Reader, page, pages, Back, Turn)
}

// Bookmarks draws a page of the pages kept with the button that keeps the one
// behind it, the one that lists the notes if any are written (FR-103) and note,
// which says what came of the last tap (FR-006, FR-007).
func (p *Painter) Bookmarks(rows []application.Listed, keeps, written bool, note string, page int) Drawn {
	s, at := p.titled(application.BookmarksTitle), p.g.Lists
	keep, all := at.Action, at.Action
	if keeps && written {
		keep, all = at.Halves[0], at.Halves[1]
	}
	if keeps {
		s.Button(keep, application.KeepLabel, false, Keep, 0)
	}
	if written {
		s.Button(all, application.AllNotes, false, AllNotes, 0)
	}
	if note == "" && len(rows) == 0 {
		note = application.NoBookmarks
	}
	list := at.Rows
	if note != "" { // the last row's place says it
		foot := list[len(list)-1]
		list = list[:len(list)-1]
		s.warn(note, image.Pt(foot.Min.X, foot.Min.Y+foot.Dy()/2), foot.Dx(), 2)
	}
	pages := screens.Pages(len(rows), len(list))
	page = min(page, pages-1)
	from, to := screens.OnPage(len(rows), len(list), page)
	for i, row := range rows[from:to] {
		s.listed(list[i], row, Bookmark)
	}
	s.bar(page, pages)
	return s.menu()
}

// Find draws the search: what has been typed, a page of what it found, else what
// is said when it finds none and the keyboard (FR-014, FR-015).
func (p *Painter) Find(of application.Search, page int) Drawn {
	s, at := p.titled(application.FindTitle), p.g.Lists
	keys.Typed(s.Canvas, at.Typed, of.Typed, keys.Px)
	pages := screens.Pages(len(of.Rows), len(at.Found))
	page = min(page, pages-1)
	from, to := screens.OnPage(len(of.Rows), len(at.Found), page)
	for i, row := range of.Rows[from:to] {
		s.listed(at.Found[i], row, Look)
	}
	if of.None != "" {
		const down = 66
		first := at.Found[0]
		s.warn(of.None, image.Pt(first.Min.X, first.Min.Y+down), first.Dx(), 2)
	}
	keys.Draw(s.Canvas, at.Keys)
	for i, k := range at.Keys {
		s.Spot(k.Box, Key, i)
	}
	s.bar(page, pages)
	return s.menu()
}

// listed draws a line of a list: its name over the smaller line, with a cross that
// removes it if it may be.
func (s *sheet) listed(r image.Rectangle, row application.Listed, act Act) {
	const nameDown, underDown, side, reach = 66, 122, 120, 22
	tap := r
	if row.Removable {
		b := image.Rect(r.Max.X-side, r.Min.Y, r.Max.X, r.Max.Y)
		tap.Max.X = b.Min.X
		cross(s.Canvas, float64(b.Min.X+side/2), float64(b.Min.Y+b.Dy()/2), reach)
		s.Spot(b, Remove, row.At)
	}
	s.shrunk(row.Name, image.Pt(r.Min.X, r.Min.Y+nameDown), tap.Dx(), canvas.SansBold, canvas.Start, layout.ReadPx, layout.LongPx)
	s.shrunk(row.Under, image.Pt(r.Min.X, r.Min.Y+underDown), tap.Dx(), canvas.Sans, canvas.Start, layout.SmallPx, layout.LeastPx)
	s.Fill(image.Rect(r.Min.X, r.Max.Y-2, r.Max.X, r.Max.Y), theme.Line)
	s.Spot(tap, act, row.At)
}

// Properties draws what the table can be coloured by, the one it is now on
// (FR-023).
func (p *Painter) Properties(labels []string, on int) Drawn {
	s := p.titled(application.ShowTitle)
	for i, l := range labels {
		s.Button(p.g.Lists.Shades[i], l, i == on, Shade, i)
	}
	s.bar(0, 1)
	return s.menu()
}
