// Package crystals is the substances of the atlas that make more than one crystal:
// each form with its figures and where its atoms are (REQUIREMENTS.md FR-160 to
// FR-162).
package crystals

import (
	"math"

	"inkmatter/internal/domain/facts"
	"inkmatter/internal/domain/figures"
	"inkmatter/internal/domain/materials"
	"inkmatter/internal/domain/passage"
)

// Pair is two elements whose atoms are joined when they are no farther apart than
// Within, in picometres.
type Pair struct {
	A, B   string
	Within float64
}

// Cell is a box of any shape that repeats: its edges in picometres, the angles
// between them in degrees (that of the second and third edge first) and where its
// atoms are, in parts of an edge. Times is how many of them are drawn each way.
type Cell struct {
	Edges, Angles [3]figures.Decimal
	Atoms         []materials.Atom
	Times         [3]int
}

// Form is one crystal of a substance.
type Form struct {
	Key          string // its own, which never changes
	Name, System string
	Article      string
	// Entry is the number of its file at the open database and By who found the
	// structure or which article states it. Note is a condition of the structure.
	Entry, By, Note string
	// Cell is where its atoms are; a sheet and a molecule have a Structure instead.
	// One with neither is not drawn.
	Cell      *Cell                `json:",omitempty"`
	Structure *materials.Structure `json:",omitempty"`
	// Metal says that its atoms have neighbours but no joins to draw.
	Metal   bool   `json:",omitempty"`
	Pairs   []Pair `json:",omitempty"`
	Figures []facts.Fact
}

// Composition is one substance and its forms. Of is the element whose neighbours
// are counted.
type Composition struct {
	Key, Name, Formula, Of string
	Words                  passage.Passage
	Forms                  []Form
}

// Atlas is all of them.
type Atlas struct{ Compositions []Composition }

// Drawn says that a form's atoms are held.
func (f *Form) Drawn() bool { return f.Cell != nil || f.Structure != nil }

// place is a place of the cell in picometres: the first edge along the first
// direction, the second in the plane of the first two.
func (c *Cell) place(at [3]float64) materials.Point {
	var edge, cos [3]float64
	for i := range edge {
		edge[i], cos[i] = c.Edges[i].Float(), math.Cos(c.Angles[i].Float()*math.Pi/180)
	}
	sin := math.Sqrt(1 - cos[2]*cos[2])
	aside := (cos[0] - cos[1]*cos[2]) / sin
	return materials.Point{
		at[0]*edge[0] + at[1]*edge[1]*cos[2] + at[2]*edge[2]*cos[1],
		at[1]*edge[1]*sin + at[2]*edge[2]*aside,
		at[2] * edge[2] * math.Sqrt(1-cos[1]*cos[1]-aside*aside),
	}
}

// Volume is that of one cell, in cubic picometres.
func (c *Cell) Volume() float64 {
	a, b, up := c.place([3]float64{1, 0, 0}), c.place([3]float64{0, 1, 0}), c.place([3]float64{0, 0, 1})
	return a[0] * b[1] * up[2]
}

// tiny is how far off rounding may put a place.
const tiny = 1e-6

// Model is a form's atoms with what is drawn between them; empty when they are not
// known. The atoms on the faces of the box are drawn on both sides of it.
func (f *Form) Model() (m materials.Model) {
	switch {
	case f.Structure != nil:
		return f.Structure.Model()
	case f.Cell == nil:
		return m
	}
	c := f.Cell
	m = c.box()
	for _, a := range c.Atoms {
		for i := range c.Times[0] + 1 {
			for j := range c.Times[1] + 1 {
				for k := range c.Times[2] + 1 {
					at := [3]float64{a.At[0] + float64(i), a.At[1] + float64(j), a.At[2] + float64(k)}
					if at[0] <= float64(c.Times[0])+tiny && at[1] <= float64(c.Times[1])+tiny && at[2] <= float64(c.Times[2])+tiny {
						m.Balls = append(m.Balls, materials.Ball{Element: a.Element, At: c.place(at)})
					}
				}
			}
		}
	}
	if f.Metal {
		return m
	}
	for i, a := range m.Balls {
		for j, b := range m.Balls[:i] {
			if f.joined(a, b) {
				m.Joins = append(m.Joins, [2]int{j, i})
			}
		}
	}
	return m
}

