package app

import (
	"image"
	"testing"

	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas"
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
	r.T.Helper()
	for _, f := range figures {
		r.Press(paint.Digit, board, string(f), keys.Typing)
		r.Sees()
	}
}

// FR-060 to FR-065: a substance opened, its diagram tapped, a quantity typed in
// either unit and what is worked out changed.
func TestThePhases(t *testing.T) {
	t.Parallel()
	setting := layout.Portrait.Setting
	r := opened(t, application.Phases)
	r.Does(paint.OpenSubstance, water)
	r.Sees("substance Water at 298.15 K, 100,000 Pa")
	r.Does(paint.Set, int(application.Temperature))
	r.Sees("setting Water: temperature, 298.15 K, then Volume")
	r.sets(setting.Keys(false), "300")
	r.Press(paint.Digit, setting.Keys(false), "", keys.Delete)
	r.Sees("30 K")
	r.Does(paint.Degrees, 1)
	r.Sees("\u2212243.15 °C")
	r.Press(paint.Digit, setting.Keys(true), "", keys.Delete)
	r.Sees("\u2212243.1 °C")
	r.Press(paint.Digit, setting.Keys(true), "-", keys.Typing)
	r.Sees("temperature, 243.1 °C")
	r.Does(paint.Work, int(application.Pressure))
	r.Sees("then Pressure")
	r.Does(paint.Put, 0)
	r.Sees("substance Water at 516.25 K")
	r.Does(paint.Set, int(application.Volume))
	r.Sees("setting Water: volume")
	r.Does(atlas.Back, 0)
	r.Sees("substance Water at 516.25 K")
	r.Along(paint.Point, 0.1)
	r.Sees("substance Water at ")
	r.Does(atlas.Move, 1)
	r.Sees("substance Heavy water")
	r.Does(paint.Everything, 0)
	r.Sees("sheet Heavy water")
	r.Does(paint.Diagram, heavyWater)
	r.Sees("substance Heavy water")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("substances from Water")
	r.Does(paint.Sort, 0)
	r.Sees("substances from Ammonia")
	r.Does(paint.ListAs, 1)
	r.Sees("diagrams from Ammonia, page 0")
	r.Does(atlas.Turn, 1)
	r.Sees("diagrams from Ammonia, page 1")
	r.Does(paint.ListAs, 0)
	r.Sees("substances from Ammonia")
}

// A quantity that the state cannot tell is asked for as well.
func TestAQuantityAskedFor(t *testing.T) {
	t.Parallel()
	setting := layout.Portrait.Setting
	r := opened(t, application.Phases)
	r.Does(paint.OpenSubstance, water)
	r.Sees("substance Water")
	r.Does(paint.Set, int(application.Temperature))
	r.Sees("setting")
	r.sets(setting.Keys(false), "250") // ice, whose volume the equation does not tell
	r.Does(paint.Put, 0)
	r.Sees("substance Water at 250 K")
	r.Does(paint.Set, int(application.Temperature))
	r.Sees("setting")
	r.Does(paint.Work, int(application.Pressure))
	r.Sees("then Pressure")
	r.Does(paint.Put, 0)
	r.Sees("setting Water: volume, ")
	r.sets(setting.Keys(false), "2")
	r.Does(paint.Put, 0)
	r.Sees("substance Water at 250 K")
}

// FR-066: the paths, another figure along one and the way back to the diagram.
func TestThePaths(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Phases)
	r.Does(paint.OpenSubstance, water)
	r.Sees("substance Water")
	r.Does(paint.Graph, 0)
	r.Sees("path of Water, warm false, Up: density")
	r.Does(paint.Follow, int(fluids.Enthalpy))
	r.Sees("Up: enthalpy")
	r.Does(paint.Graph, 1)
	r.Sees("path of Water, warm true")
	r.Does(paint.Diagram, 0)
	r.Sees("substance Water")
}

// beside answers the question which material stands beside one: its family, then
// the material.
func (r *rig) beside(asks string, family materials.Family, at int) {
	r.T.Helper()
	r.Sees("families: " + asks)
	r.Does(paint.OpenFamily, int(family))
	r.Sees("family ", asks)
	r.Does(paint.OpenMaterial, at)
}

// FR-080 to FR-083, FR-201: a material opened from its family, two side by side and
// either changed, with a way out of the question.
func TestTheMaterials(t *testing.T) {
	t.Parallel()
	const asks = "Which material beside graphite?"
	r := opened(t, application.Materials)
	r.Does(paint.OpenFamily, int(materials.Carbon))
	r.Sees("family Carbon: ")
	r.Does(paint.OpenMaterial, diamond)
	r.Sees("material Diamond")
	r.Does(atlas.Move, 1)
	r.Sees("material Graphene")
	r.Does(atlas.Move, 1)
	r.Sees("material Graphite")
	r.Does(paint.CompareMaterial, 1)
	r.Sees("families: " + asks)
	r.Does(atlas.Go, atlas.NavBack)
	r.Sees("material Graphite")
	r.Does(paint.CompareMaterial, 1)
	r.beside(asks, materials.Metals, bronze)
	r.Sees("solids Graphite and Copper")
	r.Does(paint.CompareMaterial, 1)
	r.beside(asks, materials.Carbon, diamond)
	r.Sees("solids Graphite and Diamond")
	r.Does(paint.AboutMaterial, diamond)
	r.Sees("material Diamond")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("family Carbon: ")
	r.Does(atlas.Go, atlas.NavFirst)
	r.Sees("families: ")
}

