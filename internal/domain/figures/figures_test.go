package figures

import (
	"errors"
	"testing"
)

// NFR-DIGITS-001: what is written has the digits that were read and no more.
func TestANumberKeepsItsDigits(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"5700": "5,700", "1.50": "1.50", "0.07": "0.07", "−48": "−48", "-0.5": "−0.5", "1.51E+6": "1,510,000", "2.7E-3": "0.0027",
		"1 262.122 6": "1,262.1226", "22,587": "22,587", "0": "0", "100": "100",
	} {
		d, err := Parse(in)
		if err != nil || d.String() != want {
			t.Errorf("%q reads as %s (%v), want %s", in, d, err, want)
		}
	}
	for _, in := range []string{"", "x", "1E", "1.2.3", "1234567890123456789012"} {
		if _, err := Parse(in); !errors.Is(err, ErrNumber) {
			t.Errorf("%q was read as a number", in)
		}
	}
}

func TestADecimalIsWorkedWith(t *testing.T) {
	t.Parallel()
	d, _ := Parse("7.874")
	if got := d.Shift(3).String(); got != "7,874" {
		t.Errorf("7.874 a thousand times over is %s", got)
	}
	if d.Float() != 7.874 || d.Count() != 4 || d.Power() != 0 {
		t.Errorf("7.874 is %v with %d digits and power %d", d.Float(), d.Count(), d.Power())
	}
	if got := d.Times(3, 2).String(); got != "11.81" {
		t.Errorf("one and a half times 7.874 is %s", got)
	}
	if got := (Decimal{Digits: 3}).Times(2, 1).String(); got != "6" {
		t.Errorf("twice 3 is %s", got)
	}
	for in, want := range map[string]string{"24110": "24,100", "24150": "24,200", "-24150": "−24,200", "99.96": "100", "5.5": "5.5"} {
		d, _ := Parse(in)
		if got := d.Round(3).String(); got != want {
			t.Errorf("%s to three digits is %s, want %s", in, got, want)
		}
	}
	if got := Near(0, 3); got != (Decimal{}) {
		t.Errorf("nothing is %v", got)
	}
}

func TestFiguresAreRaised(t *testing.T) {
	t.Parallel()
	if got := Raise("-2−1+a"); got != "⁻²⁻¹⁺a" || Lowered(got) != "−2−1+a" {
		t.Errorf("raised to %s and lowered to %s", got, Lowered(got))
	}
	for r, want := range map[rune]rune{'⁶': '6', '⁻': '−', '⁺': '+'} {
		if got, ok := Standing(r); !ok || got != want {
			t.Errorf("%c stands for %c", r, got)
		}
	}
	if _, ok := Standing('6'); ok {
		t.Error("a figure on the line was taken for a raised one")
	}
}
