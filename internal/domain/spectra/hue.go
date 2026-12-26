package spectra

import "remarkablepro-common/domain/hues"

// The colours of the light we see are the shared module's, which InkGem draws as well.
type (
	Hue  = hues.Hue
	Band = hues.Band
)

const (
	Ultraviolet = hues.Ultraviolet
	Purple      = hues.Purple
	Blue        = hues.Blue
	Cyan        = hues.Cyan
	Green       = hues.Green
	Yellow      = hues.Yellow
	Orange      = hues.Orange
	Red         = hues.Red
	Infrared    = hues.Infrared
	Hues        = hues.Hues

	Shortest = hues.Shortest
	Longest  = hues.Longest
)

// HueOf is the colour of a wavelength; Bands are the hues seen, from the shortest.
func HueOf(nm float64) Hue { return hues.HueOf(nm) }
func Bands() []Band        { return hues.Bands() }
