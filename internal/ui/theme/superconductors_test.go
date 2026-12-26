package theme

import (
	"fmt"
	"image/color"
	"slices"
	"testing"
)

// NFR-COLOUR-001: the colours of superconductors and electromagnetism are pure hues,
// greys or white; no two of a key share one.
func TestSuperconductorsAndMagnetsArePureHues(t *testing.T) {
	t.Parallel()
	pure := []string{"ff0000", "ff8000", "ffff00", "00ff00", "00ffff", "0000ff", "8000ff"}
	for what, of := range map[string][]color.RGBA{
		"families": Superconducting[:], "a field": {NoResistance, FieldLine, Helium}, "the tile": {Floating, Held, MagnetField},
		"conductors": Conducts[:], "orders": Ordered[:],
	} {
		var seen []string
		for _, c := range of {
			n := fmt.Sprintf("%02x%02x%02x", c.R, c.G, c.B)
			if grey := c.R == c.G && c.G == c.B; !grey && !slices.Contains(pure, n) || slices.Contains(seen, n) {
				t.Errorf("%s: %s is no pure hue of its own", what, n)
			}
			seen = append(seen, n)
		}
	}
}
