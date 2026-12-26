package theme

import (
	"fmt"
	"image/color"
	"slices"
	"testing"

	"inkmatter/internal/domain/elements"
	"inkmatter/internal/domain/fluids"
	"inkmatter/internal/domain/nuclides"
)

// NFR-COLOUR-001: whatever the atlas draws is black, white, a grey or one of the
// seven pure hues; no two sets of a key share one.
func TestOnlyPureHuesAndGreys(t *testing.T) {
	t.Parallel()
	pure := []string{"ff0000", "ff8000", "ffff00", "00ff00", "00ffff", "0000ff", "8000ff"}
	name := func(c color.RGBA) string { return fmt.Sprintf("%02x%02x%02x", c.R, c.G, c.B) }
	check := func(what string, of ...color.RGBA) {
		var seen []string
		for _, c := range of {
			n := name(c)
			if grey := c.R == c.G && c.G == c.B; !grey && !slices.Contains(pure, n) {
				t.Errorf("%s: %s is neither a grey nor a pure hue", what, n)
			}
			if slices.Contains(seen, n) {
				t.Errorf("%s: two are %s", what, n)
			}
			seen = append(seen, n)
		}
	}
	for _, c := range []color.RGBA{White, Black, Note, Idle, Line, Nucleus, Electron, Shell, Natural, Left, Marker, Blank} {
		check("alone", c)
	}
	check("a pair", Pair[:]...)
	for p, many := range map[elements.Property]int{
		elements.Families: int(elements.FamilyCount), elements.Blocks: len(elements.BlockNames), elements.State: len(elements.Phases), elements.Melting: elements.Bands,
	} {
		var of []color.RGBA
		for i := range many {
			of = append(of, Set(p, i))
		}
		if p != elements.Families { // a nonmetal is white; every element has a family
			of = append(of, Set(p, -1))
		}
		check(fmt.Sprint("property ", p), of...)
	}
	var bands []color.RGBA
	for i := range nuclides.BandCount {
		bands = append(bands, Life(i))
	}
	check("half-lives", bands...)
	// A gas is white too: which side of the boiling line it is on tells it apart.
	check("phases", Phase(fluids.Solid), Phase(fluids.Liquid), Phase(fluids.Vapour), Phase(fluids.Supercritical), Superfluid)
	check("a graph", LiquidLine, OtherLine, Dome)
	for symbol, c := range atoms {
		check(symbol, c)
	}
	if Edge(Black) == Black || Edge(White) != Black {
		t.Error("an edge does not show")
	}
}
