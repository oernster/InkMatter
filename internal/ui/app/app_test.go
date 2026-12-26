package app

import (
	"image"
	"testing"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"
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
	r.Does(paint.Cell, copper)
	r.Sees("with Copper")
	r.Does(paint.Show, 0)
	r.Sees("properties at Family")
	r.Does(atlas.Back, 0)
	r.Sees("table by 0")
	r.Does(paint.Show, 0)
	r.Sees("properties")
	r.Does(paint.Shade, int(elements.Melting))
	r.Sees("table by 8 with Copper")
	r.Does(paint.About, 0)
	r.Sees("element Copper")
	r.Does(atlas.Move, 1)
	r.Sees("element Zinc")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("table by 8 with Zinc")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
}

// FR-030: two elements, either of them changed, with a way back out of the
// question.
func TestComparing(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Elements)
	r.Does(paint.Compare, 1)
	r.Sees("Which element beside iron?")
	r.Does(atlas.Back, 0)
	r.Sees("table by 0 with Iron: ")
	r.Does(paint.Compare, 1)
	r.Sees("Which element beside iron?")
	r.Does(paint.Cell, copper)
	r.Sees("compared Iron and Copper")
	r.Does(paint.Compare, 0)
	r.Sees("Which element beside copper?")
	r.Does(paint.Cell, hydrogen)
	r.Sees("compared Hydrogen and Copper")
	r.Does(paint.About, 0)
	r.Sees("element Hydrogen")
	r.Does(paint.Beneath, 0)
	r.Sees("round Hydrogen-1")
}

// FR-039 to FR-049: the towers, the chart, the region with its arrows and one
// nuclide with its curve.
func TestTheNuclides(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Nuclides)
	r.Does(paint.Whole, 0)
	r.Sees("chart")
	r.Does(paint.Pick, 0)
	r.Sees(application.PickRegion)
	r.Does(paint.Cell, iron26)
	r.Sees("round Iron-")
	r.Does(paint.Shift, 3)
	r.Sees("region from")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("towers")
	r.Does(paint.Whole, 0)
	r.Sees("chart")
	r.Along(paint.Chart, 0.999) // the nearest nuclide to an empty corner
	r.Sees("region from")
	r.Does(paint.Whole, 0)
	r.Sees("chart")
	r.Does(paint.Pick, 0)
	r.Sees(application.PickRegion)
	r.Does(paint.Cell, 6)
	r.Sees("round Carbon-12")
	r.Does(paint.Ring, ringed(6, 8))
	r.Sees("round Carbon-14")
	r.Does(paint.OpenNuclide, 0)
	r.Sees("nuclide Carbon-14, 2 half-lives")
	r.Does(paint.Pass, 1)
	r.Sees("3 half-lives")
	r.Along(paint.Along, 0)
	r.Sees("0 half-lives")
	r.Does(atlas.Move, -1)
	r.Sees("nuclide Carbon-13")
	r.Does(paint.OnChart, 0)
	r.Sees("round Carbon-13")
	r.Does(paint.OpenNuclide, 0)
	r.Sees("nuclide Carbon-13")
	r.Does(paint.Everything, 0)
	r.Sees("nucleus Carbon-13")
	r.Does(paint.Becomes, 0)
	r.Sees("chain: What carbon-13 becomes")
	r.Does(paint.Everything, 0)
	r.Sees("nucleus Carbon-13")
	r.Does(paint.OpenNuclide, 0)
	r.Sees("nuclide Carbon-13")
	r.Does(paint.About, 6)
	r.Sees("element Carbon")
	r.Does(paint.Everything, 0)
	r.Sees("sheet Carbon")
	r.Does(paint.About, 6)
	r.Sees("element Carbon")
}

// FR-039: a tap on a tower opens it on its own; one between them does nothing.
func TestTheTowers(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Nuclides)
	area := r.Box(paint.Tower, 0)
	r.Screen.Tap(area.Min) // no tower stands in the corner
	r.Sees("towers")
	r.Screen.Tap(area.Min.Add(area.Size().Div(2)))
	r.Sees("tower of ")
}

