// Package paint draws the atlas's frames in one layout, each with the places on
// it that answer a tap, so that what is drawn and what answers cannot differ. It
// places what the application worded; it words nothing itself but its own
// buttons and the labels of its drawings.
package paint

import (
	"fmt"
	"image"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/application/story"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/reader"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/spots"

	"inkmatter/internal/application"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/theme"
)

// Spot is a place on a frame that answers a tap.
type Spot = spots.Spot[Act]

// Drawn is a frame with the places on it that answer. Cut are the words that had
// to be shortened to fit, of which there are none.
type Drawn struct {
	Frame *image.RGBA
	Spots []Spot
	Cut   []string
}

// menuButtons are the menu's buttons in their places, all but Close, which names
// the app.
var menuButtons = [layout.MenuButtons]string{
	layout.MenuFigures: application.FiguresName, layout.MenuAbout: screens.AboutLabel,
	layout.MenuLicence: screens.LicenceLabel, layout.MenuBack: screens.BackLabel,
}

// Credits are what About says the atlas ships from others (FR-003).
var Credits = []screens.Credit{
	{Project: "Nuclides: the IAEA's LiveChart of Nuclides", Terms: "See About these figures"},
	{Project: "Figures of the elements and words: Wikipedia", Terms: "CC BY-SA 4.0"},
}

// Painter draws frames in one layout's geometry.
type Painter struct {
	g       layout.Geometry
	fonts   *canvas.Fonts
	screens *screens.Painter
	reader  *screens.Painter
	about   screens.About
	// icon and mark are the app's icon as drawn on the pages and on the front
	// one; nil for none.
	icon, mark image.Image
}

// New is a painter drawing in g with fonts for the app about describes.
func New(g layout.Geometry, fonts *canvas.Fonts, about screens.About) *Painter {
	p := &Painter{g: g, fonts: fonts, about: about, screens: screens.NewPainter(g.Geometry, fonts), reader: screens.NewPainter(g.Reader, fonts)}
	if m := about.Mark; m != nil {
		at := func(r image.Rectangle) image.Image { return canvas.Fit(m, canvas.Inside(m.Bounds().Size(), r.Size())) }
		p.icon, p.mark = at(g.Icon), at(g.Front.Mark)
	}
	return p
}

// Has reports whether every style an article is drawn in has a letter for r.
func Has(fonts *canvas.Fonts) func(rune) bool {
	return func(r rune) bool { return fonts.Has(r, canvas.Sans, canvas.SansBold, canvas.SerifItalic) }
}

// Geometry is where everything sits; Shared where the shared screens' parts do.
func (p *Painter) Geometry() layout.Geometry { return p.g }
func (p *Painter) Shared() screens.Geometry  { return p.g.Geometry }

// Menu draws the corner menu (FR-008).
func (p *Painter) Menu() *image.RGBA {
	labels := menuButtons
	labels[layout.MenuClose] = screens.CloseLabel(p.about.Title)
	return p.screens.Menu(labels[:])
}

// About draws the About screen.
func (p *Painter) About(a screens.About) *image.RGBA { return p.screens.About(a) }

// Choices draws a list of choices.
func (p *Painter) Choices(title string, labels []string, marked int) *image.RGBA {
	return p.screens.Choices(title, labels, marked)
}

// Story and Licence draw a page of the licence or of the figures' sources, whose
// Back goes back to the menu.
func (p *Painter) Story(v story.View, page int) *image.RGBA {
	return p.screens.Story(v, page, screens.BackLabel)
}

func (p *Painter) Licence(v story.View, page int) *image.RGBA { return p.Story(v, page) }

// StoryPages is how many pages they take.
func (p *Painter) StoryPages(v story.View) int { return p.screens.StoryPages(v) }

// Message draws a screen that says something in words, with the menu's button.
func (p *Painter) Message(title, detail string) Drawn {
	return Drawn{Frame: p.screens.Fault(title, detail, p.g.MenuControl), Spots: []Spot{{Box: p.g.MenuControl, Act: Menu}}}
}

// Lay splits an article into this layout's pages.
func (p *Painter) Lay(v story.View) screens.StoryLayout { return p.reader.LayStory(v) }

