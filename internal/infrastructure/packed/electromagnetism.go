package packed

import (
	"encoding/json"

	"inkmatter/internal/domain/electromagnetism"
)

// ElectromagnetismFile holds electromagnetism.
const ElectromagnetismFile = "electromagnetism.json"

func readElectromagnetism(raw []byte) (all electromagnetism.Atlas, err error) {
	err = json.Unmarshal(raw, &all)
	return all, err
}