// FR-050: a tower on its own, the nuclide of a slab tapped, the way back and the
// other ways on. The Nuclides tile leads to all the towers again (FR-009).
func TestOneTower(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Nuclides)
	r.Does(paint.Pick, 0)
	r.Sees(application.PickRegion)
	r.Does(paint.Cell, 6)
	r.Sees("tower of Carbon")
	area := r.Box(paint.Slab, 0)
	r.Screen.Tap(area.Min.Add(image.Pt(1, 1))) // over the slabs' far edge
	r.Sees("tower of Carbon")
	const upToSeventh = 0.47 // of the area, from its foot to the words of the seventh slab
	r.Screen.Tap(image.Pt(area.Max.X-1, area.Max.Y-int(upToSeventh*float64(area.Dy()))))
	r.Sees("nuclide Carbon-14")
	r.Does(paint.OpenTower, 6)
	r.Sees("tower of Carbon")
	r.Does(atlas.Move, 1)
	r.Sees("tower of Nitrogen")
	r.Does(paint.OnChart, 0)
	r.Sees("round Nitrogen-14")
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
	r.Does(atlas.Open, 1)
	r.Sees("towers")
	r.Screen.Tap(r.Box(paint.Tower, 0).Min.Add(r.Box(paint.Tower, 0).Size().Div(2)))
	r.Sees("tower of ")
	at, _ := r.Places.Page.First(paint.About)
	r.Does(paint.About, at)
	r.Sees("element ")
}

// FR-014: a search typed, turned to another page and opened.
func TestFinding(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Elements)
	r.Does(atlas.Go, atlas.NavFind)
	r.Sees(`find ""`)
	r.Key(letters, "c", keys.Typing)
	r.Sees(`find "c", page 0`)
	r.Does(atlas.Turn, 1)
	r.Sees("page 1")
	r.Key(letters, "", keys.Delete)
	r.Sees(`find "", page 0`)
	r.Types(letters, "carbon")
	r.Key(letters, "", keys.Space)
	r.Sees(`find "carbon "`)
	r.Types(letters, "1")
	r.Key(letters, "4", keys.Typing)
	r.Sees(`find "carbon 14"`, "Carbon-14")
	i, _ := r.Places.Page.First(atlas.Look)
	r.Does(atlas.Look, i)
	r.Sees("nuclide Carbon-14")
}

// FR-006 and FR-007: a page kept is there after a restart; one that cannot be
// is said not to be.
func TestBookmarks(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Elements)
	r.Does(paint.Cell, copper)
	r.Sees("Copper")
	r.Does(atlas.Go, atlas.NavBookmarks)
	r.Sees("bookmarks 0, page 0, keeps true")
	r.Does(atlas.Keep, 0)
	r.Sees("bookmarks 1", worded.NoteKept)
	r.Does(atlas.Back, 0)
	r.Sees("table")
	r.Menu(atlas.MenuClose)
	commonkit.Stopped(t, r.Done)
	if !r.Log.Says("closed from the menu") {
		t.Error("the log does not say why it closed")
	}

	again := newRig(t)
	again.store = r.store
	again.start()
	again.Sees("front") // FR-009
	again.Does(atlas.Go, atlas.NavBookmarks)
	again.Sees("bookmarks 1", "keeps false")
	again.Does(atlas.Bookmark, 0)
	again.Sees("table by 0 with Copper")
	again.Does(atlas.Go, atlas.NavBookmarks)
	again.Sees("bookmarks 1")
	again.store.Err = commonkit.ErrDown
	again.Does(atlas.Remove, 0)
	again.Sees("bookmarks 1", worded.NoteNotKept)
	again.store.Err = nil
	again.Does(atlas.Remove, 0)
	again.Sees("bookmarks 0")
}

