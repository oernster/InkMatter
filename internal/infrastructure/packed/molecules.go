package packed

import (
	"bytes"
	"encoding/json"
	"fmt"

	"inkmatter/internal/domain/molecules"
)

// MoleculesFile holds the molecules, a line to each.
const MoleculesFile = "molecules.json"

// EncodeMolecules writes the molecules as readMolecules reads them.
func EncodeMolecules(all molecules.Atlas) ([]byte, error) {
	var out bytes.Buffer
	out.WriteString("{\"All\": [\n")
	for i, m := range all.All {
		line, err := json.Marshal(m)
		if err != nil {
			return nil, err
		}
		if i > 0 {
			out.WriteString(",\n")
		}
		out.Write(line)
	}
	out.WriteString("\n]}\n")
	return out.Bytes(), nil
}

func readMolecules(raw []byte) (all molecules.Atlas, err error) {
	if err = json.Unmarshal(raw, &all); err != nil {
		return all, err
	}
	for _, m := range all.All {
		for _, j := range m.Joins {
			if last := len(m.Atoms); min(j.A, j.B) < 0 || max(j.A, j.B) >= last {
				return all, fmt.Errorf("%w: %s joins an atom it has not", ErrData, m.Name)
			}
		}
	}
	return all, nil
}
