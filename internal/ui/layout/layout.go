// Package layout is where everything sits on the atlas's screens, in pixels, in
// each layout: the places of the approved drawings and of the screens made to
// match them. It draws nothing.
package layout

import (
	"image"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/screens"
)

// The corner menu's buttons, top to bottom (FR-010).
const (
	MenuFigures = iota
	MenuAbout
	MenuLicence
	MenuClose
	MenuBack
	MenuButtons
)

// The controls along the foot of a page: NavFirst goes to the page its subject
// opens on.
const (
	NavContents = iota
	NavFirst
	NavFind
	NavNotes
	NavBookmarks
	NavBack // out of a question
)

// Margin is the empty edge at each side of a screen; Side that of a portrait
// page's words.
const (
	Margin = 40
	Side   = 60
)

// Type sizes in pixels (NFR-LEGIBLE-001): sentences, buttons and figures are
// LongPx or more; what is smaller labels a drawing, notes, counts or credits.
const (
	AppPx     = 120
	NamePx    = 68
	TitlePx   = 64
	TilePx    = 62
	CountPx   = 60
	ReadPx    = 52
	KindPx    = 50
	FigurePx  = 46
	LongPx    = 44
	LabelPx   = 42
	SmallPx   = 40
	KeyPx     = 38
	AxisPx    = 34
	AppNamePx = 32
	LeastPx   = 30
)

// LongStep is from one line of LongPx to the next.
const LongStep = 56

// The head of every page: the icon, the title over the app's name and the rule
// beneath them.
const (
	TitleY    = 68
	AppNameY  = 112
	KindY     = 80
	HeadRule  = 128
	KindLeft  = 180
	KindRight = 60 // from the right edge, in portrait
	headSide  = 100
	headLeft  = 44
	headTop   = 14
)

func rect(x, y, w, h int) image.Rectangle { return screens.Rect(x, y, w, h) }

// Column is where words and figures go: from X, Room wide, their title on the
// baseline TitleY.
type Column struct{ X, Room, TitleY int }

// Geometry is one layout. The embedded one is the shared screens'; Reader the
// shared story page as the article and the lists use it.
type Geometry struct {
	screens.Geometry
	Reader screens.Geometry

	NavRule, NavY, CreditY int
	MenuControl            image.Rectangle
	Icon                   image.Rectangle

	Front   Front
	Table   Table
	Element Element
	Compare Compare
	Towers  Towers
	Upright Upright
	Chart   Chart
	Region  Region
	Nuclide Nuclide
	Lists   Lists
	Sheet   Sheet
	Nucleus Nucleus
	Chain   Chain
	Pager   Pager

	Phases     Phases
	Substances Substances
	Substance  Substance
	Setting    Setting
	Path       Path
	Families   Families
	Family     Family
	Ranked     Ranked
	Material   Material
	Solids     Solids
	Notes      Notes

	Superconductors  Superconductors
	Spectra          Spectra
	Crystals         Crystals
	Electromagnetism Electromagnetism
	Extremes         Extremes
	Molecules        Molecules
}

// Wide reports whether g is the landscape layout.
func (g Geometry) Wide() bool { return g.Width > g.Height }

// Room is the width between the margins.
func (g Geometry) Room() int { return g.Width - Margin - Margin }

// Foot is the lowest a page's own parts reach: the credit is under it.
func (g Geometry) Foot() int { return g.CreditY - LeastPx }

// For is the geometry of layout l.
func For(l surface.Layout) Geometry {
	if l == surface.Portrait {
		return Portrait
	}
	return Landscape
}

const (
	footTall = 156 // from the rule over the controls to the frame's foot
	navDrop  = 40
	creditUp = 24
	menuBars = 64
	barUp    = 176 // from that rule up to the buttons that turn pages
)

// base fills in what both layouts share.
func base(l surface.Layout) Geometry {
	g := Geometry{Geometry: screens.For(l, MenuButtons)}
	g.NavRule = g.Height - footTall
	g.NavY, g.CreditY = g.NavRule+navDrop, g.NavRule-creditUp
	g.MenuControl = rect(g.Width-Margin-menuBars, g.NavY, menuBars, screens.FootHeight)
	g.Icon = rect(headLeft, headTop, headSide, headSide)
	g.Reader = g.Paged(Margin, g.NavRule-barUp, 0)
	g.lists()
	g.sheets()
	g.substances()
	g.families()
	g.nuclei()
	g.superconductors()
	g.spectra()
	g.crystals()
	g.electromagnetism()
	g.extremes()
	g.molecules()
	return g
}

// The two layouts.
var (
	Landscape = landscape()
	Portrait  = portrait()
)

// Lists is where a list's parts sit: the button over the bookmarks and the halves
// it shares with a second, a list's rows, the search's over its keys and the buttons of the properties.
type Lists struct {
	Action      image.Rectangle
	Halves      [2]image.Rectangle
	Rows, Found []image.Rectangle
	Typed       image.Rectangle
	Keys        []keys.Key
	Shades      []image.Rectangle
}

// letters are the rows of the search's board: nuclides have figures in their
// names.
var letters = []string{"1234567890", "qwertyuiop", "asdfghjkl", "zxcvbnm"}

func (g *Geometry) lists() {
	const (
		top       = 150
		actionH   = 110
		rowHeight = 150
		gap       = 20
		shades    = 13
		shadeH    = 130
	)
	across := 1
	if g.Wide() {
		across = 2
	}
	bar := g.Reader.StoryBack.Min.Y - gap
	l := &g.Lists
	l.Action = rect(Margin, top, g.Room(), actionH)
	half := (g.Room() - gap) / len(l.Halves)
	for i := range l.Halves {
		l.Halves[i] = rect(Margin+i*(half+gap), top, half, actionH)
	}
	for y := l.Action.Max.Y + gap; y+rowHeight <= bar; y += rowHeight {
		l.Rows = append(l.Rows, rect(Margin, y, g.Room(), rowHeight))
	}
	l.Typed = l.Action
	board := bar - keys.Tall(letters)
	l.Keys = keys.Board(image.Pt(Margin, board), g.Room(), letters)
	w := (g.Room() - (across-1)*Margin) / across
	for y := l.Typed.Max.Y + gap; y+rowHeight <= board; y += rowHeight {
		for i := range across {
			l.Found = append(l.Found, rect(Margin+i*(w+Margin), y, w, rowHeight))
		}
	}
	across++
	w = (g.Room() - (across-1)*gap) / across
	for i := range shades {
		l.Shades = append(l.Shades, rect(Margin+i%across*(w+gap), top+gap+i/across*(shadeH+gap), w, shadeH))
	}
}
