package app

import (
	"image"
	"testing"

	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/keys"

	"inkmatter/internal/application"
	"inkmatter/internal/domain/elements"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/paint"
)

var letters = layout.Portrait.Lists.Keys

const (
	hydrogen = 1
	iron26   = 26
	copper   = 29
)

// ringed is what a Ring of a nuclide has as its number, as paint.Ringed reads it.
func ringed(z, n int) int {
	for at := range 200_000 {
		if a, b := paint.Ringed(at); a == z && b == n {
			return at
		}
	}
	return -1
}

// FR-020 to FR-026: an element chosen, the property the table shows, the page of
// an element and the ones beside it.
func TestTheElements(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Elements)
	r.does(paint.Cell, copper)
	r.sees("with Copper")
	r.does(paint.Show, 0)
	r.sees("properties at Family")
	r.does(paint.Back, 0)
	r.sees("table by 0")
	r.does(paint.Show, 0)
	r.sees("properties")
	r.does(paint.Shade, int(elements.Melting))
	r.sees("table by 8 with Copper")
	r.does(paint.About, 0)
	r.sees("element Copper")
	r.does(paint.Move, 1)
	r.sees("element Zinc")
	r.does(paint.Go, layout.NavFirst)
	r.sees("table by 8 with Zinc")
	r.does(paint.Go, layout.NavContents)
	r.sees("front")
}

// FR-030: two elements, either of them changed, with a way back out of the
// question.
func TestComparing(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Elements)
	r.does(paint.Compare, 1)
	r.sees("Which element beside iron?")
	r.does(paint.Back, 0)
	r.sees("table by 0 with Iron: ")
	r.does(paint.Compare, 1)
	r.sees("Which element beside iron?")
	r.does(paint.Cell, copper)
	r.sees("compared Iron and Copper")
	r.does(paint.Compare, 0)
	r.sees("Which element beside copper?")
	r.does(paint.Cell, hydrogen)
	r.sees("compared Hydrogen and Copper")
	r.does(paint.About, 0)
	r.sees("element Hydrogen")
	r.does(paint.Beneath, 0)
	r.sees("round Hydrogen-1")
}

// FR-039 to FR-049: the towers, the chart, the region with its arrows and one
// nuclide with its curve.
func TestTheNuclides(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Nuclides)
	r.does(paint.Whole, 0)
	r.sees("chart")
	r.does(paint.Pick, 0)
	r.sees(application.PickRegion)
	r.does(paint.Cell, iron26)
	r.sees("round Iron-")
	r.does(paint.Shift, 3)
	r.sees("region from")
	r.does(paint.Go, layout.NavFirst)
	r.sees("towers")
	r.does(paint.Whole, 0)
	r.sees("chart")
	r.along(paint.Chart, 0.999) // the nearest nuclide to an empty corner
	r.sees("region from")
	r.does(paint.Whole, 0)
	r.sees("chart")
	r.does(paint.Pick, 0)
	r.sees(application.PickRegion)
	r.does(paint.Cell, 6)
	r.sees("round Carbon-12")
	r.does(paint.Ring, ringed(6, 8))
	r.sees("round Carbon-14")
	r.does(paint.OpenNuclide, 0)
	r.sees("nuclide Carbon-14, 2 half-lives")
	r.does(paint.Pass, 1)
	r.sees("3 half-lives")
	r.along(paint.Along, 0)
	r.sees("0 half-lives")
	r.does(paint.Move, -1)
	r.sees("nuclide Carbon-13")
	r.does(paint.OnChart, 0)
	r.sees("round Carbon-13")
	r.does(paint.OpenNuclide, 0)
	r.sees("nuclide Carbon-13")
	r.does(paint.Everything, 0)
	r.sees("nucleus Carbon-13")
	r.does(paint.Becomes, 0)
	r.sees("chain: What carbon-13 becomes")
	r.does(paint.Everything, 0)
	r.sees("nucleus Carbon-13")
	r.does(paint.OpenNuclide, 0)
	r.sees("nuclide Carbon-13")
	r.does(paint.About, 6)
	r.sees("element Carbon")
	r.does(paint.Everything, 0)
	r.sees("sheet Carbon")
	r.does(paint.About, 6)
	r.sees("element Carbon")
}

