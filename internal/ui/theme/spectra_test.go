package theme

import (
	"image/color"
	"testing"

	"inkmatter/internal/domain/spectra"
)

// FR-140, NFR-COLOUR-001: each hue seen is a pure one of its own; what cannot be
// seen has none.
func TestTheHuesOfSpectra(t *testing.T) {
	t.Parallel()
	seen := map[color.RGBA]spectra.Hue{}
	for h := range spectra.Hues {
		c := Hue(h)
		if !h.Seen() {
			if c != White {
				t.Errorf("what cannot be seen has the colour %v", c)
			}
			continue
		}
		pure := c.A == 0xff && (c.R == 0 || c.G == 0 || c.B == 0) && (c.R == 0xff || c.G == 0xff || c.B == 0xff)
		if o, again := seen[c]; again || !pure {
			t.Errorf("hue %d is %v, as hue %d", h, c, o)
		}
		seen[c] = h
	}
}
