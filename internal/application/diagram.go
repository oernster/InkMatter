package application

import (
	"math"

	"inkmatter/internal/domain/fluids"
)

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
	NoFrost, NoMelt  bool     // where the solid turns to vapour, to liquid: not held
	Letters, Names   []Region // for a small drawing and for a large one
	Across, Up       []Mark   // along its edges
}

const (
	boilPoints  = 160
	meltPoints  = 120
	frostPoints = 80
)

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
	scale := scaleOf(s)
	g := Diagram{Scale: scale, Triple: s.Triple, Critical: s.Critical, Superfluid: s.Superfluid, Boiling: s.BoilingLine(boilPoints), NoFrost: len(s.Frosts) == 0, NoMelt: len(s.Melts) == 0}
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
	g.Letters, g.Names = named(s, scale)
	g.Across, g.Up = scale.marks()
	d.diagrams[i] = &g
	return g
}
