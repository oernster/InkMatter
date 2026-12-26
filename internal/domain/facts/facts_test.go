package facts

import (
	"math"
	"testing"
)

// FR-204: a figure is ranked by its first number, whatever it is written with.
func TestTheSizeOfAFigure(t *testing.T) {
	t.Parallel()
	for value, want := range map[string]float64{
		"3.2": 3.2, "about 1,650": 1650, "1,900 to 2,300": 1900, "−13.1 × 10⁻⁶": -13.1e-6, "10¹¹ to 10¹⁸": 1e11, "2 × 10³": 2000, "−40": -40,
	} {
		if got, ok := (Fact{Value: value}).Size(); !ok || math.Abs(got-want) > 1e-12*math.Abs(want) {
			t.Errorf("%s is %g", value, got)
		}
	}
	if _, ok := (Fact{Value: "varies"}).Size(); ok {
		t.Error("a word has a size")
	}
}

func TestFindingAFigure(t *testing.T) {
	t.Parallel()
	all := []Fact{{Of: Edge, Value: "1", Unit: "pm"}, {Of: Edge, Value: "2"}, {Of: Gap, Value: "3"}}
	if f, ok := Find(all, Edge); !ok || f.String() != "1 pm" {
		t.Errorf("the first edge is %v", f)
	}
	if _, ok := Find(all, Density); ok {
		t.Error("a density was found")
	}
}