// Article draws a page of an article laid out by Lay (FR-010).
func (p *Painter) Article(r reading.Reading, l screens.StoryLayout, page int) Drawn {
	s := p.on(reader.Page(p.reader, p.g.Reader, p.fonts, r, l, page, ""))
	s.Turns(s.g.Reader, page, l.Pages(), Back, Turn)
	return s.menu()
}

// sheet is a frame being drawn.
type sheet struct {
	spots.Sheet[Act]
	p *Painter
	g layout.Geometry
}

func (p *Painter) on(c canvas.Canvas) *sheet {
	return &sheet{Sheet: spots.Sheet[Act]{Canvas: c}, p: p, g: p.g}
}

func (p *Painter) sheet() *sheet { return p.on(canvas.NewWhite(p.fonts, p.g.Width, p.g.Height)) }

// menu draws the corner menu's button alone along the foot and answers the frame.
func (s *sheet) menu() Drawn {
	screens.MenuControl(s.Canvas, s.g.MenuControl)
	s.Spot(s.g.MenuControl, Menu, 0)
	return Drawn{Frame: s.Img, Spots: s.Spots, Cut: s.Cut}
}

const ruleWidth = 3

// head is a page with its icon, its title over the app's name and the word for
// its kind of figure (FR-002).
func (p *Painter) head(of application.Head) *sheet {
	s := p.sheet()
	mid := s.g.Width / 2
	s.picture(p.icon, s.g.Icon)
	s.StyledText(of.Title, mid, layout.TitleY, layout.TitlePx, canvas.SerifBold, theme.Black, canvas.Middle)
	s.StyledText(p.about.Title, mid, layout.AppNameY, layout.AppNamePx, canvas.SerifItalic, theme.Black, canvas.Middle)
	if s.g.Wide() {
		s.StyledText(of.Kind, layout.KindLeft, layout.KindY, layout.KindPx, canvas.Sans, theme.Black, canvas.Start)
	} else {
		s.StyledText(of.Kind, s.g.Width-layout.KindRight, layout.KindY, layout.SmallPx, canvas.Sans, theme.Black, canvas.End)
	}
	s.Fill(image.Rect(0, layout.HeadRule, s.g.Width, layout.HeadRule+ruleWidth), theme.Black)
	return s
}

// foot draws the credit over a page's controls and answers the frame (FR-003).
func (s *sheet) foot(of application.Head) Drawn {
	if lowest := s.lowest(); lowest > s.g.Foot() {
		s.Cut = append(s.Cut, fmt.Sprintf("the foot of %s by %d px", of.Title, lowest-s.g.Foot()))
	}
	s.label(of.Credit, image.Pt(s.g.Width/2, s.g.CreditY), s.g.Room(), layout.LeastPx, canvas.Sans, canvas.Middle)
	s.Fill(image.Rect(0, s.g.NavRule, s.g.Width, s.g.NavRule+ruleWidth), theme.Black)
	along := []control{contents}
	if of.Inner {
		along = append(along, firsts[of.Subject])
	}
	along = append(along, find, bookmarks)
	labels, before := make([]string, len(along)), len(s.Spots)
	for i, c := range along {
		labels[i] = c.label
	}
	draw := func(c canvas.Canvas, i int, _ bool) { along[i].sign.draw(c) }
	s.Foot(s.p.screens, screens.Foot{Labels: labels, Sign: draw, Left: layout.Margin, Top: s.g.NavY, Menu: s.g.MenuControl}, screens.NoControl, Go, Menu)
	for i, c := range along { // what each is among the layout's, not its place
		s.Spots[before+i].At = c.nav
	}
	return Drawn{Frame: s.Img, Spots: s.Spots, Cut: s.Cut}
}

// lowest is how far down what answers a tap reaches.
func (s *sheet) lowest() (y int) {
	for _, p := range s.Spots {
		y = max(y, p.Box.Max.Y)
	}
	return y
}

// picture draws img in the middle of r, if there is one.
func (s *sheet) picture(img image.Image, r image.Rectangle) {
	if img != nil {
		size := img.Bounds().Size()
		s.Picture(img, screens.Rect(r.Min.X+(r.Dx()-size.X)/2, r.Min.Y+(r.Dy()-size.Y)/2, size.X, size.Y))
	}
}
