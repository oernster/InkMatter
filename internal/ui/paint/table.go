package paint

import (
	"image"
	"strconv"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	shared "remarkablepro-common/ui/theme"

	"inkmatter/internal/application"
	"inkmatter/internal/domain/elements"
	"inkmatter/internal/ui/theme"
)

// Table draws the periodic table coloured by a property, its key in the space at
// its top and the element chosen beneath (FR-020 to FR-025); a question in its
// place when the next element tapped answers one.
func (p *Painter) Table(h worded.Head, of application.TablePage) atlas.Drawn {
	s, at := p.head(h), p.g.Table
	for _, c := range of.Cells {
		r := at.Cells.Cell(elements.Place(c.Z))
		s.cell(r, c, of.Property)
		s.Spot(r, Cell, c.Z)
	}
	for row, f := range map[int]elements.Family{elements.Lanthanides: elements.Lanthanide, elements.Actinides: elements.Actinide} {
		const beneath = 3 // the column whose row is set beneath
		s.beneath(at.Cells.Cell(beneath, row-2), application.Families[f].Letter)
	}
	s.key(of)
	s.Note(of.Note, at.Note, at.NoteRoom, 2, atlas.AxisPx)
	if of.Asks != "" {
		s.Shrunk(of.Asks, image.Pt(at.Strip.X, at.Strip.TitleY), at.Strip.Room, canvas.SansBold, canvas.Start, atlas.CountPx, atlas.LongPx)
		s.Passage("Tap an element in the table.", image.Pt(at.Strip.X, at.Strip.TitleY+nameToRows), at.Strip.Room, 1)
		s.Press(at.Buttons.Whole, atlas.Back, 0, screens.BackLabel)
		return s.Finish(h)
	}
	s.Ringed(at.Cells.Cell(elements.Place(of.Chosen)))
	s.strip(of)
	return s.Finish(h)
}

const nameToRows = 84

// strip draws the element chosen: its name, a few figures and what can be done.
func (s *sheet) strip(of application.TablePage) {
	const apart, step, lowest = 40, 74, 260
	at := s.g.Table
	x, y := at.Strip.X, at.Strip.TitleY
	end := s.Say(of.Name, image.Pt(x, y), atlas.CountPx, canvas.SansBold, theme.Black, canvas.Start)
	s.Say(of.Symbol+" · "+strconv.Itoa(of.Chosen), image.Pt(end+apart, y), atlas.KindPx, canvas.Sans, theme.Black, canvas.Start)
	s.Rows(of.Rows, at.Strip, y+nameToRows, step, y+lowest, atlas.FigurePx)
	s.Press(at.Buttons.Whole, About, 0, "All about "+of.Lower)
	s.Press(at.Buttons.First, Show, 0, "Show")
	s.Press(at.Buttons.Second, Compare, 1, "Compare")
}

// cell draws an element: its number and letter for its family, else its value.
func (s *sheet) cell(r image.Rectangle, c application.Cell, p elements.Property) {
	const inset, corner, edge = 7, 26, 2
	at := s.g.Table.Cells
	col := theme.Set(p, c.Set)
	ink := shared.On(col)
	s.Box(r, col)
	mid := r.Min.X + r.Dx()/2
	valued := p != elements.Families
	symbolY := at.Low
	wide := s.g.Wide()
	switch {
	case valued && wide:
		symbolY = 43
	case valued:
		symbolY = 54
	case !wide:
		symbolY = 74
	}
	s.StyledText(c.Symbol, mid, r.Min.Y+symbolY, s.Fitting(c.Symbol, r.Dx()-inset, canvas.SansBold, at.Symbol, atlas.LeastPx), canvas.SansBold, ink, canvas.Middle)
	if valued {
		const valueUp = 14
		px := s.Fitting(c.Value, r.Dx()-edge, canvas.Sans, atlas.AxisPx, 24)
		if px < atlas.LeastPx {
			s.Cut = append(s.Cut, c.Symbol+": "+c.Value)
		}
		s.Say(c.Value, image.Pt(mid, r.Max.Y-valueUp), px, canvas.Sans, ink, canvas.Middle)
		if c.Marked {
			x, y := float64(r.Max.X), float64(r.Min.Y)
			s.Polygon([][2]float64{{x - corner, y}, {x, y}, {x, y + corner}}, ink)
		}
		return
	}
	s.StyledText(strconv.Itoa(c.Z), r.Min.X+inset, r.Min.Y+at.Number, atlas.LeastPx, canvas.Sans, ink, canvas.Start)
	if wide {
		s.StyledText(c.Value, r.Max.X-inset, r.Min.Y+at.Number, atlas.LeastPx, canvas.Sans, ink, canvas.End)
	} else {
		s.StyledText(c.Value, mid, r.Min.Y+at.Low, atlas.LeastPx, canvas.Sans, ink, canvas.Middle)
	}
}

// beneath marks the cell whose row is set beneath the table.
func (s *sheet) beneath(r image.Rectangle, letter string) {
	s.Box(r, theme.White)
	s.StyledText(letter+" ↓", r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2+screens.LabelDrop(atlas.KeyPx), atlas.KeyPx, canvas.SansBold, theme.Black, canvas.Middle)
}

// key draws what the colours mean in two columns.
func (s *sheet) key(of application.TablePage) {
	const (
		apart, words, titleDown = 10, 60, 40
		first, titled           = 41, 101 // the first baseline without a title and under one
	)
	at := s.g.Table
	r := at.Key
	down := first
	if of.Title != "" {
		s.Shrunk(of.Title, image.Pt(r.Min.X, r.Min.Y+titleDown), r.Dx(), canvas.SansBold, canvas.Start, atlas.LabelPx, atlas.LeastPx)
		down = titled
	}
	rows := (len(of.Keys) + 1) / 2
	column := (r.Dx() - apart) / 2
	for i, k := range of.Keys {
		x, y := r.Min.X+i/rows*(column+apart), r.Min.Y+down+i%rows*at.KeyStep
		from := s.Swatch(x, y, theme.Set(of.Property, k.Set), k.Letter)
		s.Shrunk(k.Words, image.Pt(from, y-1), column-words, canvas.Sans, canvas.Start, at.KeyPx, atlas.LeastPx)
	}
}

// Properties draws what the table can be coloured by, the one it is now on
// (FR-023).
func (p *Painter) Properties(labels []string, on int) atlas.Drawn {
	s := p.over(p.Titled(application.ShowTitle))
	for i, l := range labels {
		s.Button(p.g.Shades[i], l, i == on, Shade, i)
	}
	s.Bar(0, 1)
	return s.MenuAlone()
}
