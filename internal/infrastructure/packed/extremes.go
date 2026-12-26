package packed

import (
	"encoding/json"
	"io/fs"

	"inkmatter/internal/domain/extremes"
	"inkmatter/internal/domain/fluids"
)

// ExtremesFile holds extreme phases.
const ExtremesFile = "extremes.json"

func readExtremes(raw []byte) (all extremes.Atlas, err error) {
	if err = json.Unmarshal(raw, &all); err == nil {
		err = all.Check()
	}
	return all, err
}

// ReadFluids reads the fluids alone, which extreme phases take water's melting line from: Read
// would refuse a folder whose extreme phases are still to be made.
func ReadFluids(in fs.FS) (all []fluids.Substance, err error) {
	raw, err := fs.ReadFile(in, FluidsFile)
	if err != nil {
		return nil, err
	}
	return all, listed(raw, &all)
}
