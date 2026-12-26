package application

import (
	"math"

	"inkmatter/internal/domain/fluids"
)

// Scale is what a diagram's edges stand for: kelvin across and powers of ten of
// the pressure up.
type Scale struct{ Cold, Hot, Low, High float64 }

// scales are the diagrams' by the substances' keys, where the rule under them
// would not do: each has its triple point, critical point and melting line on it.
var scales = map[string]Scale{
	"Water": {200, 800, 0, 9}, "Nitrogen": {40, 200, 2, 9}, "Oxygen": {35, 230, 0, 7.7},
	"Argon": {55, 230, 2, 9}, "CarbonDioxide": {150, 400, 3, 8.9}, "Helium": {1.4, 8, 2.5, 7.6},
}

// scaleOf is a substance's: beside where it can be a liquid, a quarter as much
// again colder and half as much hotter; from under its triple point's pressure to
// the highest its equation holds, well over the critical one all the same.
func scaleOf(s *fluids.Substance) Scale {
	if by, ok := scales[s.Key]; ok {
		return by
	}
	const colder, hotter, highest, over = .25, .5, 9, .78
	liquid := s.Critical.T - s.Triple.T
	return Scale{
		Cold: s.Triple.T - colder*liquid, Hot: s.Critical.T + hotter*liquid,
		Low: math.Floor(math.Log10(s.Triple.P)) - 1, High: min(highest, max(math.Log10(s.Range.Pressure), over+math.Log10(s.Critical.P))),
	}
}

// Place is how far across and up a temperature and a pressure stand, in parts.
func (s Scale) Place(of fluids.Point) (across, up float64) {
	return (of.T - s.Cold) / (s.Hot - s.Cold), (math.Log10(of.P) - s.Low) / (s.High - s.Low)
}

func (s Scale) at(across, up float64) (t, p float64) {
	return s.Cold + across*(s.Hot-s.Cold), math.Pow(10, s.Low+up*(s.High-s.Low))
}

// holds reports whether a point is on the diagram.
func (s Scale) holds(of fluids.Point) bool {
	x, y := s.Place(of)
	return x >= 0 && x <= 1 && y >= 0 && y <= 1
}

// marks are the temperatures and the powers of ten along a diagram's edges, one
// in three of the powers named.
func (s Scale) marks() (across, up []Mark) {
	const thousands = 3
	names := map[int]string{-3: "1 mPa", 0: "1 Pa", 3: "1 kPa", 6: "1 MPa", 9: "1 GPa"}
	a := Axis{From: s.Cold, To: s.Hot}
	a.even(" K")
	for e := int(math.Ceil(s.Low)); e <= int(math.Floor(s.High)); e++ {
		m := Mark{At: (float64(e) - s.Low) / (s.High - s.Low)}
		if e%thousands == 0 {
			m.Words = names[e]
		}
		up = append(up, m)
	}
	return a.Marks, up
}

// lettered are where the phases' letters stand on the small diagrams: solid,
// liquid, gas and supercritical. A substance not here has its by rule.
var lettered = map[string][4]fluids.Point{
	"Water":         {{T: 222, P: 3e5}, {T: 400, P: 3e7}, {T: 560, P: 3e3}, {T: 720, P: 1.4e8}},
	"Nitrogen":      {{T: 51, P: 2e6}, {T: 100, P: 1.1e7}, {T: 150, P: 1e4}, {T: 165, P: 3e7}},
	"Oxygen":        {{T: 44, P: 1e5}, {T: 105, P: 2e6}, {T: 170, P: 1e3}, {T: 190, P: 1.6e7}},
	"Argon":         {{T: 69, P: 6e6}, {T: 122, P: 1.3e7}, {T: 175, P: 1e4}, {T: 192, P: 2.7e7}},
	"CarbonDioxide": {{T: 183, P: 1.5e7}, {T: 262, P: 1.6e7}, {T: 320, P: 5e4}, {T: 355, P: 5e7}},
	"Helium":        {{T: 2.7, P: 1.9e7}, {T: 3.6, P: 9e5}, {T: 5.9, P: 6e3}, {T: 6.7, P: 2.2e6}},
}

