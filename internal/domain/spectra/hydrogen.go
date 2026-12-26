package spectra

import (
	"math"

	"remarkablepro-common/domain/figures"
)

// What hydrogen's lines are worked out from: the CODATA values of 2022 as
// Wikipedia gives them in Template:Physical constants/data, revision 1337726420.
const (
	rydberg = 10973731.568157 // of a nucleus without end, waves in a metre
	protons = 1836.152673426  // electrons that weigh as much as one proton
)

// The levels of the lines that can be seen, called Balmer's: each electron ends on
// the second one, from the third to the ninth. That from the tenth is shorter than
// the light we see.
const (
	endsOn     = 2
	startsFrom = 3
	startsLast = 9
)

// asGiven are the places behind the point that a line is given to: the formula
// leaves out the finer splitting of the levels, which moves a line by less.
const asGiven = 1

// Hydrogen is its spectrum by Rydberg's formula, whose constant is that of an
// electron and a proton that both move (FR-140). A formula tells no brightness.
func Hydrogen() Spectrum {
	const (
		perMetre = 1e2 // centimetres in a metre
		nano     = 1e7 // nanometres in a centimetre
	)
	s := Spectrum{Z: 1, By: ByFormula}
	own := rydberg / (1 + 1/protons) / perMetre
	for from := startsLast; from >= startsFrom; from-- {
		waves := own * (1.0/(endsOn*endsOn) - 1/float64(from*from))
		s.Lines = append(s.Lines, Line{At: rounded(nano/waves/Refraction(waves), asGiven)})
	}
	return s
}

// Refraction is how much shorter a wave is in air than in empty space, by how many
// there are of it in a centimetre of that: B. Edlén's formula of 1953 for dry air at
// 15 °C and 760 mm of mercury, as NBS Monograph 3, Table of Wavenumbers, prints it on
// page iv.
func Refraction(waves float64) float64 {
	return 1 + 6432.8e-8 + 2949810/(146e8-waves*waves) + 25540/(41e8-waves*waves)
}

// rounded is v to so many places behind the point.
func rounded(v float64, places int) figures.Decimal {
	const ten = 10
	return figures.Decimal{Digits: int64(math.Round(v * math.Pow(ten, float64(places)))), Places: places}
}
