package packed

import (
	"encoding/json"

	"inkmatter/internal/domain/crystals"
)

// CrystalsFile holds the crystals of one recipe.
const CrystalsFile = "crystals.json"

func readCrystals(raw []byte) (all crystals.Atlas, err error) {
	err = json.Unmarshal(raw, &all)
	return all, err
}