// FR-039: a tap on a tower opens it on its own; one between them does nothing.
func TestTheTowers(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Nuclides)
	area := r.box(paint.Tower, 0)
	r.taps(area.Min) // no tower stands in the corner
	r.sees("towers")
	r.taps(area.Min.Add(area.Size().Div(2)))
	r.sees("tower of ")
}

// FR-050: a tower on its own, the nuclide of a slab tapped, the way back and the
// other ways on. The Nuclides tile leads to all the towers again (FR-009).
func TestOneTower(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Nuclides)
	r.does(paint.Pick, 0)
	r.sees(application.PickRegion)
	r.does(paint.Cell, 6)
	r.sees("tower of Carbon")
	area := r.box(paint.Slab, 0)
	r.taps(area.Min.Add(image.Pt(1, 1))) // over the slabs' far edge
	r.sees("tower of Carbon")
	const upToSeventh = 0.47 // of the area, from its foot to the words of the seventh slab
	r.taps(image.Pt(area.Max.X-1, area.Max.Y-int(upToSeventh*float64(area.Dy()))))
	r.sees("nuclide Carbon-14")
	r.does(paint.OpenTower, 6)
	r.sees("tower of Carbon")
	r.does(paint.Move, 1)
	r.sees("tower of Nitrogen")
	r.does(paint.OnChart, 0)
	r.sees("round Nitrogen-14")
	r.does(paint.Go, layout.NavContents)
	r.sees("front")
	r.does(paint.Open, 1)
	r.sees("towers")
	r.taps(r.box(paint.Tower, 0).Min.Add(r.box(paint.Tower, 0).Size().Div(2)))
	r.sees("tower of ")
	at, _ := r.places.page.First(paint.About)
	r.does(paint.About, at)
	r.sees("element ")
}

// FR-014: a search typed, turned to another page and opened.
func TestFinding(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Elements)
	r.does(paint.Go, layout.NavFind)
	r.sees(`find ""`)
	r.key(letters, "c", keys.Typing)
	r.sees(`find "c", page 0`)
	r.does(paint.Turn, 1)
	r.sees("page 1")
	r.key(letters, "", keys.Delete)
	r.sees(`find "", page 0`)
	r.types(letters, "carbon")
	r.key(letters, "", keys.Space)
	r.sees(`find "carbon "`)
	r.types(letters, "1")
	r.key(letters, "4", keys.Typing)
	r.sees(`find "carbon 14"`, "Carbon-14")
	i, _ := r.places.page.First(paint.Look)
	r.does(paint.Look, i)
	r.sees("nuclide Carbon-14")
}

// FR-006 and FR-007: a page kept is there after a restart; one that cannot be
// is said not to be.
func TestBookmarks(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Elements)
	r.does(paint.Cell, copper)
	r.sees("Copper")
	r.does(paint.Go, layout.NavBookmarks)
	r.sees("bookmarks 0, page 0, keeps true")
	r.does(paint.Keep, 0)
	r.sees("bookmarks 1", application.NoteKept)
	r.does(paint.Back, 0)
	r.sees("table")
	r.menu(layout.MenuClose)
	commonkit.Stopped(t, r.done)
	if !r.log.Says("closed from the menu") {
		t.Error("the log does not say why it closed")
	}

	again := newRig(t)
	again.store = r.store
	again.start()
	again.sees("front") // FR-009
	again.does(paint.Go, layout.NavBookmarks)
	again.sees("bookmarks 1", "keeps false")
	again.does(paint.Bookmark, 0)
	again.sees("table by 0 with Copper")
	again.does(paint.Go, layout.NavBookmarks)
	again.sees("bookmarks 1")
	again.store.Err = commonkit.ErrDown
	again.does(paint.Remove, 0)
	again.sees("bookmarks 1", application.NoteNotKept)
	again.store.Err = nil
	again.does(paint.Remove, 0)
	again.sees("bookmarks 0")
}

