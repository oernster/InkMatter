package sources

import (
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"remarkablepro-common/domain/figures"
	"remarkablepro-common/infrastructure/wikibox"

	"inkmatter/internal/domain/extremes"
	"inkmatter/internal/domain/fluids"
)

// ExtremesIn is extreme phases as they are kept by hand: every figure read from a page of Wikipedia
// has a Quote of its wikitext, which it is held to.
type ExtremesIn struct {
	Sources map[string]extremes.Source
	Of      []ExtremeIn
}

// ExtremeIn is one substance of them; what is the same in the atlas is read straight into Substance.
type ExtremeIn struct {
	Key, Name, Formula, Unit, Article, Credit, Note string
	Derived                                         bool
	Least, Most                                     extremes.Point
	Across, Up                                      []float64
	Edges                                           []ExtremeEdge
	Phases                                          []ExtremePhase
	Meets                                           []struct {
		Phases []string
		Found  []struct{ T, P, By, Quote string }
	}
	Marks  []extremes.Mark
	Groups []struct {
		Title string
		Apart bool
		Rows  []struct {
			Label, Value, By, Quote, T string
			Edges                      []string
			Turned                     bool
			Meet                       int
		}
	}
}

// ExtremeEdge is an edge as it is kept: an equation, one of a fluid's melting line, a table in the unit
// In or a sketch.
type ExtremeEdge struct {
	Key, By, In, Fluid string
	Melt               int
	Law                *extremes.Law
	From, To           float64
	Table, Sketch      [][2]float64
	Hidden             bool
}

// ExtremePhase is a phase as it is kept.
type ExtremePhase struct {
	extremes.Phase
	Facts []struct{ Label, Note, Value, By, Quote string }
}

// ExtremesPages are the pages of Wikipedia they are read from, each at its revision.
func ExtremesPages(in ExtremesIn) map[string]int64 {
	out := map[string]int64{}
	for _, s := range in.Sources {
		if s.Page != "" {
			out[s.Page] = s.Revision
		}
	}
	return out
}

// extremesReader is what the figures are held to; faults are all that do not hold.
type extremesReader struct {
	sources map[string]extremes.Source
	texts   map[string]string
	faults  error
}

func (r *extremesReader) fail(format string, args ...any) {
	r.faults = errors.Join(r.faults, fmt.Errorf("%w: "+format, append([]any{ErrSource}, args...)...))
}

// Extremes makes the atlas's extreme phases, held to the wikitexts they quote; it answers every fault
// there is.
func Extremes(in ExtremesIn, texts map[string]string, of []fluids.Substance) (extremes.Atlas, error) {
	r := &extremesReader{sources: in.Sources, texts: map[string]string{}}
	for page, text := range texts {
		r.texts[page] = wikibox.Unreferenced(text) // a note may stand within what is quoted
	}
	out := extremes.Atlas{Sources: in.Sources}
	for _, s := range in.Of {
		made := extremes.Substance{
			Key: s.Key, Name: s.Name, Formula: s.Formula, Unit: s.Unit, Article: s.Article, Credit: s.Credit, Note: s.Note, Derived: s.Derived,
			Least: s.Least, Most: s.Most, Across: s.Across, Up: s.Up, Marks: s.Marks,
		}
		for _, e := range s.Edges {
			made.Edges = append(made.Edges, r.edge(e, of))
		}
		for _, p := range s.Phases {
			for _, f := range p.Facts {
				r.quoted(f.By, f.Quote, f.Value+" "+f.Note)
				p.Phase.Facts = append(p.Phase.Facts, extremes.Fact{Label: f.Label, Note: f.Note, Value: f.Value, By: f.By})
			}
			made.Phases = append(made.Phases, p.Phase)
		}
		for _, m := range s.Meets {
			meet := extremes.Meet{Phases: m.Phases}
			for _, f := range m.Found {
				r.quoted(f.By, f.Quote, f.T+" "+f.P)
				meet.Found = append(meet.Found, extremes.Claim{T: r.given(f.T), P: r.given(f.P), By: f.By})
			}
			made.Meets = append(made.Meets, meet)
		}
		for _, g := range s.Groups {
			group := extremes.Group{Title: g.Title, Apart: g.Apart}
			for _, w := range g.Rows {
				if w.Value != "" {
					r.quoted(w.By, w.Quote, w.Value)
				}
				if w.T != "" {
					w.T += " K"
				}
				group.Rows = append(group.Rows, extremes.Row{Label: w.Label, Value: w.Value, By: w.By, Edges: w.Edges, T: r.given(w.T), Turned: w.Turned, Meet: w.Meet})
			}
			made.Groups = append(made.Groups, group)
		}
		out.Of = append(out.Of, made)
	}
	if r.faults != nil {
		return out, r.faults
	}
	return out, out.Check()
}

