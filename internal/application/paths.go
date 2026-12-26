package application

import (
	"math"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/figures"

	"inkmatter/internal/domain/fluids"
)

// Mark is a figure along an axis, from 0 at its start to 1 at its end.
type Mark struct {
	At    float64
	Words string
}

// Axis is an edge of a graph.
type Axis struct {
	From, To float64
	Log      bool
	Marks    []Mark
	Words    string // what goes along it with its unit, empty where the marks say
}

// Part is how far along the axis a value stands.
func (a Axis) Part(v float64) float64 {
	if a.Log {
		return (math.Log10(v) - math.Log10(a.From)) / (math.Log10(a.To) - math.Log10(a.From))
	}
	return (v - a.From) / (a.To - a.From)
}

// Curve is one line of a path, in parts across and up: that of one phase; else
// Flat where two stand together.
type Curve struct {
	Phase  fluids.Phase
	Flat   bool
	Points [][2]float64
}

// PathPage is a figure along a pressure, else the pressure along a temperature
// (FR-066). Dome is where liquid and vapour stand together.
type PathPage struct {
	Name           string
	Warm           bool
	Box            Box
	Figures        []string
	On             int
	Across, Up     Axis
	Curves         []Curve
	Dome           [][2]float64
	Rows           []atlas.Row
	Note           string
	Place          string
	Earlier, Later bool
}

const (
	pathPoints = 300
	domePoints = 120
	// wide is how many times over a figure must grow for its axis to go by
	// powers of ten.
	wide = 50
)

// Path shows a path of the substance: along its temperature, else its pressure.
func (d *Desk) Path(warm bool) { d.page.Phases.View, d.page.Phases.Warm = OnePath, warm }

// Follow chooses the figure a path shows.
func (d *Desk) Follow(f fluids.Figure) { d.page.Phases.Figure = f }

// ThePath is the path showing.
func (d *Desk) ThePath() PathPage {
	at, of := &d.page.Phases, d.TheSubstance()
	p := PathPage{Name: of.Name, Warm: at.Warm, On: int(at.Figure), Place: of.Place, Earlier: of.Earlier, Later: of.Later}
	for _, f := range phaseFigures {
		p.Figures = append(p.Figures, f.label)
	}
	known := told(d.state())
	if at.Warm {
		p.Box = of.Boxes[Temperature]
		d.squeezed(&p, known[Temperature])
	} else {
		p.Box = of.Boxes[Pressure]
		d.heated(&p, known[Pressure])
	}
	return p
}

// inside is a substance's name within a sentence.
func inside(s *fluids.Substance) string {
	if s.Key == "R134a" {
		return s.Name
	}
	return strings.ToLower(s.Name)
}

// figureInside is a figure's name within a sentence.
func figureInside(f fluids.Figure) string {
	if f == fluids.Cp || f == fluids.Cv {
		return phaseFigures[f].label
	}
	return strings.ToLower(phaseFigures[f].label)
}

func up(f fluids.Figure) string { return "Up: " + figureInside(f) + ", " + phaseFigures[f].unit }

func (d *Desk) heated(p *PathPage, pressure float64) {
	s, f := d.substance(), d.page.Phases.Figure
	scale, of := scaleOf(s), phaseFigures[f]
	h := s.Heat(pressure, scale.Cold, scale.Hot, pathPoints)
	p.Across = Axis{From: scale.Cold, To: scale.Hot}
	p.Across.even(" K")
	if len(h.Lines) == 0 {
		p.Note = "There is no line to draw here. The equation holds " + d.rangeWords() + "."
		p.Up = Axis{To: 1, Words: up(f)}
		return
	}
	value := func(at fluids.Stop) float64 { return f.Of(at.Of) / of.over }
	low, high := math.Inf(1), math.Inf(-1)
	for _, l := range h.Lines {
		for _, at := range l {
			low, high = min(low, value(at)), max(high, value(at))
		}
	}
	p.Up = spread(low, high)
	p.Up.Words = up(f)
	for i, l := range h.Lines {
		c := Curve{Phase: fluids.Liquid}
		if i > 0 || pressure < s.Critical.P && l[0].Of.Rho < s.Reduce.Rho*s.Molar {
			c.Phase = fluids.Vapour
		} else if h.Boils == 0 && pressure >= s.Critical.P {
			c.Phase = fluids.Supercritical
		}
		for _, at := range l {
			c.Points = append(c.Points, [2]float64{p.Across.Part(at.T), p.Up.Part(value(at))})
		}
		p.Curves = append(p.Curves, c)
	}
	if h.Boils == 0 {
		p.Note = "Nothing is broken here: at this pressure " + inside(s) + " does not boil."
	} else {
		liquid, vapour := h.Lines[0], h.Lines[1][0]
		last := liquid[len(liquid)-1]
		p.Rows = []atlas.Row{atlas.Plain("Boils at", reckoned(h.Boils)+" K"), atlas.Plain("Liquid", figured(f, last.Of)+" "+of.unit), atlas.Plain("Vapour", figured(f, vapour.Of)+" "+of.unit)}
		p.Note = "The line is broken where " + inside(s) + " boils: its " + figureInside(f) + " jumps there."
	}
	if from := h.Lines[0][0].T; from > s.Range.Least {
		p.Note += " Below " + figures.Near(from, digits).String() + " K it is solid, which this equation does not cover."
	}
}

