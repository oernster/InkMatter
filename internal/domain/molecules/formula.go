package molecules

import "math"

// Side is where the hydrogens of a letter stand beside it.
type Side int

const (
	Right Side = iota
	Left
	Over
	Under
)

// Corner is an atom of a structural formula: At is across and up. One with no
// letter is a carbon whose hydrogens are left out.
type Corner struct {
	At        [2]float64
	Letter    string
	Charge    int
	Hydrogens int // written beside the letter
	Side      Side
}

// Skeleton is a structural formula. Whole says that every atom has its letter.
type Skeleton struct {
	Corners []Corner
	Joins   []Join
	Whole   bool
}

// Skeleton is a molecule's structural formula: every atom of a small one, else its
// carbons as corners with their hydrogens left out.
func (m *Molecule) Skeleton() (out Skeleton) {
	carbons, heavy := 0, 0
	for _, a := range m.Atoms {
		if a.Element == carbon {
			carbons++
		}
		if a.Element != hydrogen {
			heavy++
		}
	}
	out.Whole = carbons <= 1 || heavy <= 2
	at := make([]int, len(m.Atoms)) // where each atom went, less than nought for one left out
	for i, a := range m.Atoms {
		at[i] = -1
		if a.Element == hydrogen && !out.Whole {
			continue
		}
		c := Corner{At: a.Flat, Letter: a.Element, Charge: a.Charge}
		if a.Element == carbon && !out.Whole {
			c.Letter = ""
		}
		at[i] = len(out.Corners)
		out.Corners = append(out.Corners, c)
	}
	towards := make([][2]float64, len(out.Corners)) // the way a corner's joins lead, summed
	joins := make([]int, len(out.Corners))
	for _, j := range m.Joins {
		a, b := at[j.A], at[j.B]
		if a < 0 || b < 0 {
			if of := max(a, b); of >= 0 && out.Corners[of].Letter != "" {
				out.Corners[of].Hydrogens++
			}
			continue
		}
		out.Joins = append(out.Joins, Join{a, b, j.Order})
		for _, ends := range [][2]int{{a, b}, {b, a}} {
			joins[ends[0]]++
			for i := range towards[ends[0]] {
				towards[ends[0]][i] += out.Corners[ends[1]].At[i] - out.Corners[ends[0]].At[i]
			}
		}
	}
	for i := range out.Corners {
		out.Corners[i].Side = free(towards[i], joins[i])
	}
	return out
}

// free is the side of a corner that its joins leave free: across from the one it
// has or from where more of them lead.
func free(towards [2]float64, joins int) Side {
	across := math.Abs(towards[0]) >= math.Abs(towards[1])
	switch {
	case joins > 1 && !across && towards[1] > 0:
		return Under
	case joins > 1 && !across:
		return Over
	case towards[0] > tiny:
		return Left
	}
	return Right
}

const tiny = 1e-6 // how far off rounding may be