// box is the twelve edges of the cells drawn.
func (c *Cell) box() (m materials.Model) {
	const corners, ways = 8, 3
	corner := func(n int) materials.Point {
		var at [3]float64
		for w := range ways {
			if n>>w&1 == 1 {
				at[w] = float64(c.Times[w])
			}
		}
		return c.place(at)
	}
	for n := range corners {
		for w := range ways {
			if n>>w&1 == 0 {
				m.Edges = append(m.Edges, [2]materials.Point{corner(n), corner(n | 1<<w)})
			}
		}
	}
	return m
}

func apart(a, b materials.Point) float64 {
	return math.Hypot(math.Hypot(a[0]-b[0], a[1]-b[1]), a[2]-b[2])
}

func (f *Form) joined(a, b materials.Ball) bool {
	for _, p := range f.Pairs {
		if p.A == a.Element && p.B == b.Element || p.A == b.Element && p.B == a.Element {
			far := apart(a.At, b.At)
			return far <= p.Within && far > tiny
		}
	}
	return false
}

// Around is what an atom of an element has about it: the fewest neighbours and the
// most, the nearest and the farthest of them in picometres.
type Around struct {
	Fewest, Most      int
	Nearest, Farthest float64
}

// Around counts the neighbours of every atom of an element in the whole crystal;
// false when its atoms are not known.
func (f *Form) Around(element string) (out Around, ok bool) {
	if !f.Drawn() {
		return out, false
	}
	out = Around{Fewest: math.MaxInt, Nearest: math.Inf(1)}
	take := func(n int, near, far float64) {
		out.Fewest, out.Most = min(out.Fewest, n), max(out.Most, n)
		out.Nearest, out.Farthest = min(out.Nearest, near), max(out.Farthest, far)
	}
	if f.Structure != nil {
		m := f.Model()
		n, near, far := make([]int, len(m.Balls)), math.Inf(1), 0.0
		for _, j := range m.Joins {
			long := apart(m.Balls[j[0]].At, m.Balls[j[1]].At)
			near, far = min(near, long), max(far, long)
			n[j[0]]++
			n[j[1]]++
		}
		most := 0 // those at the rim of a sheet lack some
		for _, of := range n {
			most = max(most, of)
		}
		take(most, near, far)
		return out, true
	}
	all := f.Cell.round()
	for _, a := range f.Cell.Atoms {
		if a.Element == element {
			take(f.about(a, all))
		}
	}
	return out, true
}

// round is the atoms of the cell and of the cells about it.
func (c *Cell) round() (out []materials.Ball) {
	const reach = 2 // cells each way
	for _, a := range c.Atoms {
		for i := -reach; i <= reach; i++ {
			for j := -reach; j <= reach; j++ {
				for k := -reach; k <= reach; k++ {
					out = append(out, materials.Ball{Element: a.Element, At: c.place([3]float64{a.At[0] + float64(i), a.At[1] + float64(j), a.At[2] + float64(k)})})
				}
			}
		}
	}
	return out
}

// about counts the neighbours of one atom of the cell among all those round it:
// those joined to it; in a metal those hardly farther than the nearest.
func (f *Form) about(a materials.Atom, all []materials.Ball) (n int, near, far float64) {
	const hardly = 1.15 // as materials takes it
	at := materials.Ball{Element: a.Element, At: f.Cell.place(a.At)}
	var long []float64
	near = math.Inf(1)
	for _, b := range all {
		if l := apart(at.At, b.At); l > tiny && (f.Metal || f.joined(at, b)) {
			long, near = append(long, l), min(near, l)
		}
	}
	for _, l := range long {
		if !f.Metal || l <= near*hardly {
			n++
			far = max(far, l)
		}
	}
	return n, near, far
}
