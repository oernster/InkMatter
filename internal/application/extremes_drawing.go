package application

import (
	"cmp"

	"remarkablepro-common/domain/figures"

	"inkmatter/internal/domain/extremes"
)

// ExtremeField is a phase on a drawing: its edge in parts across and up. On is the phase its name stands
// on, which is another where the name goes beside it.
type ExtremeField struct {
	Key, Name, On string
	Ring          [][2]float64
	At            [2]float64
	Big           bool
}

// ExtremeLine is an edge between two of them. One nobody has published is a sketch (FR-181).
type ExtremeLine struct {
	Points [][2]float64
	Sketch bool
}

// ExtremeDot is a place worth a dot. Open is one of several where sources differ; one with a name is
// where that is.
type ExtremeDot struct {
	At   [2]float64
	Open bool
	Name string
}

// ExtremeDrawing is a substance's phases by temperature and pressure, in parts across and up.
type ExtremeDrawing struct {
	Fields     []ExtremeField
	Lines      []ExtremeLine
	Dots       []ExtremeDot
	Across, Up []Mark
}

// ExtremesTile is what stands on the subject's tile: the phases of ice.
type ExtremesTile struct{ Drawing ExtremeDrawing }

func (d *Desk) extremesTile() ExtremesTile {
	return ExtremesTile{extremeDrawing(&d.Extremes.Of[0])}
}

// extremeDrawing is a substance's drawing.
func extremeDrawing(s *extremes.Substance) (out ExtremeDrawing) {
	at := func(p extremes.Point) [2]float64 {
		return [2]float64{(p.T - s.Least.T) / (s.Most.T - s.Least.T), (p.P - s.Least.P) / (s.Most.P - s.Least.P)}
	}
	all := func(of []extremes.Point) (out [][2]float64) {
		for _, p := range of {
			out = append(out, at(p))
		}
		return out
	}
	for i := range s.Phases {
		if p := &s.Phases[i]; !p.Undrawn {
			out.Fields = append(out.Fields, ExtremeField{Key: p.Key, Name: cmp.Or(p.Drawn, p.Name), On: s.Under(p.At).Key, Ring: all(s.Bounds(p)), At: at(p.At), Big: p.Big})
		}
	}
	for i := range s.Edges {
		if e := &s.Edges[i]; !e.Hidden {
			out.Lines = append(out.Lines, ExtremeLine{Points: all(e.Line()), Sketch: e.Sketch()})
		}
	}
	for _, m := range s.Meets {
		for _, c := range m.Found {
			if c.T.Unit != "" {
				out.Dots = append(out.Dots, ExtremeDot{At: at(c.Point()), Open: m.Differ()})
			}
		}
	}
	for _, m := range s.Marks {
		out.Dots = append(out.Dots, ExtremeDot{At: at(m.At), Name: m.Name})
	}
	const digits = 6 // more than any mark has
	for _, t := range s.Across {
		out.Across = append(out.Across, Mark{at(extremes.Point{T: t})[0], figures.Plain(t, digits).String() + kelvin})
	}
	for _, p := range s.Up {
		out.Up = append(out.Up, Mark{at(extremes.Point{P: p})[1], figures.Plain(p/extremes.Units(s.Unit), digits).String() + " " + s.Unit})
	}
	return out
}