// spelled are where the phases' names stand on a large diagram, by their order.
var spelled = map[string][fluids.PhaseCount]fluids.Point{
	"Water":         {{T: 235, P: 3e4}, {T: 420, P: 6e7}, {T: 440, P: 5e3}, {T: 715, P: 5e3}, {T: 723.5, P: 1.2e8}},
	"Nitrogen":      {{T: 51, P: 2e6}, {T: 100, P: 1.1e7}, {T: 98, P: 1e3}, {T: 165, P: 1e3}, {T: 165, P: 3e7}},
	"Oxygen":        {{T: 46, P: 3e5}, {T: 105, P: 2e6}, {T: 125, P: 30}, {T: 195, P: 30}, {T: 194, P: 1.6e7}},
	"Argon":         {{T: 69, P: 6e6}, {T: 122, P: 1.3e7}, {T: 122, P: 1e3}, {T: 192, P: 1e3}, {T: 192, P: 2.7e7}},
	"CarbonDioxide": {{T: 183, P: 1.5e7}, {T: 262, P: 1.6e7}, {T: 262, P: 1e4}, {T: 355, P: 1e4}, {T: 355, P: 5e7}},
	"Helium":        {{T: 2.7, P: 1.9e7}, {T: 3.6, P: 9e5}, {T: 4.6, P: 1.2e3}, {T: 6.7, P: 1.2e3}, {T: 6.7, P: 2.2e6}},
}

// middles are where the names of the phases of a substance under no hand-made
// diagram stand, by the phases' order, in parts across and up: each in the middle
// of its own.
func middles(s *fluids.Substance, on Scale) (at [fluids.PhaseCount][2]float64) {
	const wet, dry = .45, .7 // of the way from the triple point to the critical one
	x, y := on.Place(s.Triple)
	right, high := on.Place(s.Critical)
	boil := func(part float64) (across, up float64) {
		t := s.Triple.T + part*(s.Critical.T-s.Triple.T)
		return on.Place(fluids.Point{T: t, P: s.Boils(t)})
	}
	liquid, over := boil(wet)
	vapour, under := boil(dry)
	at[fluids.Solid] = [2]float64{x / 2, (y + 1) / 2}
	at[fluids.Liquid] = [2]float64{liquid, (over + 1) / 2}
	at[fluids.Vapour] = [2]float64{vapour, under / 2}
	at[fluids.Gas] = [2]float64{(right + 1) / 2, under / 2}
	at[fluids.Supercritical] = [2]float64{(right + 1) / 2, (high + 1) / 2}
	return at
}

// named are a substance's phases where their letters and their names stand. A
// solid with no border held has neither.
func named(s *fluids.Substance, on Scale) (letters, names []Region) {
	by, hand := middles(s, on), spelled[s.Key]
	for p, name := range PhaseNames {
		if p == int(fluids.Solid) && len(s.Melts) == 0 {
			continue
		}
		x, y := by[p][0], by[p][1]
		if hand[p] != (fluids.Point{}) {
			x, y = on.Place(hand[p])
		}
		names = append(names, Region{Phase: fluids.Phase(p), Words: name, Across: x, Up: y})
	}
	for n, k := range keyed {
		if k.phase == fluids.Solid && len(s.Melts) == 0 {
			continue
		}
		x, y := by[k.phase][0], by[k.phase][1]
		if at, ok := lettered[s.Key]; ok {
			x, y = on.Place(at[n])
		}
		letters = append(letters, Region{Phase: k.phase, Words: PhaseNames[k.phase], Letter: k.letter, Across: x, Up: y})
	}
	return letters, names
}
