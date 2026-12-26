package application

import (
	"strings"

	"remarkablepro-common/domain/figures"
)

// Entry is a quantity being typed (FR-061 to FR-063). Fresh is what stood there
// before: the first figure typed takes its place. Worked is which of the other
// two is worked out from it and the last.
type Entry struct {
	Of      Quantity
	Typed   string
	Fresh   bool
	Celsius bool
	Worked  Quantity
}

// freezing is 0 °C in kelvin.
var freezing = figures.Decimal{Digits: 27315, Places: 2}

// mostTyped is the most letters a quantity may have.
const mostTyped = 14

// SettingPage is the page a quantity is typed on.
type SettingPage struct {
	Title, Typed, Unit string
	Range              string
	Units              []string // to be shown in; none where there is one alone
	UnitOn             int
	Then               []Choice
	Note               string
	Signed             bool // it may be under nothing
}

// Choice is one of the two that can be worked out.
type Choice struct {
	Of    Quantity
	Label string
	On    bool
}

// Setting starts typing a quantity of the substance showing.
func (d *Desk) Setting(q Quantity) Entry {
	at := d.page.Phases
	e := Entry{Of: q, Fresh: true, Worked: at.Worked}
	if q == at.Worked { // which could not be told: the pressure is told by it
		e.Worked = Pressure
		return e
	}
	e.Typed = bare(at.Set[q].Round(shown))
	return e
}

func bare(d figures.Decimal) string {
	return strings.NewReplacer(",", "", figures.Minus, "-").Replace(d.String())
}

// Type adds what a key types to an entry; else it takes the last letter off.
func (e Entry) Type(types string, deletes bool) Entry {
	if e.Fresh && !deletes {
		e.Typed = ""
	}
	e.Fresh = false
	switch {
	case types == "-":
		if rest, minus := strings.CutPrefix(e.Typed, types); minus {
			e.Typed = rest
		} else {
			e.Typed = types + e.Typed
		}
	case deletes && e.Typed != "":
		e.Typed = e.Typed[:len(e.Typed)-1]
	case !deletes && len(e.Typed) < mostTyped && !(types == "." && strings.Contains(e.Typed, ".")):
		e.Typed += types
	}
	return e
}

// Shown changes whether an entry is in degrees Celsius, what was typed with it.
func (e Entry) Shown(celsius bool) Entry {
	if v, ok := e.value(); ok && celsius != e.Celsius {
		if celsius {
			v = v.Less(freezing)
		}
		e.Typed = bare(v)
	}
	e.Celsius = celsius
	return e
}

// value is the quantity typed, a temperature in kelvin; false when nothing is.
func (e Entry) value() (figures.Decimal, bool) {
	v, err := figures.Parse(e.Typed)
	if err != nil {
		return v, false
	}
	if e.Celsius {
		v = v.Plus(freezing)
	}
	return v, true
}

// SettingOf is the page of an entry.
func (d *Desk) SettingOf(e Entry) SettingPage {
	s, q := d.substance(), quantities[e.Of]
	p := SettingPage{
		Title: s.Name + ": " + strings.ToLower(q.label), Typed: strings.ReplaceAll(e.Typed, "-", figures.Minus), Unit: strings.TrimSpace(q.unit),
		Note: "Two of temperature, pressure and volume are set. The black one is worked out from them.",
	}
	switch e.Of {
	case Temperature:
		from, to := figures.Plain(s.Range.Least, closely), figures.Plain(s.Range.Most, closely)
		p.Units = []string{"K", "°C"}
		if e.Celsius {
			p.Unit, p.UnitOn, p.Signed = p.Units[1], 1, true
			from, to = from.Less(freezing), to.Less(freezing)
		}
		p.Range = "From " + from.String() + " " + p.Unit + " to " + to.String() + " " + p.Unit + "."
	case Pressure:
		p.Range = "Up to " + plain(s.Range.Pressure) + " Pa. Air at sea level: about 101,325 Pa."
	case Volume:
		p.Range = "Litres for each kilogram."
	}
	for other := range Quantities {
		if other != e.Of {
			p.Then = append(p.Then, Choice{other, quantities[other].label, other == e.Worked})
		}
	}
	return p
}

// Put sets what was typed. When the last of the two that tell the state has
// never been known, it answers an entry to type that one too. Nothing typed
// changes nothing.
func (d *Desk) Put(e Entry) (next Entry, asks bool) {
	at := &d.page.Phases
	v, ok := e.value()
	if !ok {
		return Entry{}, false
	}
	known := told(d.state())
	last := Quantities - e.Of - e.Worked // the three count 0, 1 and 2
	if last == at.Worked {
		at.Set[last] = figures.Near(known[last], closely)
	}
	at.Set[e.Of], at.Worked = v, e.Worked
	if at.Set[last].Digits != 0 {
		return Entry{}, false
	}
	return Entry{Of: last, Fresh: true, Worked: e.Worked}, true
}
