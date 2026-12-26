package theme

import (
	"image/color"

	shared "remarkablepro-common/ui/theme"

	"inkmatter/internal/domain/spectra"
)

// Dark is the ground of a spectrum; Rung a tenfold step of the chart of brightness.
var (
	Dark = shared.Black
	Rung = shared.Idle
)

// hues are the pure colours of the light we see; what cannot be seen is white.
var hues = [spectra.Hues]color.RGBA{
	spectra.Ultraviolet: shared.White, spectra.Purple: shared.Purple, spectra.Blue: shared.Blue, spectra.Cyan: shared.Cyan, spectra.Green: shared.Green,
	spectra.Yellow: shared.Yellow, spectra.Orange: shared.Orange, spectra.Red: shared.Red, spectra.Infrared: shared.White,
}

// Hue is the colour of a wavelength's hue.
func Hue(h spectra.Hue) color.RGBA { return hues[h] }