func (d *Desk) squeezed(p *PathPage, t float64) {
	const (
		under, over = 2, 1 // powers of ten about the critical pressure
	)
	s := d.substance()
	middle := math.Floor(math.Log10(s.Critical.P))
	liquid := 1 / (s.Dome(2)[0].V)
	p.Up = Axis{From: math.Pow(10, middle-under), To: math.Pow(10, middle+over), Log: true, Words: "Up: pressure, MPa"}
	p.Up.powers(mega)
	p.Across = Axis{From: math.Pow(10, math.Floor(-math.Log10(liquid))), To: 1, Log: true, Words: "Across: volume, m³/kg"}
	p.Across.powers(1)
	part := func(b fluids.Bulk) [2]float64 { return [2]float64{p.Across.Part(b.V), p.Up.Part(b.P)} }
	for _, b := range s.Dome(domePoints) {
		p.Dome = append(p.Dome, part(b))
	}
	q := s.Squeeze(t, p.Across.From, p.Across.To, pathPoints)
	for i, l := range q.Lines {
		c := Curve{Phase: fluids.Liquid}
		switch {
		case t >= s.Critical.T:
			c.Phase = fluids.Gas
		case i > 0:
			c.Phase = fluids.Vapour
		}
		for _, b := range l {
			c.Points = append(c.Points, part(b))
		}
		if len(c.Points) > 0 {
			p.Curves = append(p.Curves, c)
		}
	}
	switch {
	case q.Lines == nil:
		p.Note = "There is no line to draw at this temperature. The equation holds " + d.rangeWords() + "."
	case q.Flat[0].P == 0:
		p.Note = "Over the critical temperature there is no flat part: pressing the gas never makes a liquid with an edge of its own."
	default:
		a, b := q.Flat[0], q.Flat[1]
		p.Curves = append(p.Curves, Curve{Flat: true, Points: [][2]float64{part(a), part(b)}})
		volume := func(v float64) string { return figures.Near(v, digits).String() + " m³/kg" }
		p.Rows = []atlas.Row{atlas.Plain("Boils at", figures.Near(a.P/mega, digits).String()+" MPa"), atlas.Plain("Liquid", volume(a.V)), atlas.Plain("Vapour", volume(b.V))}
		p.Note = "Between the two dots the pressure stays the same while liquid turns to vapour. The edge of the green is where that starts and ends at every temperature."
	}
}

// spread is an axis that holds values from low to high.
func spread(low, high float64) Axis {
	if low > 0 && high > low*wide {
		a := Axis{From: math.Pow(10, math.Floor(math.Log10(low))), To: math.Pow(10, math.Ceil(math.Log10(high))), Log: true}
		a.powers(1)
		return a
	}
	const room = 0.06 // of the whole, over and under
	space := max(high-low, math.Abs(high)*room) * room
	a := Axis{From: low - space, To: high + space}
	a.even("")
	return a
}

// powers marks each power of ten, written over over.
func (a *Axis) powers(over float64) {
	const slack = 1e-9
	for e := math.Round(math.Log10(a.From)); e <= math.Log10(a.To)+slack; e++ {
		v := math.Pow(10, e)
		a.Marks = append(a.Marks, Mark{a.Part(v), plain(v / over)})
	}
}

// even marks four to nine round figures along an axis.
func (a *Axis) even(unit string) {
	const least = 4
	span := a.To - a.From
	step := math.Pow(10, math.Ceil(math.Log10(span)))
	for i := 0; span/step < least; i++ {
		step /= [...]float64{2, 2.5, 2}[i%3] // a half, a fifth, a tenth
	}
	for v := math.Ceil(a.From/step) * step; v <= a.To; v += step {
		a.Marks = append(a.Marks, Mark{a.Part(v), plain(math.Round(v/step)*step) + unit})
	}
}
