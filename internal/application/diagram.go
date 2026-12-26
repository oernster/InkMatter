package application

import (
	"math"

	"inkmatter/internal/domain/fluids"
)

// Scale is what a diagram's edges stand for: kelvin across and powers of ten of
// the pressure up.
type Scale struct{ Cold, Hot, Low, High float64 }

// scales are the diagrams' by the substances' keys: each has its triple point,
// critical point and melting line on it.
var scales = map[string]Scale{
	"Water": {200, 800, 0, 9}, "Nitrogen": {40, 200, 2, 9}, "Oxygen": {35, 230, 0, 7.7},
	"Argon": {55, 230, 2, 9}, "CarbonDioxide": {150, 400, 3, 8.9}, "Helium": {1.4, 8, 2.5, 7.6},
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
	names := map[int]string{0: "1 Pa", 3: "1 kPa", 6: "1 MPa", 9: "1 GPa"}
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

// Region is a phase's name with where it stands on a diagram.
type Region struct {
	Phase      fluids.Phase
	Words      string
	Letter     string
	Across, Up float64
}

// Diagram is a substance's phases by temperature and pressure (FR-060). Melting
// ends where the diagram does or where what is held of it does.
type Diagram struct {
	Scale            Scale
	Boiling, Melting []fluids.Point
	Frost            []fluids.Point
	Triple, Critical fluids.Point
	Superfluid       bool
	Letters, Names   []Region // for a small drawing and for a large one
	Across, Up       []Mark   // along its edges
}

const (
	boilPoints  = 160
	meltPoints  = 120
	frostPoints = 80
)

// lettered are where the phases' letters stand on the small diagrams: solid,
// liquid, gas and supercritical.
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

// keyed are the phases of the key, in its order, with their letters.
var keyed = []struct {
	phase  fluids.Phase
	letter string
}{{fluids.Solid, "S"}, {fluids.Liquid, "L"}, {fluids.Gas, "G"}, {fluids.Supercritical, "SC"}}

// PhaseNames are what the phases are called.
var PhaseNames = [fluids.PhaseCount]string{
	fluids.Solid: "Solid", fluids.Liquid: "Liquid", fluids.Vapour: "Vapour", fluids.Gas: "Gas", fluids.Supercritical: "Supercritical",
}

// PhaseKey says what each colour and letter of the diagrams means.
func PhaseKey() (out []Region) {
	for _, k := range keyed {
		out = append(out, Region{Phase: k.phase, Words: PhaseNames[k.phase], Letter: k.letter})
	}
	return out
}

// diagram is a substance's, worked out once.
func (d *Desk) diagram(i int) Diagram {
	if d.diagrams[i] != nil {
		return *d.diagrams[i]
	}
	s := &d.Fluids[i]
	scale := scales[s.Key]
	g := Diagram{Scale: scale, Triple: s.Triple, Critical: s.Critical, Superfluid: s.Superfluid, Boiling: s.BoilingLine(boilPoints)}
	for _, m := range s.MeltingLine(meltPoints, scale.Hot) {
		if m.P >= s.Triple.P && scale.holds(m) {
			g.Melting = append(g.Melting, m)
		}
	}
	for n := range frostPoints + 1 {
		t := scale.Cold + (s.Triple.T-scale.Cold)*float64(n)/frostPoints
		if p, ok := s.Frost(t); ok {
			g.Frost = append(g.Frost, fluids.Point{T: t, P: math.Max(p, math.Pow(10, scale.Low))})
		}
	}
	for n, k := range keyed {
		x, y := scale.Place(lettered[s.Key][n])
		g.Letters = append(g.Letters, Region{Phase: k.phase, Words: PhaseNames[k.phase], Letter: k.letter, Across: x, Up: y})
	}
	for p, at := range spelled[s.Key] {
		x, y := scale.Place(at)
		g.Names = append(g.Names, Region{Phase: fluids.Phase(p), Words: PhaseNames[p], Across: x, Up: y})
	}
	g.Across, g.Up = scale.marks()
	d.diagrams[i] = &g
	return g
}
