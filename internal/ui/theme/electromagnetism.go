package theme

import (
	"image/color"

	shared "remarkablepro-common/ui/theme"

	"inkmatter/internal/domain/electromagnetism"
)

// Conducts are the colours of how well a material conducts; Ordered those of how the
// small magnets in one stand, white where that is not known (FR-173).
var (
	Conducts = [electromagnetism.Sorts]color.RGBA{
		electromagnetism.Metal: shared.Orange, electromagnetism.Between: shared.Green, electromagnetism.Insulator: shared.Cyan,
	}
	Ordered = [electromagnetism.Orders]color.RGBA{
		electromagnetism.Ferro: shared.Red, electromagnetism.Ferri: shared.Yellow, electromagnetism.Antiferro: shared.Blue, electromagnetism.Unknown: shared.White,
	}
)
