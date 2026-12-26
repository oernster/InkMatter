package packed

import (
	"encoding/json"

	"inkmatter/internal/domain/superconductors"
)

// SuperconductorsFile holds superconductors.
const SuperconductorsFile = "superconductors.json"

func readSuperconductors(raw []byte) (all superconductors.Atlas, err error) {
	err = json.Unmarshal(raw, &all)
	return all, err
}