// FR-202, FR-204: every figure of a material and the way back; a family ranked, then
// every material, by one figure and by another, a page at a time.
func TestTheFiguresOfTheMaterials(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Materials)
	r.Does(paint.OpenFamily, int(materials.Metals))
	r.Sees("family Metals: ")
	r.Does(atlas.Turn, 1)
	r.Sees("family Metals: ")
	r.Does(atlas.Turn, 0)
	r.Sees("family Metals: ")
	r.Does(paint.Rank, 0)
	r.Sees("ranking: Metals by melting point")
	r.Does(paint.RankBy, int(facts.Density))
	r.Sees("ranking: Metals by density")
	r.Does(paint.Rank, 1)
	r.Sees("ranking: All materials by melting point")
	r.Does(paint.ToFamilies, 0)
	r.Sees("families: ")
	r.Does(paint.OpenFamily, int(materials.Carbon))
	r.Sees("family Carbon: ")
	r.Does(paint.OpenMaterial, diamond)
	r.Sees("material Diamond")
	r.Does(paint.Everything, 0)
	r.Sees("sheet Diamond")
	r.Does(paint.AboutMaterial, diamond)
	r.Sees("material Diamond")
}

// FR-100 to FR-102: a page of a thing's notebook written, kept, listed and opened
// again from the list, after a restart as well.
func TestTheNotes(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Materials)
	r.Does(atlas.Go, atlas.NavBookmarks)
	r.Sees("bookmarks 0", "notes false")
	r.Does(atlas.Back, 0)
	r.Sees("families")
	r.Does(paint.OpenFamily, int(materials.Carbon))
	r.Sees("family")
	r.Does(paint.OpenMaterial, diamond)
	r.Sees("material Diamond")
	r.Does(atlas.Go, atlas.NavNotes)
	r.Sees("notebook Diamond, 0 strokes")
	commonkit.Eventually(t, "the pen to write", func() bool { writes, _ := r.Screen.Writing(); return writes })
	r.Screen.Stroke(surface.Plain, image.Pt(300, 600), image.Pt(600, 604), image.Pt(900, 600))
	commonkit.Eventually(t, "the pen's movements taken", func() bool { return len(r.Screen.Pens()) == 0 })
	r.Pens(writing.Finish, 0)
	r.Sees("material Diamond")
	if r.Books.Writes() != 1 {
		t.Errorf("written %d times", r.Books.Writes())
	}
	r.Does(atlas.Go, atlas.NavContents)
	r.Sees("front")
	r.Does(atlas.Go, atlas.NavBookmarks)
	r.Sees("bookmarks 0", "notes true")
	r.Does(atlas.AllNotes, 0)
	r.Sees("notes Diamond, page 0")

	again := newRig(t)
	again.store, again.Books = r.store, r.Books
	again.start()
	again.Sees("front")
	again.Does(atlas.Go, atlas.NavBookmarks)
	again.Sees("bookmarks 0", "notes true")
	again.Does(atlas.AllNotes, 0)
	again.Sees("notes Diamond")
	again.Does(atlas.OpenNotes, 0)
	again.Sees("notebook Diamond, 1 strokes")
	again.Pens(writing.Menu, 0)
	again.Sees("menu")
	again.Screen.TapIn(layout.Portrait.Menu[atlas.MenuClose])
	commonkit.Stopped(t, again.Done)
}

// FR-008: the new pages turn with the tablet and answer there.
func TestTurningTheNewPages(t *testing.T) {
	t.Parallel()
	r := opened(t, application.Phases)
	r.Does(paint.OpenSubstance, water)
	r.Sees("substance Water")
	r.Does(paint.Set, int(application.Temperature))
	r.Sees("setting")
	r.Screen.Turn(t, surface.Landscape)
	r.Sees("setting Water: temperature, 298.15 K")
	r.sets(layout.Landscape.Setting.Keys(false), "400")
	r.Does(paint.Put, 0)
	r.Sees("substance Water at 400 K")
	r.Does(atlas.Go, atlas.NavNotes)
	r.Sees("notebook Water")
	r.Screen.Turn(t, surface.Portrait)
	r.Sees("notebook Water")
	r.Pens(writing.Finish, 0)
	r.Sees("substance Water")
}
