package app

import (
	"image"
	"testing"

	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/keys"
	"remarkablepro-common/ui/writing"

	"inkmatter/internal/application"
	"inkmatter/internal/domain/facts"
	"inkmatter/internal/domain/fluids"
	"inkmatter/internal/domain/materials"
	"inkmatter/internal/ui/layout"
	"inkmatter/internal/ui/paint"
)

// places among what is built in.
const (
	water      = 0
	heavyWater = 6
	diamond    = 0
	bronze     = 8 // copper
)

// sets types a quantity on the page it is typed on.
func (r *rig) sets(board []keys.Key, figures string) {
	r.t.Helper()
	for _, f := range figures {
		r.press(paint.Digit, board, string(f), keys.Typing)
		r.sees()
	}
}

// FR-060 to FR-065: a substance opened, its diagram tapped, a quantity typed in
// either unit and what is worked out changed.
func TestThePhases(t *testing.T) {
	t.Parallel()
	setting := layout.Portrait.Setting
	r := opened(t, application.Phases)
	r.does(paint.OpenSubstance, water)
	r.sees("substance Water at 298.15 K, 100,000 Pa")
	r.does(paint.Set, int(application.Temperature))
	r.sees("setting Water: temperature, 298.15 K, then Volume")
	r.sets(setting.Keys(false), "300")
	r.press(paint.Digit, setting.Keys(false), "", keys.Delete)
	r.sees("30 K")
	r.does(paint.Degrees, 1)
	r.sees("\u2212243.15 °C")
	r.press(paint.Digit, setting.Keys(true), "", keys.Delete)
	r.sees("\u2212243.1 °C")
	r.press(paint.Digit, setting.Keys(true), "-", keys.Typing)
	r.sees("temperature, 243.1 °C")
	r.does(paint.Work, int(application.Pressure))
	r.sees("then Pressure")
	r.does(paint.Put, 0)
	r.sees("substance Water at 516.25 K")
	r.does(paint.Set, int(application.Volume))
	r.sees("setting Water: volume")
	r.does(paint.Back, 0)
	r.sees("substance Water at 516.25 K")
	r.along(paint.Point, 0.1)
	r.sees("substance Water at ")
	r.does(paint.Move, 1)
	r.sees("substance Heavy water")
	r.does(paint.Everything, 0)
	r.sees("sheet Heavy water")
	r.does(paint.Diagram, heavyWater)
	r.sees("substance Heavy water")
	r.does(paint.Go, layout.NavFirst)
	r.sees("substances from Water")
	r.does(paint.Sort, 0)
	r.sees("substances from Ammonia")
	r.does(paint.ListAs, 1)
	r.sees("diagrams from Ammonia, page 0")
	r.does(paint.Turn, 1)
	r.sees("diagrams from Ammonia, page 1")
	r.does(paint.ListAs, 0)
	r.sees("substances from Ammonia")
}

// A quantity that the state cannot tell is asked for as well.
func TestAQuantityAskedFor(t *testing.T) {
	t.Parallel()
	setting := layout.Portrait.Setting
	r := opened(t, application.Phases)
	r.does(paint.OpenSubstance, water)
	r.sees("substance Water")
	r.does(paint.Set, int(application.Temperature))
	r.sees("setting")
	r.sets(setting.Keys(false), "250") // ice, whose volume the equation does not tell
	r.does(paint.Put, 0)
	r.sees("substance Water at 250 K")
	r.does(paint.Set, int(application.Temperature))
	r.sees("setting")
	r.does(paint.Work, int(application.Pressure))
	r.sees("then Pressure")
	r.does(paint.Put, 0)
	r.sees("setting Water: volume, ")
	r.sets(setting.Keys(false), "2")
	r.does(paint.Put, 0)
	r.sees("substance Water at 250 K")
}

// FR-066: the paths, another figure along one and the way back to the diagram.
func TestThePaths(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Phases)
	r.does(paint.OpenSubstance, water)
	r.sees("substance Water")
	r.does(paint.Graph, 0)
	r.sees("path of Water, warm false, Up: density")
	r.does(paint.Follow, int(fluids.Enthalpy))
	r.sees("Up: enthalpy")
	r.does(paint.Graph, 1)
	r.sees("path of Water, warm true")
	r.does(paint.Diagram, 0)
	r.sees("substance Water")
}

// beside answers the question which material stands beside one: its family, then
// the material.
func (r *rig) beside(asks string, family materials.Family, at int) {
	r.t.Helper()
	r.sees("families: " + asks)
	r.does(paint.OpenFamily, int(family))
	r.sees("family ", asks)
	r.does(paint.OpenMaterial, at)
}

