// Package extremes holds phases at high pressure or in deep cold, with what is known of their borders.
package extremes

import (
	"errors"
	"fmt"
	"slices"
)

// Source is where something was read: a paper by what it is called and its address, else a page of
// Wikipedia at a revision.
type Source struct {
	Cite, Address string
	Page          string
	Revision      int64
}

// Corner is a part of the edge round a phase: an edge drawn from its start or Back from its end, else a
// place.
type Corner struct {
	Edge string
	Back bool
	At   Point
}

// Fact is a figure of a phase in its source's own digits; Note is its condition.
type Fact struct{ Label, Note, Value, By string }

// Phase is a form of a substance. Its Ring is what bounds it on the drawing; one with none is what is left
// over by the others. Within is its name in a sentence and Short beside others. At is where its name goes,
// said as Drawn where that is set. One Undrawn is not on the drawing.
type Phase struct {
	Key, Name, Short, Within, Drawn string
	Ring                            []Corner
	At                              Point
	Big, Undrawn                    bool
	Facts                           []Fact
}

// Row is a line of figures: Value as it is read from a source; what some edges say at the temperature T,
// Turned where the temperature is the answer; else the meeting of that number. One with no Label says its own.
type Row struct {
	Label, Value, By string
	Edges            []string
	T                Given
	Turned           bool
	Meet             int
}

// Group is rows under a title. One Apart has the pressure and the temperature of a meeting on lines of
// their own.
type Group struct {
	Title string
	Apart bool
	Rows  []Row
}

// Mark is a place on the drawing worth a dot, with its name where it has one.
type Mark struct {
	At   Point
	Name string
}

// Substance is all that is known of one substance's phases. Derived says that its edges were worked out
// from other measurements. Unit is that of its pressures on the page.
type Substance struct {
	Key, Name, Formula    string
	Unit                  string
	Article, Credit, Note string
	Derived               bool
	Least, Most           Point
	Across, Up            []float64
	Edges                 []Edge
	Phases                []Phase
	Meets                 []Meet
	Marks                 []Mark
	Groups                []Group
}

// Atlas is all that is built in of them, with the sources by the names used in it.
type Atlas struct {
	Sources map[string]Source
	Of      []Substance
}

// Find is the place of a substance; false for one that is not held.
func (a Atlas) Find(key string) (int, bool) {
	i := slices.IndexFunc(a.Of, func(s Substance) bool { return s.Key == key })
	return max(0, i), i >= 0
}

// Edge is the one of that name; nil for none.
func (s *Substance) Edge(key string) *Edge {
	for i := range s.Edges {
		if s.Edges[i].Key == key {
			return &s.Edges[i]
		}
	}
	return nil
}

// Phase is the one of that name; nil for none.
func (s *Substance) Phase(key string) *Phase {
	for i := range s.Phases {
		if s.Phases[i].Key == key {
			return &s.Phases[i]
		}
	}
	return nil
}

// Bounds is what bounds a phase, corner by corner; the whole drawing for one with no ring.
func (s *Substance) Bounds(p *Phase) (out []Point) {
	if len(p.Ring) == 0 {
		return []Point{s.Least, {s.Most.T, s.Least.P}, s.Most, {s.Least.T, s.Most.P}}
	}
	for _, c := range p.Ring {
		if c.Edge == "" {
			out = append(out, c.At)
			continue
		}
		line := s.Edge(c.Edge).Line()
		if c.Back {
			slices.Reverse(line)
		}
		out = append(out, line...)
	}
	return out
}

// Under is the phase drawn at a place: the last of those that hold it.
func (s *Substance) Under(at Point) *Phase {
	for i := len(s.Phases) - 1; i > 0; i-- {
		if p := &s.Phases[i]; !p.Undrawn && holds(s.Bounds(p), at) {
			return p
		}
	}
	return &s.Phases[0]
}

// holds reports whether a place is inside a ring.
func holds(ring []Point, at Point) (in bool) {
	from := ring[len(ring)-1]
	for _, to := range ring {
		if (from.P > at.P) != (to.P > at.P) && at.T < from.T+(to.T-from.T)*(at.P-from.P)/(to.P-from.P) {
			in = !in
		}
		from = to
	}
	return in
}

// ErrAtlas is data that does not hold together.
var ErrAtlas = errors.New("extreme phases do not hold together")

// Check holds the data to itself: every name used is one that is there and nothing but a sketch is without
// its source (FR-181).
func (a Atlas) Check() error {
	if len(a.Of) == 0 {
		return fmt.Errorf("%w: no substance", ErrAtlas)
	}
	for i := range a.Of {
		if fault := a.wrong(&a.Of[i]); fault != "" {
			return fmt.Errorf("%w: %s: %s", ErrAtlas, a.Of[i].Key, fault)
		}
	}
	return nil
}

// wrong is what does not hold in a substance; nothing where all does.
func (a Atlas) wrong(s *Substance) string {
	sourced := func(by string) bool { _, ok := a.Sources[by]; return ok }
	if units[s.Unit] == 0 || len(s.Phases) == 0 {
		return "no unit or no phase"
	}
	for _, e := range s.Edges {
		if !e.Sketch() && !sourced(e.By) {
			return "the solid edge " + e.Key + " has no source"
		}
		if e.Sketch() && e.Law != nil || len(e.Line()) < 2 {
			return "the edge " + e.Key + " is no line"
		}
	}
	for _, p := range s.Phases {
		for _, c := range p.Ring {
			if c.Edge != "" && s.Edge(c.Edge) == nil {
				return "no edge " + c.Edge
			}
		}
		for _, f := range p.Facts {
			if !sourced(f.By) {
				return f.Label + " of " + p.Key + " has no source"
			}
		}
	}
	for _, m := range s.Meets {
		for _, key := range m.Phases {
			if s.Phase(key) == nil {
				return "no phase " + key
			}
		}
		if len(m.Found) == 0 || m.Found[0].T.Unit == "" {
			return "a meeting that nobody found"
		}
		for _, f := range m.Found {
			if !sourced(f.By) || units[f.P.Unit] == 0 {
				return "a meeting with no source or pressure"
			}
		}
	}
	for _, g := range s.Groups {
		for _, r := range g.Rows {
			if fault := s.unsaid(r); fault != "" || r.Value != "" && !sourced(r.By) {
				return "a row of " + g.Title + " says nothing" + fault
			}
		}
	}
	return ""
}

// unsaid is why a row says nothing; empty where it does.
func (s *Substance) unsaid(r Row) string {
	for _, key := range r.Edges {
		e := s.Edge(key)
		if e == nil {
			return ": no edge " + key
		}
		if _, ok := e.At(r.T.Kelvin().Float()); !ok {
			return ": " + key + " does not reach"
		}
	}
	if r.Value == "" && len(r.Edges) == 0 && (r.Meet < 0 || r.Meet >= len(s.Meets)) {
		return ": no such meeting"
	}
	return ""
}
