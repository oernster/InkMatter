package elements

import (
	"strconv"
	"strings"

	"remarkablepro-common/domain/figures"
)

// shellLetters is how a configuration writes the shells within a shell.
const shellLetters = "spdf"

// Shells is how many electrons each shell of a table's element holds, the
// innermost first (FR-029), counted from its configuration: "[Ar] 3d⁶ 4s²" is
// argon's with six in the third and two in the fourth. Of two configurations
// the first counts.
func (t *Table) Shells(z int) []int {
	config, _, _ := strings.Cut(t.Of(z).Config, " or ")
	var out []int
	add := func(shell, many int) {
		for len(out) < shell {
			out = append(out, 0)
		}
		out[shell-1] += many
	}
	for _, part := range strings.Fields(config) {
		if core, ok := strings.CutPrefix(part, "["); ok {
			for i, many := range t.Shells(t.bySymbol(strings.TrimSuffix(core, "]"))) {
				add(i+1, many)
			}
			continue
		}
		at := strings.IndexAny(part, shellLetters)
		shell, _ := strconv.Atoi(part[:at])
		many, _ := strconv.Atoi(figures.Lowered(part[at+1:]))
		add(shell, many)
	}
	return out
}

// bySymbol is the atomic number of a symbol.
func (t *Table) bySymbol(symbol string) int {
	for _, e := range t.All {
		if e.Symbol == symbol {
			return e.Z
		}
	}
	return 0
}