// FR-080 to FR-083, FR-201: a material opened from its family, two side by side and
// either changed, with a way out of the question.
func TestTheMaterials(t *testing.T) {
	t.Parallel()
	const asks = "Which material beside graphite?"
	r := opened(t, application.Materials)
	r.does(paint.OpenFamily, int(materials.Carbon))
	r.sees("family Carbon: ")
	r.does(paint.OpenMaterial, diamond)
	r.sees("material Diamond")
	r.does(paint.Move, 1)
	r.sees("material Graphene")
	r.does(paint.Move, 1)
	r.sees("material Graphite")
	r.does(paint.CompareMaterial, 1)
	r.sees("families: " + asks)
	r.does(paint.Go, layout.NavBack)
	r.sees("material Graphite")
	r.does(paint.CompareMaterial, 1)
	r.beside(asks, materials.Metals, bronze)
	r.sees("solids Graphite and Copper")
	r.does(paint.CompareMaterial, 1)
	r.beside(asks, materials.Carbon, diamond)
	r.sees("solids Graphite and Diamond")
	r.does(paint.AboutMaterial, diamond)
	r.sees("material Diamond")
	r.does(paint.Go, layout.NavFirst)
	r.sees("family Carbon: ")
	r.does(paint.Go, layout.NavFirst)
	r.sees("families: ")
}

// FR-202, FR-204: every figure of a material and the way back; a family ranked, then
// every material, by one figure and by another, a page at a time.
func TestTheFiguresOfTheMaterials(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Materials)
	r.does(paint.OpenFamily, int(materials.Metals))
	r.sees("family Metals: ")
	r.does(paint.Turn, 1)
	r.sees("family Metals: ")
	r.does(paint.Turn, 0)
	r.sees("family Metals: ")
	r.does(paint.Rank, 0)
	r.sees("ranking: Metals by melting point")
	r.does(paint.RankBy, int(facts.Density))
	r.sees("ranking: Metals by density")
	r.does(paint.Rank, 1)
	r.sees("ranking: All materials by melting point")
	r.does(paint.ToFamilies, 0)
	r.sees("families: ")
	r.does(paint.OpenFamily, int(materials.Carbon))
	r.sees("family Carbon: ")
	r.does(paint.OpenMaterial, diamond)
	r.sees("material Diamond")
	r.does(paint.Everything, 0)
	r.sees("sheet Diamond")
	r.does(paint.AboutMaterial, diamond)
	r.sees("material Diamond")
}

// FR-100 to FR-102: a page of a thing's notebook written, kept, listed and opened
// again from the list, after a restart as well.
func TestTheNotes(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Materials)
	r.does(paint.Go, layout.NavBookmarks)
	r.sees("bookmarks 0", "notes false")
	r.does(paint.Back, 0)
	r.sees("families")
	r.does(paint.OpenFamily, int(materials.Carbon))
	r.sees("family")
	r.does(paint.OpenMaterial, diamond)
	r.sees("material Diamond")
	r.does(paint.Go, layout.NavNotes)
	r.sees("notebook Diamond, 0 strokes")
	commonkit.Eventually(t, "the pen to write", func() bool { writes, _ := r.screen.Writing(); return writes })
	r.screen.Stroke(surface.Plain, image.Pt(300, 600), image.Pt(600, 604), image.Pt(900, 600))
	commonkit.Eventually(t, "the pen's movements taken", func() bool { return len(r.screen.Pens()) == 0 })
	r.pens(writing.Finish, 0)
	r.sees("material Diamond")
	if r.books.Writes() != 1 {
		t.Errorf("written %d times", r.books.Writes())
	}
	r.does(paint.Go, layout.NavContents)
	r.sees("front")
	r.does(paint.Go, layout.NavBookmarks)
	r.sees("bookmarks 0", "notes true")
	r.does(paint.AllNotes, 0)
	r.sees("notes Diamond, page 0")

	again := newRig(t)
	again.store, again.books = r.store, r.books
	again.start()
	again.sees("front")
	again.does(paint.Go, layout.NavBookmarks)
	again.sees("bookmarks 0", "notes true")
	again.does(paint.AllNotes, 0)
	again.sees("notes Diamond")
	again.does(paint.OpenNotes, 0)
	again.sees("notebook Diamond, 1 strokes")
	again.pens(writing.Menu, 0)
	again.sees("menu")
	again.screen.TapIn(layout.Portrait.Menu[layout.MenuClose])
	commonkit.Stopped(t, again.done)
}

// FR-008: the new pages turn with the tablet and answer there.
func TestTurningTheNewPages(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Phases)
	r.does(paint.OpenSubstance, water)
	r.sees("substance Water")
	r.does(paint.Set, int(application.Temperature))
	r.sees("setting")
	r.screen.Turn(t, surface.Landscape)
	r.sees("setting Water: temperature, 298.15 K")
	r.sets(layout.Landscape.Setting.Keys(false), "400")
	r.does(paint.Put, 0)
	r.sees("substance Water at 400 K")
	r.does(paint.Go, layout.NavNotes)
	r.sees("notebook Water")
	r.screen.Turn(t, surface.Portrait)
	r.sees("notebook Water")
	r.pens(writing.Finish, 0)
	r.sees("substance Water")
}
