package application_test

import (
	"math"
	"testing"

	. "inkmatter/internal/application"
	"inkmatter/internal/domain/fluids"
	"inkmatter/testkit"
)

// typed is an entry with each of the letters typed.
func typed(e Entry, all string) Entry {
	for _, r := range all {
		e = e.Type(string(r), false)
	}
	return e
}

// FR-062: a quantity is typed over the one that stood there.
func TestTyping(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenSubstance(water)
	e := d.Setting(Temperature)
	p := d.SettingOf(e)
	same(t, "what stood", p.Title+" "+p.Typed+" "+p.Unit, "Water: temperature 298.15 K")
	same(t, "the range", p.Range, "From 251.165 K to 1,273 K.")
	same(t, "no sign", p.Signed, false)
	same(t, "a letter off", d.SettingOf(e.Type("", true)).Typed, "298.1")
	e = e.Shown(true)
	p = d.SettingOf(e)
	same(t, "in degrees", p.Typed+" "+p.Unit, "25.00 °C")
	same(t, "their range", p.Range, "From −21.985 °C to 999.85 °C.")
	same(t, "a sign", p.Signed, true)
	same(t, "back", d.SettingOf(e.Shown(false)).Typed, "298.15")
	e = typed(e, "-1.5.")
	same(t, "one point alone", d.SettingOf(e).Typed, "−1.5")
	same(t, "the sign off", d.SettingOf(typed(e, "-")).Typed, "1.5")
	none := e.Type("", true).Type("", true).Type("", true).Type("", true).Type("", true)
	same(t, "nothing", none.Typed, "")
	same(t, "nothing in kelvin", none.Shown(false).Typed, "")
	if _, asks := d.Put(none); asks || d.Page().Phases.Set[Temperature].String() != "298.15" {
		t.Error("nothing typed changed the temperature")
	}
	same(t, "so many letters", len(typed(e, "1234567890123456789").Typed), 14)
	d.Put(typed(e, "").Shown(true))
	same(t, "the temperature put", d.Page().Phases.Set[Temperature].String(), "271.65")
	same(t, "the pressure's words", d.SettingOf(d.Setting(Pressure)).Range, "Up to 1,000,000,000 Pa. Air at sea level: about 101,325 Pa.")
	same(t, "the choices", labels(d.SettingOf(d.Setting(Pressure)).Then, func(c Choice) string {
		if c.On {
			return c.Label + " on"
		}
		return c.Label
	}), "Temperature; Volume on")
}

// FR-063: choosing what is worked out keeps the state; one never known is asked
// for next.
func TestWhatIsWorkedOut(t *testing.T) {
	t.Parallel()
	d := opened()
	d.OpenSubstance(water)
	was := d.TheSubstance()
	e := d.Setting(Pressure)
	e.Worked = Temperature
	if _, asks := d.Put(e); asks {
		t.Fatal("the volume is known and is asked for")
	}
	now := d.TheSubstance()
	same(t, "the density", now.Rows[0].Value, was.Rows[0].Value)
	same(t, "worked out now", now.Boxes[Temperature].How, "worked out")

	d = on(water, Temperature, "260", Pressure, "1E5")
	e = d.Setting(Temperature)
	e.Worked = Pressure
	next, asks := d.Put(typed(e, "300"))
	if !asks || next.Of != Volume {
		t.Fatalf("the volume is not known and %v is asked for: %v", next.Of, asks)
	}
	same(t, "its page", d.SettingOf(next).Range, "Litres for each kilogram.")
	if _, asks = d.Put(typed(next, "1.1")); asks {
		t.Error("more is asked for")
	}
	same(t, "both phases", len(d.TheSubstance().Pairs), 3)
}