// FR-008: every screen is drawn for the way the tablet is turned, keeps what it
// showed and answers taps there.
func TestTurning(t *testing.T) {
	t.Parallel()
	region := func(r *rig) {
		r.does(paint.Whole, 0)
		r.sees("chart")
		r.does(paint.Pick, 0)
		r.sees(application.PickRegion)
		r.does(paint.Cell, iron26)
	}
	for name, c := range map[string]struct {
		on    application.Subject
		get   func(*rig)
		shows string
		act   paint.Act
		at    int
		then  string
	}{
		"front":    {application.Front, func(*rig) {}, "front", paint.Open, 0, "table"},
		"table":    {application.Elements, func(r *rig) { r.does(paint.Cell, copper) }, "Copper", paint.Cell, iron26, "Iron"},
		"element":  {application.Elements, func(r *rig) { r.does(paint.About, 0) }, "element Iron", paint.Move, 1, "element Cobalt"},
		"question": {application.Elements, func(r *rig) { r.does(paint.Compare, 1) }, "beside iron", paint.Cell, copper, "compared Iron and Copper"},
		"show":     {application.Elements, func(r *rig) { r.does(paint.Show, 0) }, "properties", paint.Shade, 2, "table by 2"},
		"chart":    {application.Nuclides, func(r *rig) { r.does(paint.Whole, 0) }, "chart", paint.Pick, 0, application.PickRegion},
		"tower": {application.Nuclides, func(r *rig) {
			r.does(paint.Pick, 0)
			r.sees(application.PickRegion)
			r.does(paint.Cell, iron26)
		}, "tower of Iron", paint.Move, -1, "tower of Manganese"},
		"region": {application.Nuclides, region, "round Iron-", paint.OpenNuclide, 0, "nuclide Iron-"},
		"find": {application.Elements, func(r *rig) {
			r.does(paint.Go, layout.NavFind)
			r.sees("find")
			r.key(letters, "b", keys.Typing)
		}, `find "b"`, paint.Back, 0, "table"},
		"bookmarks": {application.Elements, func(r *rig) { r.does(paint.Go, layout.NavBookmarks) }, "bookmarks 0", paint.Keep, 0, "bookmarks 1"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := opened(t, c.on)
			c.get(r)
			if name != "front" {
				r.sees(c.shows)
			}
			r.screen.Turn(t, surface.Landscape)
			if f := r.sees(c.shows); f.Layout != surface.Landscape {
				t.Error("it was not drawn turned")
			}
			r.does(c.act, c.at)
			r.sees(c.then)
		})
	}
}

// FR-010: the corner menu with the figures' sources, which go back to it.
func TestTheMenu(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Elements)
	r.menu(layout.MenuFigures)
	r.sees("licence " + application.FiguresName)
	r.screen.TapIn(layout.Portrait.StoryBack)
	r.sees("menu")
	r.screen.TapIn(layout.Portrait.Menu[layout.MenuAbout])
	r.sees("about")
	r.screen.TapIn(layout.Portrait.AboutBack)
	r.sees("menu")
	r.screen.TapIn(layout.Portrait.Menu[layout.MenuBack])
	r.sees("table")
	r.menu(layout.MenuFigures)
	r.sees("licence")
	r.screen.Close()
	commonkit.Stopped(t, r.done)
}

// A page that cannot be drawn says so; the log has the reason.
func TestAFault(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.boom = true
	r.start()
	r.sees("front")
	r.does(paint.Open, r.tile(application.Nuclides))
	r.sees("towers")
	r.does(paint.Whole, 0)
	r.sees("message " + InternalFault + ": paint bug")
	if !r.log.Says("panic: paint bug") {
		t.Error("the log does not say what failed")
	}
	r.does(paint.Menu, 0) // the way out stays
	r.sees("menu")
}
