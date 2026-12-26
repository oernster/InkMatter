package molecules

import (
	"math"

	"inkmatter/internal/domain/materials"
)

// vector is a direction or a place.
type vector = [3]float64

func dot(a, b vector) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }

func cross(a, b vector) vector {
	return vector{a[1]*b[2] - a[2]*b[1], a[2]*b[0] - a[0]*b[2], a[0]*b[1] - a[1]*b[0]}
}

// Laid is the shape as it is drawn: its longest way across, its next longest up and
// tipped a little to show its depth. From its side it is turned a quarter round its
// longest way. It is never mirrored: a molecule and its mirror image are two.
// Nothing is laid where no shape is held.
func (m *Molecule) Laid(side bool) (out materials.Model) {
	const tilt = 0.45 // radians
	if m.Lacks != Shaped {
		return out
	}
	var middle vector
	for _, a := range m.Atoms {
		for i := range middle {
			middle[i] += a.At[i] / float64(len(m.Atoms))
		}
	}
	from := make([]vector, len(m.Atoms))
	for i, a := range m.Atoms {
		from[i] = vector{a.At[0] - middle[0], a.At[1] - middle[1], a.At[2] - middle[2]}
	}
	x, y := axes(from)
	z := cross(x, y)
	turn := tilt
	if side {
		turn += math.Pi / 2
	}
	sin, cos := math.Sincos(turn)
	for i, p := range from {
		up, near := dot(p, y), dot(p, z)
		out.Balls = append(out.Balls, materials.Ball{Element: m.Atoms[i].Element, At: materials.Point{dot(p, x), up*cos - near*sin, up*sin + near*cos}})
	}
	for _, j := range m.Joins {
		out.Joins, out.Orders = append(out.Joins, [2]int{j.A, j.B}), append(out.Orders, j.Order)
	}
	return out
}

// axes are the directions in which places about the middle reach farthest and next
// farthest: those of their spread, found by turning away what mixes each two
// (Jacobi's method).
func axes(of []vector) (first, second vector) {
	const rounds = 32 // far more than three directions need
	var spread [3]vector
	for _, p := range of {
		for i := range p {
			for j := range p {
				spread[i][j] += p[i] * p[j]
			}
		}
	}
	ways := [3]vector{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
	for round := range rounds {
		p, q := round%3, (round+1)%3
		sin, cos := math.Sincos(math.Atan2(2*spread[p][q], spread[q][q]-spread[p][p]) / 2)
		for i := range 3 {
			a, b := spread[i][p], spread[i][q]
			spread[i][p], spread[i][q] = cos*a-sin*b, sin*a+cos*b
		}
		spread[p], spread[q] = mixed(spread[p], spread[q], sin, cos)
		ways[p], ways[q] = mixed(ways[p], ways[q], sin, cos)
	}
	order := [3]int{0, 1, 2}
	for i := range order {
		for j := range i {
			if spread[order[i]][order[i]] > spread[order[j]][order[j]] {
				order[i], order[j] = order[j], order[i]
			}
		}
	}
	return ahead(ways[order[0]]), ahead(ways[order[1]])
}

func mixed(a, b vector, sin, cos float64) (vector, vector) {
	for i := range a {
		a[i], b[i] = cos*a[i]-sin*b[i], sin*a[i]+cos*b[i]
	}
	return a, b
}

// ahead is a direction or its opposite, whichever has its longest part above
// nothing, so that a molecule is always laid one way.
func ahead(v vector) vector {
	longest := 0
	for i := range v {
		if math.Abs(v[i]) > math.Abs(v[longest]) {
			longest = i
		}
	}
	if v[longest] < 0 {
		return vector{-v[0], -v[1], -v[2]}
	}
	return v
}