// FR-066: water's density jumps where it boils.
func TestAPathAtOnePressure(t *testing.T) {
	t.Parallel()
	d := on(water, Temperature, "300", Pressure, "101325")
	d.Path(false)
	p := d.ThePath()
	same(t, "the rows", rows(p.Rows), "Boils at 373.124 K; Liquid 958.37 kg/m³; Vapour 0.59766 kg/m³")
	same(t, "two lines", len(p.Curves), 2)
	same(t, "liquid", p.Curves[0].Phase, fluids.Liquid)
	same(t, "then vapour", p.Curves[1].Phase, fluids.Vapour)
	same(t, "the axes", p.Across.Words+p.Up.Words, "Up: density, kg/m³")
	same(t, "by powers of ten", p.Up.Log, true)
	same(t, "figures to choose", len(p.Figures), 6)
	has(t, p.Note, "its density jumps there", "Below 273.15 K it is solid")
	d.Follow(fluids.Cp)
	p = d.ThePath()
	has(t, p.Note, "its Cp jumps there")
	same(t, "evenly", p.Up.Log, false)
	same(t, "chosen", p.On, int(fluids.Cp))

	p = path(on(water, Temperature, "300", Pressure, "3E7"), false)
	same(t, "one line", len(p.Curves), 1)
	same(t, "over the critical pressure", p.Curves[0].Phase, fluids.Supercritical)
	has(t, p.Note, "does not boil")
	p = path(on(water, Temperature, "300", Pressure, "300"), false)
	same(t, "vapour alone", p.Curves[0].Phase, fluids.Vapour)
	p = path(on(water, Temperature, "300", Pressure, "5E9"), false)
	same(t, "none", len(p.Curves), 0)
	has(t, p.Note, "no line to draw here")
}

func path(d desk, warm bool) PathPage {
	d.Path(warm)
	return d.ThePath()
}

func TestAPathAtOneTemperature(t *testing.T) {
	t.Parallel()
	p := path(on(water, Temperature, "500", Pressure, "1E5"), true)
	same(t, "the rows", rows(p.Rows), "Boils at 2.6392 MPa; Liquid 0.0012029 m³/kg; Vapour 0.075764 m³/kg")
	same(t, "liquid, vapour and the flat", len(p.Curves), 3)
	same(t, "flat", p.Curves[2].Flat, true)
	if a, b := p.Curves[2].Points[0][1], p.Curves[2].Points[1][1]; math.Abs(a-b) > 1e-9 {
		t.Errorf("the flat goes from %v to %v", a, b)
	}
	same(t, "pressures", labels(p.Up.Marks, func(m Mark) string { return m.Words }), "0.1; 1; 10; 100")
	p = path(on(water, Temperature, "700", Pressure, "1E5"), true)
	same(t, "gas", p.Curves[0].Phase, fluids.Gas)
	has(t, p.Note, "Over the critical temperature")
	p = path(on(water, Temperature, "100", Pressure, "1E5"), true)
	same(t, "none", len(p.Curves), 0)
	has(t, p.Note, "no line to draw at this temperature")
}

// Every path of every substance has marks along both its axes and stays within
// them.
func TestEveryPath(t *testing.T) {
	t.Parallel()
	for i := range testkit.Sources().Fluids {
		d := opened()
		d.OpenSubstance(i)
		for f := range fluids.FigureCount {
			for _, up := range []float64{.3, .6, .9} {
				d.Point(.6, up)
				d.Follow(f)
				for _, warm := range []bool{false, true} {
					d.Path(warm)
					p := d.ThePath()
					if n := len(p.Across.Marks); n < 4 || n > 12 {
						t.Errorf("%s: %d marks across", p.Name, n)
					}
					if n := len(p.Up.Marks); len(p.Curves) > 0 && (n < 3 || n > 12) {
						t.Errorf("%s, %s at %v: %d marks up", p.Name, p.Up.Words, up, n)
					}
					for _, c := range p.Curves {
						for _, at := range c.Points {
							if math.IsNaN(at[0]) || !p.Up.Log && (at[1] < 0 || at[1] > 1) {
								t.Fatalf("%s, %s: a point at %v", p.Name, p.Up.Words, at)
							}
						}
					}
				}
			}
		}
	}
}