// edge is an edge ready to be drawn.
func (r *extremesReader) edge(e ExtremeEdge, of []fluids.Substance) extremes.Edge {
	out := extremes.Edge{Key: e.Key, By: e.By, Law: e.Law, From: e.From, To: e.To, Hidden: e.Hidden}
	in := 1.0
	if e.Table != nil {
		in = extremes.Units(e.In)
	}
	for _, p := range append(e.Table, e.Sketch...) {
		out.Points = append(out.Points, extremes.Point{T: p[0], P: p[1] * in})
	}
	if e.Fluid == "" {
		return out
	}
	for _, f := range of {
		if f.Key != e.Fluid || e.Melt >= len(f.Melts) || f.Melts[e.Melt].Gap {
			continue
		}
		m := f.Melts[e.Melt]
		out.From, out.To, out.Law = m.From, m.To, &extremes.Law{Unit: "Pa", Base: m.Base, Over: m.Over}
		for _, t := range m.Terms {
			out.Law.Terms = append(out.Law.Terms, extremes.Term{N: t.N, To: t.T})
		}
		return out
	}
	r.fail("no melting line %d of %s", e.Melt, e.Fluid)
	return out
}

// extremesFigure is a figure with how far off it may be and its unit.
var extremesFigure = regexp.MustCompile(`^(\S+)(?: ± (\S+))? (\S+)$`)

// given reads such a figure; an empty one is none.
func (r *extremesReader) given(s string) (g extremes.Given) {
	if s == "" {
		return g
	}
	m := extremesFigure.FindStringSubmatch(s)
	if m == nil {
		r.fail("%q is no figure", s)
		return g
	}
	of, err := figures.Parse(m[1])
	if m[2] != "" {
		off, fault := figures.Parse(m[2])
		g.Off, err = off, errors.Join(err, fault)
	}
	if err != nil {
		r.fail("%q is no figure", s)
	}
	g.Of, g.Unit = of, m[3]
	return g
}

// extremesNumber is a number within words.
var extremesNumber = regexp.MustCompile(`\d+(?:\.\d+)?`)

// quoted holds words to a quote of the page they are from: the page has the quote, which has every
// number said, else one 273.15 less, since a temperature may be said in kelvin.
func (r *extremesReader) quoted(by, quote, says string) {
	page := r.sources[by].Page
	if page == "" {
		if quote != "" {
			r.fail("%q is quoted from no page", quote)
		}
		return
	}
	if quote == "" || !strings.Contains(r.texts[page], quote) {
		r.fail("%s does not say %q", page, quote)
		return
	}
	const zero = 273.15
	has := map[string]bool{}
	for _, n := range extremesNumber.FindAllString(strings.ReplaceAll(quote, ",", ""), -1) {
		has[n] = true
	}
	for _, n := range extremesNumber.FindAllString(strings.ReplaceAll(says, ",", ""), -1) {
		kelvin, _ := strconv.ParseFloat(n, 64)
		if !has[n] && !has[strconv.Itoa(int(math.Round(kelvin-zero)))] {
			r.fail("%s does not say %s in %q", page, n, quote)
		}
	}
}
