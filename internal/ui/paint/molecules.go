package paint

import (
	"image"
	"math"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/solids"

	"inkmatter/internal/application"
	"inkmatter/internal/domain/molecules"
	"inkmatter/internal/ui/theme"
)

// What a tap on a page of molecules asks for.
const (
	OpenMolecules    atlas.Act = MoleculesActs + iota // the list of the family At
	MoleculeFamilies                                  // to choose one
	OpenMolecule
	TurnMolecule
	MoleculeFigures
)

// Molecules draws a page of a family's list (FR-190), the one with the molecule last
// looked at where page is less than nought. leafOf is what stands on a page.
func (p *Painter) Molecules(h worded.Head, of application.MoleculesPage, leafOf func([]int) ([]application.MoleculeDrawn, []application.AtomKind), page int) atlas.Drawn {
	const apart, line, down = 30, 40, 8 // a key of two lines stands about the title's
	s, at := p.head(h), p.g.Molecules
	each := len(at.Tiles)
	page, pages := leaf(page, each, len(of.Of), of.Chosen)
	all, key := leafOf(of.Of[page*each : min(len(of.Of), (page+1)*each)])
	right := at.Title.X + at.Title.Room
	lines := s.keyRows(key, at.Title.Room-apart-s.WidthOf(of.Title, atlas.KeyPx, canvas.SansBold))
	wide := 0
	for i, row := range lines {
		wide = max(wide, s.atomKey(image.Pt(right, at.Title.TitleY+(len(lines)-1)*down-i*line), row))
	}
	s.Shrunk(of.Title, image.Pt(at.Title.X, at.Title.TitleY), at.Title.Room-apart-wide, canvas.SansBold, start, atlas.ReadPx, atlas.KeyPx)
	for i, m := range all {
		s.tile(at.Tiles[i], m.Name, m.Formula, s.moleculeIn(m), OpenMolecule, m.At)
	}
	s.Pager(page, pages)
	s.Press(s.g.Pager.Rest, MoleculeFamilies, 0, "By family")
	return s.Finish(h)
}

// moleculeIn draws a molecule on its tile; its structural formula where no shape is
// held.
func (s *sheet) moleculeIn(m application.MoleculeDrawn) func(image.Rectangle) {
	return func(r image.Rectangle) {
		if m.Shaped {
			s.solid(r, m.Solid, squareOn)
		} else {
			s.formula(r, m.Skeleton)
		}
	}
}

// The key of the atoms' colours, in pixels.
const (
	keyWords = 34 // from a ball's left edge to its name
	keyApart = 22
	keyPx    = atlas.LeastPx
)

// atomKey names the colours of atoms so that it ends at a place; it answers how wide
// it is.
func (s *sheet) atomKey(end image.Point, of []application.AtomKind) (wide int) {
	const radius, up = 14, 11
	wide = s.atomKeyWide(of)
	x := end.X - wide
	for _, a := range of {
		col, _ := theme.Atom(a.Symbol)
		s.ball(point{float64(x + radius), float64(end.Y - up)}, radius, col)
		x = s.Say(a.Name, image.Pt(x+keyWords, end.Y), keyPx, sans, theme.Black, start) + keyApart
	}
	return wide
}

func (s *sheet) atomKeyWide(of []application.AtomKind) int {
	wide := -keyApart
	for _, a := range of {
		wide += keyWords + s.WidthOf(a.Name, keyPx, sans) + keyApart
	}
	return wide
}

// MoleculesBy draws the families (FR-190).
func (p *Painter) MoleculesBy(h worded.Head, title string, of []application.MoleculeFamily) atlas.Drawn {
	s, at := p.head(h), p.g.Molecules
	s.titled(at.Title, title, "", "")
	for i, f := range of {
		s.tile(at.Families[i], f.Name, worded.Count(f.Many), s.moleculeIn(f.MoleculeDrawn), OpenMolecules, int(f.At))
	}
	return s.Finish(h)
}

