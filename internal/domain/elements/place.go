package elements

import "slices"

// The size of the periodic table: its groups across and its periods down with
// the two rows set beneath.
const (
	Columns = 18
	Periods = 7
	Rows    = Periods + 2
)

// The two rows set beneath the table: the lanthanides and the actinides.
const (
	Lanthanides = Periods + 1
	Actinides   = Periods + 2
)

// The first and last element of each row beneath, which starts at firstBeneath.
const (
	lanthanum, lutetium  = 57, 71
	actinium, lawrencium = 89, 103
	firstBeneath         = 3
	sColumns             = 2  // at the left, which every period fills
	lastD                = 12 // the last column of the d block
	helium               = 2
)

// ends are the last elements of the periods, the noble gases.
var ends = [Periods]int{2, 10, 18, 36, 54, 86, 118}

// Period is the row of the periodic table an element belongs to.
func Period(z int) int {
	p := 1
	for z > ends[p-1] {
		p++
	}
	return p
}

// Place is an element's cell: its column from 1 and its row from 1, those from
// Lanthanides on being the rows beneath.
func Place(z int) (column, row int) {
	switch {
	case z >= lanthanum && z <= lutetium:
		return z - lanthanum + firstBeneath, Lanthanides
	case z >= actinium && z <= lawrencium:
		return z - actinium + firstBeneath, Actinides
	}
	row = Period(z)
	before := 0
	if row > 1 {
		before = ends[row-2]
	}
	if at := z - before; at <= sColumns && z != helium {
		return at, row
	}
	// The rest of a period ends at its noble gas, in the last column.
	return Columns - (ends[row-1] - z), row
}

// At is the element in a cell; 0 for a cell with none.
func At(column, row int) int {
	for z := 1; z <= Count; z++ {
		if c, r := Place(z); c == column && r == row {
			return z
		}
	}
	return 0
}

// Group is the column an element is grouped in; 0 for those of the f block, which
// are in none. Lutetium and lawrencium are under yttrium.
func Group(z int) int {
	column, row := Place(z)
	switch {
	case z == lutetium || z == lawrencium:
		return firstBeneath
	case row >= Lanthanides:
		return 0
	}
	return column
}

// blocks are named for the sort of shell that fills last.
const blocks = "spdf"

// Block is the block an element is in.
func Block(z int) string {
	g := Group(z)
	switch {
	case g == 0:
		return "f"
	case g <= sColumns || z == helium:
		return "s"
	case g <= lastD:
		return "d"
	}
	return "p"
}

// Family is a set of elements that behave alike.
type Family int

// The families, in the order of their key (FR-021).
const (
	Alkali Family = iota
	AlkalineEarth
	Transition
	PostTransition
	Metalloid
	Nonmetal
	NobleGas
	Lanthanide
	Actinide
	Unsorted // its chemistry is not known
	FamilyCount
)

// members are those whose place in the table does not tell their family. The
// sources and what they leave open are on the page About these figures.
var members = map[Family][]int{
	PostTransition: {13, 31, 49, 50, 81, 82, 83, 84},
	Metalloid:      {5, 14, 32, 33, 51, 52, 85},
	Unsorted:       {109, 110, 111, 113, 114, 115, 116, 117, 118},
	Nonmetal:       {1},
}

// FamilyOf is the family an element is put in.
func FamilyOf(z int) Family {
	for f, all := range members {
		if slices.Contains(all, z) {
			return f
		}
	}
	column, row := Place(z)
	switch {
	case row == Lanthanides:
		return Lanthanide
	case row == Actinides:
		return Actinide
	case column == 1:
		return Alkali
	case column == sColumns:
		return AlkalineEarth
	case column == Columns:
		return NobleGas
	case column <= lastD:
		return Transition
	}
	return Nonmetal
}
