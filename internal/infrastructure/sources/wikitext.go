// Package sources reads what the atlas is made from: the evaluated nuclear data of
// the IAEA and Wikipedia's figures for the elements, each at a recorded version. A
// form it does not know is refused rather than guessed at.
package sources

import (
	"context"
	"errors"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/infrastructure/webjson"

	"inkmatter/internal/domain/figures"
)

// ErrSource is a source that does not hold what is looked for in it.
var ErrSource = errors.New("not as expected")

const (
	service = "Wikipedia"
	// atOnce is how many revisions one request asks for.
	atOnce = 20
	// most is the largest answer read.
	most = 4 << 20
	ten  = 10
)

// Pages are the wikitexts of some pages, each at its revision, by their titles.
func Pages(ctx context.Context, client *http.Client, api string, revisions map[string]int64) (map[string]string, error) {
	var ids []string
	for _, id := range revisions {
		ids = append(ids, strconv.FormatInt(id, ten))
	}
	slices.Sort(ids)
	out := map[string]string{}
	for some := range slices.Chunk(ids, atOnce) {
		var got struct {
			Query struct {
				Pages []struct {
					Title     string
					Revisions []struct {
						Revid int64
						Slots struct{ Main struct{ Content string } }
					}
				}
			}
		}
		query := url.Values{
			"action": {"query"}, "prop": {"revisions"}, "rvprop": {"content|ids"}, "rvslots": {"main"},
			"format": {"json"}, "formatversion": {"2"}, "revids": {strings.Join(some, "|")},
		}
		if err := webjson.GetWithin(ctx, client, service, api+"?"+query.Encode(), nil, most, &got); err != nil {
			return nil, err
		}
		for _, p := range got.Query.Pages {
			for _, r := range p.Revisions {
				if revisions[p.Title] == r.Revid {
					out[p.Title] = r.Slots.Main.Content
				}
			}
		}
	}
	for title := range revisions {
		if out[title] == "" {
			return nil, fmt.Errorf("%w: no revision %d of %s", ErrSource, revisions[title], title)
		}
	}
	return out, nil
}

// What is taken out of a wikitext or turned into plain words.
var (
	comments  = regexp.MustCompile(`(?s)<!--.*?-->`)
	notes     = regexp.MustCompile(`(?s)<ref[^>]*?/>|<ref.*?</ref>`)
	links     = regexp.MustCompile(`\[\[(?:[^\[\]|]*\|)?([^\[\]|]*)\]\]`)
	powers    = regexp.MustCompile(`<sup>([^<]*)</sup>`)
	breaks    = regexp.MustCompile(`<br ?/?>`)
	tags      = regexp.MustCompile(`</?[a-z][^<>]*>`)
	asked     = regexp.MustCompile(`\{\{\{[^{}]*\}\}\}`) // what a page is given by another
	templates = regexp.MustCompile(`\{\{([^{}]*)\}\}`)
	spaces    = regexp.MustCompile(`[ \x{a0}\x{2009}\t]+`)
)

// plain is a wikitext in plain words. Each template is worked out by use, the
// innermost first, from its name and what it is given.
func plain(s string, use func(name string, given []string) string) string {
	s = asked.ReplaceAllString(notes.ReplaceAllString(comments.ReplaceAllString(s, ""), ""), "")
	s = html.UnescapeString(links.ReplaceAllString(s, "$1"))
	s = powers.ReplaceAllStringFunc(s, func(p string) string { return figures.Raise(powers.FindStringSubmatch(p)[1]) })
	s = tags.ReplaceAllString(breaks.ReplaceAllString(s, "\n"), "")
	s = strings.ReplaceAll(strings.ReplaceAll(s, "'''", ""), "''", "")
	s = spaces.ReplaceAllString(s, " ")
	for templates.MatchString(s) {
		s = templates.ReplaceAllStringFunc(s, func(t string) string {
			given := strings.Split(templates.FindStringSubmatch(t)[1], "|")
			return use(strings.TrimSpace(given[0]), given[1:])
		})
	}
	return s
}

// written is what a template of a figure writes; nothing for one that only
// comments on it.
func written(name string, given []string) string {
	switch name {
	case "nowrap", "nobr", "chem2", "Chem2", "circa", "abbr":
		return strings.TrimPrefix(given[0], "1=")
	case "sup":
		return figures.Raise(given[0])
	case "=":
		return "="
	case "e":
		return "×10" + figures.Raise(given[0])
	case "val":
		var figure, off, power string
		for _, g := range given {
			key, value, named := strings.Cut(g, "=")
			switch {
			case named && key == "e":
				power = "×10" + figures.Raise(value)
			case named && key == "1":
				figure = strings.TrimSpace(value)
			case named:
			case figure == "":
				figure = strings.TrimSpace(g)
			default:
				off = "±" + strings.TrimSpace(g)
			}
		}
		return figure + off + power
	}
	return ""
}

// box is what an element's box is given, by name.
func box(wikitext string) map[string]string {
	out := map[string]string{}
	plain(wikitext, func(name string, given []string) string {
		if !strings.EqualFold(name, "Infobox element") {
			return written(name, given)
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
	wikitext = notes.ReplaceAllString(comments.ReplaceAllString(wikitext, ""), "")
	for _, m := range listed.FindAllStringSubmatch(wikitext, -1) {
		if _, has := out[m[1]]; !has {
			out[m[1]] = strings.TrimSpace(plain(m[2], written))
		}
	}
	return out
}
