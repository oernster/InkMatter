package theme

import (
	"image/color"

	shared "remarkablepro-common/ui/theme"
)

// extreme are the colours of extreme phases, no two alike on one drawing. Each has its name on it or
// beside it.
var extreme = map[string]color.RGBA{
	"liquid": shared.Blue, "gas": shared.White, "superfluid": shared.Yellow, "helium": shared.Cyan,
	"i": shared.Cyan, "ii": shared.Purple, "iii": shared.Yellow, "v": shared.Green, "vi": shared.Orange, "vii": shared.Red, "viii": shared.White,
	"graphite": shared.Idle, "diamond": shared.Yellow,
	"quartz": shared.Yellow, "coesite": shared.Orange, "stishovite": shared.Cyan,
}

// Extreme is the colour of an extreme phase by its key.
func Extreme(key string) color.RGBA { return extreme[key] }