// Molecule draws one molecule's page (FR-191 to FR-193). says is what came of asking
// for its article, empty for nothing.
func (p *Painter) Molecule(h worded.Head, of application.MoleculePage, says string) atlas.Drawn {
	const formula = "Its structural formula"
	s, at := p.head(h), p.g.Molecules
	s.heading(at.Name, of.Name, of.Formula)
	if of.Shaped {
		s.framed(at.Shape, of.Caption, of.Key, "", func(r image.Rectangle) { s.solid(r, of.Solid, squareOn) })
		s.framed(at.Formula, formula, nil, "", func(r image.Rectangle) { s.formula(r, of.Skeleton) })
	} else {
		s.framed(at.Shape.Union(at.Formula), formula, nil, of.Why, func(r image.Rectangle) { s.formula(r, of.Skeleton) })
	}
	if pages := s.Grouped(of.Groups, []atlas.Column{at.Figures}, at.Foot, at.Step, 0); pages > 1 {
		s.Cut = append(s.Cut, "the figures of "+of.Name)
	}
	if of.Note != "" && at.Note.TitleY > 0 {
		s.Label(of.Note, image.Pt(at.Note.X, at.Note.TitleY), at.Note.Room, atlas.AxisPx, sans, start)
	}
	s.Stepping(of.Place, atlas.Move, of.Earlier, of.Later, -1, 1)
	n := 2
	if of.Shaped {
		n++
	}
	buttons := s.stripped(n)
	if of.Shaped {
		s.Press(buttons[0], TurnMolecule, 0, "Another view", "Turn it")
	}
	s.Press(buttons[n-2], MoleculeFigures, 0, "Every figure", "Figures")
	s.ReadIt(buttons[n-1], says)
	return s.Finish(h)
}

// framed draws a box with a drawing over its caption, the key of its atoms over that
// and why nothing else is drawn.
func (s *sheet) framed(r image.Rectangle, caption string, key []application.AtomKind, why string, draw func(image.Rectangle)) {
	const inside, foot, captionUp, line, px = 24, 80, 24, 48, atlas.KeyPx
	s.Panel(r, 0, screens.ButtonEdge, theme.White, theme.Black)
	mid, room, y := r.Min.X+r.Dx()/2, r.Dx()-inside-inside, r.Max.Y-captionUp
	s.Label(caption, image.Pt(mid, y), room, px, sans, canvas.Middle)
	bottom := r.Max.Y - foot
	if why != "" {
		lines := s.Broken(why, room, atlas.LongPx, sans)
		y = bottom - len(lines)*atlas.LongStep
		bottom = y - atlas.LongStep
		for _, l := range lines {
			y += atlas.LongStep
			s.Label(l, image.Pt(mid, y), room, atlas.LongPx, sans, canvas.Middle)
		}
	}
	if len(key) > 0 {
		for _, row := range s.keyRows(key, room) {
			y -= line
			bottom -= line
			s.atomKey(image.Pt(mid+s.atomKeyWide(row)/2, y), row)
		}
	}
	draw(image.Rect(r.Min.X+inside, r.Min.Y+inside, r.Max.X-inside, bottom))
}

// keyRows is a key on one line or on two, the lower one first.
func (s *sheet) keyRows(of []application.AtomKind, room int) [][]application.AtomKind {
	if s.atomKeyWide(of) <= room {
		return [][]application.AtomKind{of}
	}
	half := (len(of) + 1) / 2
	return [][]application.AtomKind{of[half:], of[:half]}
}

// lettered are the measures of a structural formula in pixels: its letters, by how
// long its joins are.
const (
	largestLetter = 50
	letterShare   = 0.5  // of a join
	gapShare      = 0.66 // from a letter's middle to where a join ends, of the letter
	bandShare     = 0.12
	offShare      = 0.32 // from one line of a double join to the next
)

