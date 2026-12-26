// Package materials is some familiar solids: where their atoms lie, by the edges
// and places their sources give, with what was measured of each (REQUIREMENTS.md
// FR-080 to FR-083).
package materials

import (
	"math"

	"inkmatter/internal/domain/figures"
	"inkmatter/internal/domain/passage"
)

// Family is what a material is listed under.
type Family int

const (
	Carbon Family = iota
	Semiconductors
	Metals
	Compounds
	Families
)

// Shape is what repeats: a cell with square corners, one on a rhombus, a sheet
// one atom thick or a single molecule.
type Shape int

const (
	Cubic Shape = iota
	Hexagonal
	Sheet
	Molecule
	Shapes
)

// Measure is something measured of a material. What is kept has its number.
type Measure int

const (
	Density Measure = iota
	Hardness
	Melting
	Conductivity
	Gap
	Refraction
	Resistivity
	Mobility
	Stiffness
	Absorbs
	AbsorbsFrom
	Curie
	Across
	Measures
)

// Figure is what a source has for a measure: Note is the form, the direction or
// the conditions it holds for, empty when its source gives none.
type Figure struct {
	Of          Measure
	Value, Unit string
	Note        string
}

// Atom is one of a cell, at parts of its three edges.
type Atom struct {
	Element string
	At      [3]float64
}

// Structure is where the atoms are. The edges are in picometres; C is nothing
// where all are alike. Times is how many cells are drawn each way. Joined says
// that neighbours are drawn joined, as they are not in a metal.
type Structure struct {
	Shape  Shape
	Name   string // such as cubic
	A, C   figures.Decimal
	Atoms  []Atom
	Times  [3]int
	Joined bool
	// Note is the temperature or the limits of the drawing; By who found it.
	Note, By string
}

// Material is one of the solids.
type Material struct {
	Key           string // its own, which never changes
	Name, Formula string
	Family        Family
	Structure     Structure
	Figures       []Figure
	// Element is the symbol of the element whose words are its own; else Words
	// are.
	Element string
	Words   passage.Passage
}

// Point is a place in picometres.
type Point [3]float64

func (p Point) from(q Point) float64 {
	return math.Hypot(math.Hypot(p[0]-q[0], p[1]-q[1]), p[2]-q[2])
}

// Ball is an atom drawn.
type Ball struct {
	Element string
	At      Point
}

// Model is what is drawn of a structure: its atoms, the edges of the cells and
// which atoms are joined, by their places among the balls.
type Model struct {
	Balls []Ball
	Edges [][2]Point
	Joins [][2]int
}

// tiny is how far a place may be off by rounding, in parts of an edge.
const tiny = 1e-6

// place is where parts of the edges lie.
func (s *Structure) place(at [3]float64) Point {
	a, c := s.A.Float(), s.C.Float()
	if s.Shape == Cubic {
		return Point{at[0] * a, at[1] * a, at[2] * a}
	}
	// The second edge is at 120 degrees to the first.
	return Point{(at[0] - at[1]/2) * a, at[1] * a * math.Sqrt(3) / 2, at[2] * c}
}

// Model lays the atoms out: those of the cells with the ones on their faces.
func (s *Structure) Model() (m Model) {
	switch s.Shape {
	case Molecule:
		m.Balls = football(s.Atoms[0].Element, s.A.Float())
	case Sheet:
		m.Balls = ringed(s.sheet())
	default:
		m.Balls, m.Edges = s.cells(), s.box()
	}
	if s.Joined {
		m.Joins = joins(m.Balls)
	}
	return m
}

func (s *Structure) cells() (out []Ball) {
	for _, atom := range s.Atoms {
		for i := range s.Times[0] + 1 {
			for j := range s.Times[1] + 1 {
				for k := range s.Times[2] + 1 {
					at := [3]float64{atom.At[0] + float64(i), atom.At[1] + float64(j), atom.At[2] + float64(k)}
					if at[0] <= float64(s.Times[0])+tiny && at[1] <= float64(s.Times[1])+tiny && at[2] <= float64(s.Times[2])+tiny {
						out = append(out, Ball{atom.Element, s.place(at)})
					}
				}
			}
		}
	}
	return out
}

// box is the twelve edges round the cells drawn.
func (s *Structure) box() (out [][2]Point) {
	const corners, ways = 8, 3
	corner := func(n int) Point {
		var at [3]float64
		for w := range ways {
			if n>>w&1 == 1 {
				at[w] = float64(s.Times[w])
			}
		}
		return s.place(at)
	}
	for n := range corners {
		for w := range ways {
			if n>>w&1 == 0 {
				out = append(out, [2]Point{corner(n), corner(n | 1<<w)})
			}
		}
	}
	return out
}

// sheet is a piece of the sheet about as wide and as deep as Times says, in
// edges, with whole rings along it.
func (s *Structure) sheet() (out []Ball) {
	wide, deep := s.A.Float()*float64(s.Times[0])/2, s.A.Float()*float64(s.Times[1])/2
	reach := s.Times[0] + s.Times[1]
	for _, atom := range s.Atoms {
		for i := -reach; i <= reach; i++ {
			for j := -reach; j <= reach; j++ {
				p := s.place([3]float64{atom.At[0] + float64(i), atom.At[1] + float64(j), 0})
				if math.Abs(p[0]) <= wide && math.Abs(p[1]) <= deep {
					out = append(out, Ball{atom.Element, p})
				}
			}
		}
	}
	return out
}

// ringed leaves out the atoms that are in no ring: those joined to fewer than two
// others, until none is.
func ringed(balls []Ball) []Ball {
	for {
		joined := make([]int, len(balls))
		for _, j := range joins(balls) {
			joined[j[0]]++
			joined[j[1]]++
		}
		var kept []Ball
		for i, b := range balls {
			if joined[i] > 1 {
				kept = append(kept, b)
			}
		}
		if len(kept) == len(balls) {
			return balls
		}
		balls = kept
	}
}

// football is the sixty corners of the twenty hexagons and twelve pentagons,
// with a neighbour at the distance given.
func football(element string, apart float64) (out []Ball) {
	const signs, turns = 8, 3
	golden := (1 + math.Sqrt(5)) / 2
	for _, base := range [][3]float64{{0, 1, 3 * golden}, {1, 2 + golden, 2 * golden}, {golden, 2, 2*golden + 1}} {
		for sign := range signs {
			if base[0] == 0 && sign&1 == 1 {
				continue // nothing has no other sign
			}
			var p Point
			for i, v := range base {
				if sign>>i&1 == 1 {
					v = -v
				}
				p[i] = v * apart / 2 // these corners are 2 apart
			}
			for turn := range turns {
				out = append(out, Ball{element, Point{p[turn], p[(turn+1)%3], p[(turn+2)%3]}})
			}
		}
	}
	return out
}

// joins are the pairs that are neighbours: hardly farther apart than the
// nearest two.
func joins(balls []Ball) (out [][2]int) {
	const hardly = 1.15
	nearest := math.Inf(1)
	each := func(do func(i, j int, apart float64)) {
		for i := range balls {
			for j := range i {
				do(j, i, balls[i].At.from(balls[j].At))
			}
		}
	}
	each(func(_, _ int, apart float64) { nearest = min(nearest, apart) })
	each(func(i, j int, apart float64) {
		if apart <= nearest*hardly {
			out = append(out, [2]int{i, j})
		}
	})
	return out
}