// FR-008: every screen is drawn for the way the tablet is turned, keeps what it
// showed and answers taps there.
func TestTurning(t *testing.T) {
	t.Parallel()
	region := func(r *rig) {
		r.Does(paint.Whole, 0)
		r.Sees("chart")
		r.Does(paint.Pick, 0)
		r.Sees(application.PickRegion)
		r.Does(paint.Cell, iron26)
	}
	for name, c := range map[string]struct {
		on    application.Subject
		get   func(*rig)
		shows string
		act   atlas.Act
		at    int
		then  string
	}{
		"front":    {application.Front, func(*rig) {}, "front", atlas.Open, 0, "table"},
		"table":    {application.Elements, func(r *rig) { r.Does(paint.Cell, copper) }, "Copper", paint.Cell, iron26, "Iron"},
		"element":  {application.Elements, func(r *rig) { r.Does(paint.About, 0) }, "element Iron", atlas.Move, 1, "element Cobalt"},
		"question": {application.Elements, func(r *rig) { r.Does(paint.Compare, 1) }, "beside iron", paint.Cell, copper, "compared Iron and Copper"},
		"show":     {application.Elements, func(r *rig) { r.Does(paint.Show, 0) }, "properties", paint.Shade, 2, "table by 2"},
		"chart":    {application.Nuclides, func(r *rig) { r.Does(paint.Whole, 0) }, "chart", paint.Pick, 0, application.PickRegion},
		"tower": {application.Nuclides, func(r *rig) {
			r.Does(paint.Pick, 0)
			r.Sees(application.PickRegion)
			r.Does(paint.Cell, iron26)
		}, "tower of Iron", atlas.Move, -1, "tower of Manganese"},
		"region": {application.Nuclides, region, "round Iron-", paint.OpenNuclide, 0, "nuclide Iron-"},
		"find": {application.Elements, func(r *rig) {
			r.Does(atlas.Go, atlas.NavFind)
			r.Sees("find")
			r.Key(letters, "b", keys.Typing)
		}, `find "b"`, atlas.Back, 0, "table"},
		"bookmarks": {application.Elements, func(r *rig) { r.Does(atlas.Go, atlas.NavBookmarks) }, "bookmarks 0", atlas.Keep, 0, "bookmarks 1"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := opened(t, c.on)
			c.get(r)
			if name != "front" {
				r.Sees(c.shows)
			}
			r.Screen.Turn(t, surface.Landscape)
			if f := r.Sees(c.shows); f.Layout != surface.Landscape {
				t.Error("it was not drawn turned")
			}
			r.Does(c.act, c.at)
			r.Sees(c.then)
		})
	}
}

// FR-010: the corner menu with the figures' sources, which go back to it.
func TestTheMenu(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Elements)
	r.Menu(atlas.MenuFigures)
	r.Sees("licence " + worded.FiguresName)
	r.Screen.TapIn(layout.Portrait.StoryBack)
	r.Sees("menu")
	r.Screen.TapIn(layout.Portrait.Menu[atlas.MenuAbout])
	r.Sees("about")
	r.Screen.TapIn(layout.Portrait.AboutBack)
	r.Sees("menu")
	r.Screen.TapIn(layout.Portrait.Menu[atlas.MenuBack])
	r.Sees("table")
	r.Menu(atlas.MenuFigures)
	r.Sees("licence")
	r.Screen.Close()
	commonkit.Stopped(t, r.Done)
}

// A page that cannot be drawn says so; the log has the reason.
func TestAFault(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.boom = true
	r.start()
	r.Sees("front")
	r.Does(atlas.Open, r.tile(application.Nuclides))
	r.Sees("towers")
	r.Does(paint.Whole, 0)
	r.Sees("message " + InternalFault + ": paint bug")
	if !r.Log.Says("panic: paint bug") {
		t.Error("the log does not say what failed")
	}
	r.Does(atlas.Menu, 0) // the way out stays
	r.Sees("menu")
}