// formula draws a structural formula (FR-191): a corner with no letter is carbon.
func (s *sheet) formula(r image.Rectangle, of molecules.Skeleton) {
	lo, hi := point{math.Inf(1), math.Inf(1)}, point{math.Inf(-1), math.Inf(-1)}
	for _, c := range of.Corners {
		for i, v := range c.At {
			lo[i], hi[i] = min(lo[i], v), max(hi[i], v)
		}
	}
	long := 0.0
	for _, j := range of.Joins {
		a, b := of.Corners[j.A].At, of.Corners[j.B].At
		long += math.Hypot(a[0]-b[0], a[1]-b[1]) / float64(len(of.Joins))
	}
	// The letters are as large as leaves room for them at the edges.
	const aside, over = 1.7, 0.7 // what a letter with its hydrogens takes, in its size
	px, scale := largestLetter, 0.0
	for ; px >= atlas.LeastPx; px-- {
		wide, tall := float64(r.Dx())-2*aside*float64(px), float64(r.Dy())-2*over*float64(px)
		scale = min(wide/max(hi[0]-lo[0], long), tall/max(hi[1]-lo[1], long), largestLetter/letterShare/long)
		if long*scale*letterShare >= float64(px) {
			break
		}
	}
	px = max(px, atlas.LeastPx)
	at := func(c molecules.Corner) point {
		return point{float64(r.Min.X+r.Max.X)/2 + (c.At[0]-(lo[0]+hi[0])/2)*scale, float64(r.Min.Y+r.Max.Y)/2 - (c.At[1]-(lo[1]+hi[1])/2)*scale}
	}
	const thinnest = 3
	for _, j := range of.Joins {
		a, b := at(of.Corners[j.A]), at(of.Corners[j.B])
		apart := math.Hypot(b[0]-a[0], b[1]-a[1])
		end := func(c molecules.Corner) float64 {
			if c.Letter == "" {
				return 0
			}
			return gapShare * float64(px) / apart
		}
		from, to := end(of.Corners[j.A]), end(of.Corners[j.B])
		a, b = point{a[0] + (b[0]-a[0])*from, a[1] + (b[1]-a[1])*from}, point{b[0] + (a[0]-b[0])*to, b[1] + (a[1]-b[1])*to}
		solids.Joins(s.Canvas, a, b, j.Order, max(thinnest, bandShare*float64(px)), offShare*float64(px))
	}
	for _, c := range of.Corners {
		if c.Letter != "" {
			s.letter(at(c), c, px)
		}
	}
}

// letter draws an atom of a structural formula with its hydrogens beside it.
func (s *sheet) letter(at point, c molecules.Corner, px int) {
	const st, line = canvas.SansBold, 0.92
	x, y := int(at[0]), int(at[1])+screens.LabelDrop(px)
	half := s.WidthOf(c.Letter, px, st) / 2
	hydrogens := ""
	if c.Hydrogens > 0 {
		hydrogens = hydrogen
		if c.Hydrogens > 1 {
			hydrogens += string('₀' + rune(c.Hydrogens)) // never more than four
		}
	}
	charge := strings.Repeat("⁺", max(0, c.Charge)) + strings.Repeat("⁻", max(0, -c.Charge))
	switch c.Side {
	case molecules.Left:
		s.Say(charge+hydrogens+c.Letter, image.Pt(x+half, y), px, st, theme.Black, canvas.End)
		return
	case molecules.Over:
		s.Say(hydrogens, image.Pt(x-half, y-int(line*float64(px))), px, st, theme.Black, start)
		hydrogens = ""
	case molecules.Under:
		s.Say(hydrogens, image.Pt(x-half, y+int(line*float64(px))), px, st, theme.Black, start)
		hydrogens = ""
	}
	s.Say(c.Letter+hydrogens+charge, image.Pt(x-half, y), px, st, theme.Black, start)
}

// moleculesTile draws one molecule.
func (s *sheet) moleculesTile(r image.Rectangle, of application.MoleculesTile) {
	s.solid(r, of.Solid, squareOn)
}
