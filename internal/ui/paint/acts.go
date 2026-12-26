package paint

import "remarkablepro-common/ui/atlas"

// What a tap asks for on this atlas's own pages. The comment beside one that needs
// it says what a Spot's At is.
const (
	Cell            atlas.Act = atlas.Own + iota // the element tapped in the table
	Show                                         // the list of properties
	Shade                                        // the property
	About                                        // the page of the element chosen
	Everything                                   // every figure of what is showing
	Compare                                      // whose place the next element tapped takes: 0 or 1
	Beneath                                      // the nuclides of the element chosen
	Tower                                        // the towers, where they are tapped
	OpenTower                                    // the element whose tower to show on its own
	Slab                                         // a tower on its own, where it is tapped
	Chart                                        // the whole chart, where it is tapped
	Whole                                        // the whole chart
	Pick                                         // the element whose nuclides to show
	Ring                                         // the nuclide: Ringed tells which
	Shift                                        // the way the region moves: Shifted tells which
	OpenNuclide                                  // the page of the nuclide chosen
	Becomes                                      // what the nuclide chosen becomes
	OnChart                                      // the region round it
	Pass                                         // -1 for a half-life back, 1 for one on
	Along                                        // the place along the curve
	OpenSubstance                                // the substance
	ListAs                                       // 0 for a list of the substances, 1 for their diagrams
	Sort                                         // by name, else as first shown
	Point                                        // its diagram, where it is tapped
	Diagram                                      // back to it
	Set                                          // the quantity to type
	Digit                                        // the key's place among the figures
	Degrees                                      // 0 for kelvin, 1 for degrees Celsius
	Work                                         // the quantity to work out
	Put                                          // what was typed
	Graph                                        // 0 for a path at one pressure, 1 for one at one temperature
	Follow                                       // the figure a path shows
	OpenFamily                                   // the family, unless the page asks for a material
	ToFamilies                                   // the page of them all
	Rank                                         // 0 for the family alone, 1 for every material
	RankBy                                       // the kind of figure
	OpenMaterial                                 // the material, unless the page asks for one
	AboutMaterial                                // the material
	CompareMaterial                              // whose place the next material tapped takes: 0 or 1
)

// Where the acts of each further subject's own pages start; they are beside those
// pages.
const (
	SuperconductorsActs = atlas.Own + atlas.Each*(iota+1)
	SpectraActs
	CrystalsActs
	ElectromagnetismActs
	ExtremesActs
	MoleculesActs
)

// apart is how far apart the protons are in a Ring's number.
const apart = 1000

// Ringed is the nuclide a Ring is of.
func Ringed(at int) (z, n int) { return at / apart, at % apart }

// ways are those a region can move: up and right.
var ways = [][2]int{{1, 0}, {-1, 0}, {0, -1}, {0, 1}}

// Shifted is the way a Shift goes.
func Shifted(at int) (up, right int) { return ways[at][0], ways[at][1] }
