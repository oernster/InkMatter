package nuclides

// Decay is one way a nuclide decays, by the source's own code for it, with the
// share of its nuclei that go that way in hundredths.
type Decay struct {
	Code  string
	Share Measure
}

// way is what a code means: its name and how the nucleus changes. One that
// splits leaves nuclei nobody can name beforehand.
type way struct {
	name   string
	z, n   int
	splits bool
}

const (
	beta     = "beta minus"
	capture  = "electron capture"
	plus     = "beta plus"
	either   = "electron capture or beta plus"
	proton   = " with a proton"
	alpha    = " with an alpha"
	fission  = " with fission"
	neutrons = " neutrons"
	emission = " emission"
)

// ways are the codes in the source, every one of them (FR-043).
var ways = map[string]way{
	"B-":    {name: beta, z: 1, n: -1},
	"2B-":   {name: "double beta minus", z: 2, n: -2},
	"B-N":   {name: beta + " with a neutron", z: 1, n: -2},
	"B-2N":  {name: beta + " with 2" + neutrons, z: 1, n: -3},
	"B-3N":  {name: beta + " with 3" + neutrons, z: 1, n: -4},
	"B-4N":  {name: beta + " with 4" + neutrons, z: 1, n: -5},
	"B-5N":  {name: beta + " with 5" + neutrons, z: 1, n: -6},
	"B-6N":  {name: beta + " with 6" + neutrons, z: 1, n: -7},
	"B-7N":  {name: beta + " with 7" + neutrons, z: 1, n: -8},
	"B-P":   {name: beta + proton, z: 0, n: -1},
	"B-A":   {name: beta + alpha, z: -1, n: -3},
	"B-SF":  {name: beta + fission, splits: true},
	"EC":    {name: capture, z: -1, n: 1},
	"2EC":   {name: "double electron capture", z: -2, n: 2},
	"B+":    {name: plus, z: -1, n: 1},
	"2B+":   {name: "double beta plus", z: -2, n: 2},
	"EC+B+": {name: either, z: -1, n: 1},
	"ECP":   {name: capture + proton, z: -2, n: 1},
	"EC2P":  {name: capture + " with 2 protons", z: -3, n: 1},
	"ECA":   {name: capture + alpha, z: -3, n: -1},
	"ECSF":  {name: capture + fission, splits: true},
	"B+P":   {name: plus + proton, z: -2, n: 1},
	"B+2P":  {name: plus + " with 2 protons", z: -3, n: 1},
	"B+A":   {name: plus + alpha, z: -3, n: -1},
	"A":     {name: "alpha", z: -2, n: -2},
	"P":     {name: "proton" + emission, z: -1},
	"2P":    {name: "two-proton" + emission, z: -2},
	"N":     {name: "neutron" + emission, n: -1},
	"2N":    {name: "two-neutron" + emission, n: -2},
	"SF":    {name: "spontaneous fission", splits: true},
	// The source's words for fission that follows a capture or beta plus.
	"SF+EC+B+": {name: "capture or beta plus" + fission, splits: true},
	"IT":       {name: "internal transition"},
	"14C":      {name: "carbon-14" + emission, z: -6, n: -8},
	"24NE":     {name: "neon-24" + emission, z: -10, n: -14},
	"{+22}Ne":  {name: "neon-22" + emission, z: -10, n: -12},
	"{+24}Ne":  {name: "neon-24" + emission, z: -10, n: -14},
	"{+25}Ne":  {name: "neon-25" + emission, z: -10, n: -15},
	"34SI":     {name: "silicon-34" + emission, z: -14, n: -20},
	"{+34}Si":  {name: "silicon-34" + emission, z: -14, n: -20},
	// Which magnesium is not said, so neither is what is left.
	"Mg": {name: "magnesium" + emission, splits: true},
}

// KnownWay reports whether a code is one the atlas can name.
func KnownWay(code string) bool {
	_, ok := ways[code]
	return ok
}

// Name is the way in words.
func (d Decay) Name() string { return ways[d.Code].name }

// Leaves is what is left of n by a decay; false when it splits in ways nobody
// can name beforehand.
func (n Nuclide) Leaves(d Decay) (protons, neutrons int, ok bool) {
	w := ways[d.Code]
	return n.Z + w.z, n.N + w.n, !w.splits
}
