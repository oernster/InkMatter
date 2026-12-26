// Package sources reads what the atlas is made from: the evaluated nuclear data of
// the IAEA and Wikipedia's figures for the elements, each at a recorded version. A
// form it does not know is refused rather than guessed at.
package sources

import (
	"regexp"
	"strings"

	"remarkablepro-common/infrastructure/wikibox"
)

// ErrSource is a source that does not hold what is looked for in it.
var ErrSource = wikibox.ErrSource

const (
	// most is the largest answer read.
	most = 4 << 20
	ten  = 10
)

// box is what an element's box is given, by name.
func box(wikitext string) map[string]string {
	out := map[string]string{}
	wikibox.Plain(wikitext, func(name string, given []string) string {
		if !strings.EqualFold(name, "Infobox element") {
			return wikibox.Written(name, given)
		}
		for _, g := range given {
			key, value, _ := strings.Cut(g, "=")
			out[strings.TrimSpace(key)] = strings.TrimSpace(value)
		}
		return ""
	})
	return out
}

// listed is a line of a template that gives each element something by its symbol.
var listed = regexp.MustCompile(`(?m)^ *\| *([A-Z][a-z]?) *=(.*)$`)

// bySymbol is what such a template gives each element, the first time it does.
func bySymbol(wikitext string) map[string]string {
	out := map[string]string{}
	wikitext = wikibox.Unnoted(wikitext)
	for _, m := range listed.FindAllStringSubmatch(wikitext, -1) {
		if _, has := out[m[1]]; !has {
			out[m[1]] = strings.TrimSpace(wikibox.Plain(m[2], wikibox.Written))
		}
	}
	return out
}
