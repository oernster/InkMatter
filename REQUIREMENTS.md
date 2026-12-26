# InkMatter: Requirements

Approved on 2026-12-26 with its drawings. Appendix C names the test behind each
requirement as each is built.

## 1. Introduction

### 1.1 Purpose

An atlas of matter for the reMarkable Paper Pro. It lets the reader go from an
element to its nuclides, from a substance to its phases and from a material to its
structure; it always says what kind of figure it shows, under which conditions it
holds and where it came from. The figures are built in, so they need no network.

### 1.2 Intended audience

Whoever reads it on the tablet and whoever builds and maintains it.

### 1.3 Scope

Three phases. **All three phases are in scope.** Each phase ends in a release; work
on the next one starts after it.

| Phase | Release | Subjects |
|---|---|---|
| 1 | 1.0.0 | Elements, Nuclides |
| 2 | 1.1.0 | Phases, Materials, handwritten notes |
| 3 | 1.2.0 | Superconductors (superconductivity), Spectra (spectroscopy), Crystals, Electromagnetism (electronic and magnetic materials), Extreme phases (advanced phases), Molecules |

Won't this time:

- Nuclear isomers: phase 1 holds ground states only.
- Mixtures, reactions, ionised gases and dissociation in the phase explorer.
- Links to InkCosmos.
- Downloads of newer data: newer data comes with a new version of the app.

Out of scope (decided, not deferred):

- Instructions for preparing chemicals, processing materials or nuclear engineering;
  activity, dose, enrichment and reactor calculations.
- A value the source lacks or a state outside a model's stated range.
- Text written or summarised by AI.
- Animation, accounts and telemetry.
- Choosing the layout by hand: it follows the way the tablet is held (FR-008).
- Any change to the reMarkable system partition made by this application.

### 1.4 Definitions

| Term | Meaning |
|---|---|
| Tablet | The reMarkable Paper Pro this runs on |
| AppLoad | Community xovi extension that adds application launchers to the tablet's interface |
| Subject | One part of the atlas, with a tile of its own on the front page |
| Kind | What stands behind a figure: Measured, Evaluated (experts' choice among measurements), Worked out (from a published equation), Estimated (from trends) or Schematic (a drawing that explains, not to scale) |
| Element | All atoms with one number of protons, Z |
| Nuclide | One sort of nucleus: Z protons and N neutrons in the ground state; A is Z + N |
| Standard atomic weight | The mean mass of an element's atoms in ordinary materials beside a twelfth of carbon-12's; a range where materials differ |
| Mass number | A; shown in brackets for an element with no standard atomic weight, which is not one |
| Half-life | The time in which half of many nuclei decay |
| Substance | One chemically named pure material, such as O₂; never the same thing as its element |
| Provider | One published model of a substance with the range it holds for |
| Coexistence | Two phases together in balance, such as water and steam |
| Kept | Stored on the tablet, readable with no network |

### 1.5 References

- ISO/IEC/IEEE 29148:2018 (requirement quality characteristics)
- IAEA LiveChart of Nuclides data service:
  <https://www-nds.iaea.org/relnsd/vcharthtml/api_v0_guide.html>
- Wikipedia: <https://en.wikipedia.org>
- CoolProp: <https://github.com/CoolProp/CoolProp>
- IAPWS R14-08(2011), the melting and sublimation of ice: <https://www.iapws.org>
- Crystallography Open Database: <https://www.crystallography.net/cod/>
- NIMS SuperCon Datasheet, version 240322: <https://doi.org/10.48505/nims.4487>
- Meggers, Corliss and Scribner, Tables of Spectral-Line Intensities, NBS Monograph 145, 1975
- Martin, The spectrum of helium, Journal of Research of the NBS 64A, 1960
- Meggers and Humphreys, the spectra of neon, argon, krypton and xenon, Journal of Research
  of the NBS 13, 1934
- The refraction of air: NBS Monograph 3, 1960
- McCarty, Thermophysical Properties of Helium-4, NBS Technical Note 631, 1972
- Berman and Simon, On the graphite-diamond equilibrium, 1955
- Carbon's melting: <https://arxiv.org/abs/0804.1671> and <https://arxiv.org/abs/2503.02069>
- Hemingway and others, the quartz-coesite boundary, 1998:
  <https://pubs.usgs.gov/publication/70021027>
- PubChem: <https://pubchem.ncbi.nlm.nih.gov>
- InkCosmos: REQUIREMENTS.md, the nearest app in shape
- InkBoard: REQUIREMENTS.md, FR-030 and FR-043 (turning), NFR-COLOUR-002 (colours)
- WildFolio: REQUIREMENTS.md, its handwriting notebook
- The mock-ups at the root, one per layout (`LAYOUT` and `PORTRAIT`): `-FRONT`,
  `-TABLE`, `-PROPERTY`, `-ELEMENT`, `-COMPARE`, `-TOWERS`, `-TOWER-CARBON`,
  `-TOWER-IRON`, `-TOWER-MERCURY`, `-CHART`, `-REGION`, `-NUCLIDE`; those of section 3.7:
  `-MATERIALS-FAMILIES`, `-MATERIALS-FAMILY`, `-MATERIALS-RANKED`, `-MATERIAL-FIGURES`,
  `-ELEMENT-FIGURES`, `-NUCLIDE-FIGURES`, `-NUCLIDE-CHAIN`, `-PHASES-MANY`,
  `-SUBSTANCE-FIGURES`; those of section 3.8: `-FRONT-TEN`, `-SUPER-LIST`, `-SUPER-YEARS`,
  `-SUPER-ONE`, `-SPECTRA`, `-SPECTRUM`, `-FORMS-LIST`, `-FORMS`, `-CONDUCT`, `-MAGNETS`,
  `-ICE`, `-HELIUM`, `-CARBON`, `-MOLECULES`, `-MOLECULE`. The rest of phase 2 was approved
  from the app's own drawings, which are its golden images

## 2. Overall description

### 2.1 Product perspective

A seventh AppLoad application beside InkBoard, Inkquirer, CurioVault, InkEpoch,
WildFolio and InkCosmos, sharing their code through the `reMarkablePro-common`
module.

### 2.2 User classes

One: the reader.

### 2.3 Operating environment

The tablet as measured in InkBoard's section 2.3: aarch64, AppLoad 0.6.0 on xovi,
one 1620 × 2160 qtfb surface in RGB565, taps in surface pixels and a rotation code
on connecting and on every turn.

The sources, measured on a computer on 2026-12-26:

| What | What was measured |
|---|---|
| Wikipedia's element data boxes | One for each of the 118 elements. With a value: first ionisation energy 118, covalent radius 117, crystal structure 114, melting point 107, boiling point 102, electronegativity 99, thermal conductivity 95 |
| Conditions in them | Density is written with its temperature or its form ("graphite: 2.266"); carbon has a sublimation point and no melting point |
| Wikipedia's other element tables | Electron configurations, electron affinities, oxidation states and standard atomic weights with their ranges, each a page of its own |
| IAEA ground states | 3,386 rows in 0.9 MB: 244 stable, 179 with no half-life, 166 with a limit or an approximate half-life; 808 masses estimated from trends |
| CoolProp's fluids | 139, each a file of published coefficients with its range; water's and nitrogen's hold a melting curve as well. In release 8.1.0 water's file has two figures of a melting pressure the wrong way round beside IAPWS's own |
| Crystallography Open Database | Files of one sort say only that their contributors placed them in the public domain; others carry a narrower notice. 17 of the first sort give the forms of FR-160 within 5% of their density; none does for coesite or vaterite. A file for quartz (1538064) holds places that do not fit its own cell, so 1011097 is used |
| NIMS SuperCon Datasheet | 33,465 rows, 26,358 with a critical temperature, 1913 to 2023. The first year of a material in it is not the year of its discovery. Retracted and mistaken reports are not marked |
| NBS Monograph 145 | 70 metals from 200 to 900 nm in air, read from scanned pages; 38,090 lines confirmed a second way, 874 not and left out with 297 bands of oxides. Brightness is wrong in places, so the lower of two readings is used |
| The gases | Helium's lines from a paper of 1960, those of neon, argon, krypton and xenon from one of 1934, both of the National Bureau of Standards. Those four have no brightness. No table with plain terms was found for oxygen or nitrogen |
| PubChem's molecules | 170, each with a flat drawing; five have no computed shape |
| Helium's melting line | CoolProp's is wrong below about 2.2 K; Technical Note 631's equation agrees with its own table there |
| The equations on the tablet | One state in at most 0.41 ms; a boiling line of 300 points in at most 51 ms; a path of 2,000 states in at most 0.49 s |

Sources in the original plan that were turned down are in Appendix A.

### 2.4 Constraints

- C-1: The application runs under AppLoad 0.6.0 on xovi. Its launcher is named
  "InkMatter"; its folder is `/home/root/xovi/exthome/appload/inkmatter`.
- C-2: All application files live under `/home`.
- C-3: No API keys: every source is free and keyless.
- C-4: No user-specific data in source code, documentation or tests.
- C-5: Code the other apps share comes from `reMarkablePro-common` through a
  `replace` directive to the sibling folder; a piece a second app needs moves there
  rather than being copied.
- C-6: Clean architecture as in the other apps: ui → application → domain ←
  infrastructure, held by structural tests; domain and application at 100% coverage.
- C-7: All data is built into the application. Commands run by the maintainer make it
  from named versions of the sources, each checked by its SHA-256 or its revision.
- C-8: No data is released until its source's terms allow it to be passed on,
  commercially as well.
- C-9: Go only: no Python, no C or C++ on the tablet or in the commands.
- C-10: Quantities are held in SI units; the unit is part of the type's name.

### 2.5 Assumptions and dependencies

| ID | Assumption | Checked by | Confirm by |
|---|---|---|---|
| A-1 | The table's cells of pure colour and the chart's small squares read well on the panel | The user, on the tablet | The first build shown on the tablet |

## 3. Requirements

Priorities use MoSCoW: Must, Should, Could, Won't. Within a phase every requirement
is needed for that phase's release.

### 3.1 Functional requirements: every subject

**FR-001 Front page** (Must, phase 1)
InkMatter shall show a front page with one tile for each subject in that release; a
tap on a tile opens its subject.
Acceptance: 1.0.0 shows two tiles, 1.1.0 four, 1.2.0 ten.

**FR-002 Kind of figure** (Must, phase 1)
InkMatter shall show on every subject's page the word Measured, Evaluated,
Worked out, Estimated or Schematic for what is showing.
Acceptance: inspection of the golden images of every subject in both layouts.

**FR-003 Credit** (Must, phase 1)
InkMatter shall name on every subject's page the source of its figures and words with
their licence.
Acceptance: inspection of the golden images.

**FR-004 About these figures** (Must, phase 1)
When the reader taps About these figures in the corner menu, InkMatter shall show the
subject's sources, their versions and licences, what they leave out and the
conditions the figures hold for.
Acceptance: a test finds every source on the page of each subject that uses it.

**FR-005 Missing value** (Must, phase 1)
If a source has no value for a figure, then InkMatter shall write "not known" in its
place; in a cell of a table or chart it shall write "?".
Acceptance: oganesson's electronegativity shows "not known", never 0.

**FR-006 Bookmarks** (Must, phase 1)
InkMatter shall list the bookmarks, the latest first, offer "Keep this page" above them
and a cross on each that removes it; a tap on one shows that page.
Acceptance: a bookmark is there after a restart and shows the same page.

**FR-007 Bookmark not saved** (Must, phase 1; the failure path of FR-006)
If a bookmark cannot be saved, then InkMatter shall say so on the screen and log the
reason.
Acceptance: with the folder read-only, the words are shown.

**FR-008 Layout follows the tablet** (Must, phase 1)
When AppLoad reports a rotation, InkMatter shall draw whatever is showing again in the
landscape layout for codes 1 and 2 and in the portrait layout for codes 0 and 3,
keeping the element, the nuclide, the property, the region and an article's page.
Acceptance: a test per screen turning a fake screen and then tapping a control of the
new layout.

**FR-009 Start on the front page** (Must, phase 1)
When InkMatter starts, it shall show the front page. When the reader taps a subject's
tile, InkMatter shall show the page that subject opens on: the table for Elements, the
towers for Nuclides, the list of substances for Phases, the families for Materials, the list
by temperature for Superconductors, the elements' strips for Spectra, the recipes for
Crystals, the list by resistivity for Electromagnetism, ice for Extreme phases, the drawings
for Molecules. Until it is closed, the element chosen and the table's colouring stay as they
were left.
Decision (the user, 2026-12-26): a tile leads to its subject's first page, never to the
page inside it that was left.
Acceptance: close on uranium, open on the front page; leave Nuclides on carbon-14, tap its
tile and the towers show.

**FR-010 Corner menu** (Must, phase 1)
InkMatter shall offer in the shared corner menu: About these figures, About, Licence,
Close InkMatter and Back.
Acceptance: Close returns to the tablet's interface.

**FR-011 Words shown** (Must, phase 1)
InkMatter shall describe each element, material and phenomenon with whole sentences of
its Wikipedia article, unchanged, taken from a revision whose number is recorded.
Acceptance: a test compares every built-in sentence with its recorded revision.

**FR-012 Read about it** (Must, phase 1)
When the reader taps "Read about it", InkMatter shall show the Wikipedia article of
what is showing in the shared reader (its credits at the end) and keep it with its
pictures.
Acceptance: Back returns to the same page; the article opens again with the network
off.

**FR-013 Article that cannot be had** (Must, phase 1; the failure path of FR-012)
If an article is not kept and cannot be fetched, then InkMatter shall say on the page
whether Wi-Fi is needed, Wikipedia is busy or it has no such article.
Acceptance: with the network off, the page says that Wi-Fi is needed to read it the
first time.

**FR-014 Find** (Must, phase 1)
When the reader enters letters or figures on the shared keys, InkMatter shall list the
elements, nuclides, substances and materials that match: a name's word starting with
them, a symbol, an atomic number or a nuclide written as "carbon-14", "C-14" or "14C".
Acceptance: "14c" lists carbon-14 first; "sulph" and "sulf" both list sulfur; "fe"
lists iron first; "carb" lists carbon and carbon dioxide.

**FR-015 Nothing found** (Must, phase 1; the failure path of FR-014)
If nothing matches, then InkMatter shall say so and keep what was entered.
Acceptance: "zzz" shows the words.

### 3.2 Phase 1: Elements

**FR-020 The periodic table** (Must)
InkMatter shall draw all 118 elements in 18 groups and 7 periods with the lanthanides
and actinides in two rows beneath, each cell with its symbol and atomic number.
Acceptance: a test finds each Z from 1 to 118 in exactly one cell; iron is in group 8,
period 4.

**FR-021 Families** (Must)
When the table opens, InkMatter shall colour each cell by its family, with the
family's letter in the cell and a key naming each letter; elements whose chemistry is
not known have a family of their own.
Acceptance: neon carries the letter of the noble gases.

**FR-022 Colour by a property** (Must)
When the reader taps Show and chooses a property, InkMatter shall write each element's
value in its cell and colour it by one of seven bands holding equal numbers of
elements, with a key giving each band's lowest and highest value and the unit.
Decision: bands of equal number, since one or two extreme values would otherwise put
nearly every element in one colour.
Acceptance: iron's melting point shows 1811 K in the band holding it.

**FR-023 The properties offered** (Must)
InkMatter shall offer: family; block; standard atomic weight; electronegativity
(Pauling); first ionisation energy; electron affinity; covalent radius; state at 0 °C
and 101,325 Pa; melting point; boiling point; density; thermal conductivity; year of
discovery. Each names its scale and its conditions on the page.
Acceptance: the radius says "covalent"; no other radius is mixed in.

**FR-024 An element without a value** (Must; the failure path of FR-022)
If an element has no value for the property shown, then InkMatter shall draw its cell
white with "?" and say in the key how many have none given; it shall fill none in from
its neighbours.
Acceptance: the count of cells with a value plus the count without is 118.

**FR-025 Choosing an element** (Must)
When the reader taps a cell, InkMatter shall ring it and show the element's name,
atomic weight, configuration and the value of the property shown, with a button to
the element's own page.
Acceptance: golden images in both layouts.

**FR-026 One element** (Must)
InkMatter shall show on an element's page its words, standard atomic weight, electron
configuration, group, period and block, melting and boiling points, density,
electronegativity, first ionisation energy, oxidation states, discovery and the
nuclides found in nature with their shares; the arrows go to the elements before and
after it.
Acceptance: carbon shows C-12 at 98.94% and C-13 at 1.06%.

**FR-027 A weight that is a range** (Must)
If an element's standard atomic weight is a range, then InkMatter shall show both ends;
if it has none, then InkMatter shall show the mass number of its longest-lived nuclide
in brackets, saying that it is one.
Acceptance: carbon shows 12.0096 to 12.0116; technetium shows a number in brackets.

**FR-028 Conditions and forms** (Must)
Where the source names a form or a condition for a value, InkMatter shall show it beside
the value.
Acceptance: carbon's density says "graphite"; carbon shows a sublimation point and no
melting point. Sulfur melts at 388.36 K in its alpha form: the 8 of S₈ is never read as
its figure.

**FR-029 Shells drawn** (Must)
InkMatter shall draw the number of electrons in each shell as rings around the nucleus,
marked Schematic, saying that electrons do not travel on such paths.
Acceptance: iron's rings hold 2, 8, 14 and 2.

**FR-030 Two elements compared** (Must)
When the reader taps Compare and chooses a second element, InkMatter shall show both
elements' values side by side with their units, conditions and forms; where the forms
or conditions differ it says so.
Acceptance: copper beside iron in both layouts; the unit is written once for a row
only when both values share it.

**FR-031 Predicted values** (Must)
Where the source marks a value as predicted, calculated or extrapolated, InkMatter shall
write that word beside it; in a cell of the table it shall mark a corner, which the page
explains.
Acceptance: oganesson's melting point says "predicted"; iron's does not.

### 3.3 Phase 1: Nuclides

**FR-039 Towers on the periodic table** (Must)
When the reader opens Nuclides, InkMatter shall draw the periodic table seen from a corner
with a tower on each element: one slab for each of its nuclides, the lightest at the
bottom, coloured by half-life as FR-040's squares are. A tap on a tower opens that tower on
its own (FR-050), as does choosing its element with Go to an element; a button leads to the
whole chart.
Decision (the user, 2026-12-26): Nuclides opens on the towers rather than on the flat chart.
Acceptance: 118 towers hold 3,383 slabs, the three sorts of nuclei with no proton belonging
to no element; no tower hides another's symbol in either layout.

**FR-040 The chart** (Must)
InkMatter shall draw every nuclide in the built-in data as a square with neutrons to the
right and protons upwards, both axes named and numbered, coloured by half-life: stable
black, seven bands from under a second to over a million years, not known grey.
Acceptance: 3,386 squares are drawn; the counts in the key add up to the same.

**FR-041 A closer look** (Must)
When the reader taps the chart, InkMatter shall show the region round that place with
each nuclide's name and half-life written in its square; the arrows move the region
one way at a time.
Acceptance: a tap at 8 neutrons and 6 protons shows C-14 with 5,700 years.

**FR-042 The edge of the chart** (Must; the failure path of FR-041)
If there is nothing further in a direction, then InkMatter shall draw that arrow in grey
and stay where it is. A tap where no nuclide is known goes to the nearest one.
Acceptance: from hydrogen the arrow downwards is grey.

**FR-043 One nuclide** (Must)
When the reader taps a nuclide in the region, InkMatter shall show its protons, neutrons,
half-life with its uncertainty, ways of decay with their shares, what each leaves, spin
and parity, mass and share in nature; the arrows go to the nuclides of the same element
before and after it.
Acceptance: carbon-14 shows beta minus at 100%, leaving nitrogen-14.

**FR-044 Limits and guesses kept** (Must)
Where the source marks a half-life as a limit or approximate, InkMatter shall write
"more than", "less than" or "about" before it; where it marks a mass as estimated from
trends, it shall say "estimated".
Acceptance: a test over every row finds the word wherever the source has the mark.

**FR-045 Stable is not unknown** (Must)
InkMatter shall write "stable" only where the source says so and "not known" where it
gives no half-life. Where all the source says is that a half-life is longer than some time
under a second, InkMatter shall give the nuclide the colour of one not known and still
write the limit.
Acceptance: 244 nuclides say stable; 278 have the colour of one not known, 99 of them with a
limit such as ">300 ns".

**FR-046 How much is left** (Must)
InkMatter shall draw for a nuclide with a known half-life the share left of many nuclei
against time, from none to six half-lives, with a marker at the time shown and that
time and share in figures; a tap on the curve or an arrow moves the marker.
Acceptance: carbon-14 after 11,400 years shows 25%.

**FR-047 No half-life, no curve** (Must; the failure path of FR-046)
If a nuclide is stable or its half-life is not known or is only a limit, then InkMatter
shall say so in the curve's place.
Acceptance: carbon-12 says that it is stable and shows no curve.

**FR-048 Many, not one** (Must)
InkMatter shall say beside the curve that it holds for a great many nuclei and that
nobody can say when any one of them decays.
Acceptance: inspection of the golden images.

**FR-049 From an element to its nuclides** (Must)
When the reader taps Nuclides on an element's page, InkMatter shall show the region of the
chart holding that element's stable or longest-lived nuclide, with the element's row
marked.
Acceptance: from tin the region holds Sn-120.

**FR-050 One element's tower** (Must)
When the reader taps a tower, InkMatter shall draw that element's tower large, seen from the
same corner, with the name and the half-life of each nuclide written beside its slab. A tower
too tall for the page shall be cut into pieces side by side, filled from the lightest, so that
no element needs a second page. A tap on a slab or its words opens that nuclide's page
(FR-043), from which a button leads back to the tower; the arrows go to the element before and
after; buttons lead to the element's place on the chart (FR-041) and to its page (FR-026).
Decision (the user, 2026-12-26): the towers lead to a tower and not to the flat chart.
Acceptance: carbon shows 14 slabs in one piece, C-8 at the bottom and C-22 at the top; mercury
shows 47 in three pieces in landscape and two in portrait; from hydrogen the arrow back is
grey.

### 3.4 Phase 2: Phases

Its drawings, like those of 3.5 and 3.6, were approved on 2026-12-26.

**FR-060 The phase diagram** (Must)
InkMatter shall draw a substance's phases by temperature and pressure (logarithmic) with
its boundaries, triple point and critical point named. Phase 2 holds water, nitrogen,
oxygen, argon, carbon dioxide and helium-4 above its superfluid range.
Acceptance: nitrogen's triple point is at 63.151 K and its critical point at 126.192 K.

**FR-061 A state by temperature and pressure** (Must)
When the reader sets a temperature and an absolute pressure, InkMatter shall show the
phase, density, enthalpy, entropy and heat capacities with their units.
Acceptance: water at 298.15 K and 100,000 Pa is liquid at 997.05 kg/m³ to within 0.01%.

**FR-062 A state by temperature and volume** (Must)
When the reader sets a temperature and a volume for each kilogram, InkMatter shall show
the pressure and phase; in coexistence it shows the share that is vapour.
Acceptance: the pressure found from a state's own volume returns that state's pressure to
within 0.01%.

**FR-063 The third is worked out** (Must)
InkMatter shall let the reader set two of temperature, pressure and volume and shall mark
the third as worked out.
Acceptance: no control changes the third.

**FR-064 On the boundary** (Must; a failure path of FR-061)
If a temperature and a pressure lie where two phases coexist, then InkMatter shall name
both phases and say that their shares cannot be told from these two alone.
Acceptance: water at 373.124 K and 101,325 Pa names liquid and vapour with no single
density.

**FR-065 Outside the range** (Must; a failure path of FR-061 and FR-062)
If a state is outside the provider's range, then InkMatter shall keep what was set, show no
figure and say which range is held.
Acceptance: water at 3,000 K shows the words.

**FR-066 Paths** (Must)
InkMatter shall draw a property against temperature at a set pressure and pressure against
volume at a set temperature, broken where the phase changes.
Acceptance: no line joins the density of water to that of steam at 101,325 Pa.

### 3.5 Phase 2: Materials

**FR-080 The materials** (Must)
InkMatter shall hold materials in families (FR-201 says how many), among them diamond, graphite,
graphene, a fullerene, silicon, germanium, copper, aluminium, iron, sodium chloride and
ice, each with its words, structure and figures.
Acceptance: each has a source for every figure.

**FR-081 Conditions beside every figure** (Must)
InkMatter shall show with each figure its temperature, pressure, direction in the crystal
and sample, where the source gives them.
Acceptance: graphite's thermal conductivity names its direction.

**FR-082 Unlike things not compared** (Must)
If two materials' figures differ in kind (a sheet's against a bulk solid's), then InkMatter
shall say so in place of comparing them.
Acceptance: graphene's sheet value is never shown beside copper's in one unit.

**FR-083 A structure drawn** (Must)
InkMatter shall draw a material's unit cell from its published structure in two fixed views
with the cell's outline, its edges in picometres and the authors of the structure named. A
sheet is drawn as a piece of it and a molecule whole.
Acceptance: diamond's edge is 356.7 pm.

### 3.6 Phase 2: Handwritten notes

**FR-100 Notes by hand** (Must)
When the reader taps Notes on the page of an element, nuclide, substance or material,
InkMatter shall open a page for writing with the marker that belongs to it and keep what
is written.
Rationale: writing is why people own this tablet. Decision (the user, 2026-12-26): not in
1.0.0 but wanted.
Acceptance: a note written on carbon is there after a restart and on no other page.

**FR-103 Notes only where there is something to write in** (Must)
While a page is about no one element, nuclide, substance or material, InkMatter shall show
no Notes control. Where anything is written, the bookmarks shall hold a button that lists
it, the latest first; a line of that list opens its notebook.
Rationale: a control named Notes that opens no page to write on misleads (the user,
2026-12-26).
Acceptance: the front page has no Notes control; carbon's page has one.

**FR-101 One notebook for the apps** (Must)
InkMatter's notes shall use WildFolio's notebook code, moved to the shared module (C-5).
Acceptance: WildFolio's own tests pass over the moved code.

**FR-102 A note not saved** (Must; the failure path of FR-100)
If a note cannot be saved, then InkMatter shall say so, keep it on the screen and log the
reason.
Acceptance: with the folder read-only, the words are shown and the ink stays.

### 3.7 Fuller figures

The user, 2026-12-26: what is reported "is really limited". Drawn in both layouts and
approved that day. The counts are those of the sources as read then.

**FR-200 Every figure of an element** (Must)
When the reader asks for all the figures of an element, InkMatter shall show each figure of
its data box in groups: atom, crystal, heat, strength, electricity and magnetism, name and
history. FR-027 and FR-028 hold for each.
Rationale: the boxes hold 32 kinds of figure for the middle element, 8 for the poorest and
37 for the richest.
Acceptance: iron shows a Young's modulus of 211 GPa and a Curie point of 1,043 K.

**FR-201 Materials in families** (Must)
InkMatter shall hold at least 200 materials in families, opening on the families; a tap on
one lists what is in it.
Rationale: of 212 candidates asked for, 183 have a data box; 76 metals can be taken from the
elements.
Acceptance: the count is reached and each figure has a source.

**FR-202 Every figure of a material** (Must)
When the reader asks for all the figures of a material, InkMatter shall show each figure its
source gives with its conditions, in groups.
Acceptance: zinc oxide shows a band gap of 3.2 eV marked direct.

**FR-203 A structure only where it is known** (Must; the failure path of FR-083)
If no published structure of a material has been checked against its formula and its
symmetry, then InkMatter shall say that its atoms are not drawn and draw none.
Rationale: a source names several forms of some materials, so a structure read by machine
can be that of the wrong one.
Acceptance: a test finds each drawn cell to hold its material's atoms in the right numbers.

**FR-204 Materials ranked** (Must)
InkMatter shall draw one family (else all the materials) as bars in order of a figure the reader
chooses. FR-082 holds.
Acceptance: indium antimonide's band gap stands before silicon's; a material without the
figure is counted below the bars and not drawn at nought.

**FR-205 Every figure of a nuclide** (Must)
When the reader asks for all the figures of a nuclide, InkMatter shall show those of FR-043
with its binding energy, the energy to take out a neutron or a proton, the energy each decay
lets go, its charge radius, its magnetic and quadrupole moments and the year it was found,
where the source gives them, with its place on the curve of binding energy.
Rationale: of 3,386 nuclides 3,357 have a binding energy, 1,147 a magnetic moment and 909 a
radius.
Acceptance: uranium-238 shows 7.5701 MeV for each particle.

**FR-206 What a nuclide becomes** (Must)
When the reader asks what a nuclide becomes, InkMatter shall draw each step of its likeliest
decay down to a stable nuclide with the half-life of each, saying which ways are left out.
Acceptance: uranium-238 comes to lead-206 in 14 steps.

**FR-207 A decay that cannot be followed** (Must; the failure path of FR-206)
If a step leaves a nuclide the source does not hold or whose decay it does not give, then
InkMatter shall end the drawing there and say why.
Acceptance: a test follows every nuclide and none goes round for ever.

**FR-208 More substances** (Must)
InkMatter shall hold at least 24 substances in Phases, each checked against the reference
values of its equation (NFR-ACCURATE-002), shown by the range in which each can be a liquid.
Where no border of the solid is held, the diagram shall say so and draw none.
Rationale: the fluid files hold 137 substances, 30 of them with a melting line. Hydrogen's
is left out: it misses the triple point by about 24 MPa.
Acceptance: water, ammonia, methane, hydrogen and xenon are among them.

**FR-209 Every figure of a state** (Must)
When the reader asks for all the figures of a state, InkMatter shall add to those of FR-061
its internal energy, speed of sound, compressibility and expansion; where a published
equation gives them, its viscosity, thermal conductivity and surface tension.
Rationale: 76 substances have an equation for viscosity, 72 for conductivity and 109 for
surface tension.
Acceptance: water at 298.15 K and 100,000 Pa shows 1,496.7 m/s and 0.8900 mPa s.

### 3.8 Phase 3

Drawn in both layouts from the real sources; the figures in the drawings are the sources'
own. The user approved the drawings on 2026-12-26. FR-002 to FR-005, FR-011 to
FR-015 and the notes of FR-100 hold for each subject.

#### Superconductors

**FR-120 The list by temperature** (Must)
InkMatter shall list at least 60 superconductors from the highest temperature below which
resistance is gone to the lowest, each with its formula, its family (cuprate, iron-based,
hydride or other), the pressure it needs and its standing: demonstrated or retracted.
Acceptance: LaH₁₀ shows 250 K at 150 GPa; lead shows 7.19 K.

**FR-121 A claim that was retracted** (Must; the failure path of FR-120)
If the paper behind a claim was retracted, then InkMatter shall draw it as a dashed outline
in the list, as a cross among the years and with the word "retracted" in both, never as a
bar or a dot of its family.
Acceptance: the claims of 288 K (2020) and 294 K (2023) are drawn so.

**FR-122 The reports by year** (Must)
InkMatter shall draw the reports of the NIMS datasheet by year and temperature in the
colours of their families, with the boiling point of nitrogen and a warm room marked.
Acceptance: 1987 shows the first reports above 77 K; the page counts 26,171 reports.

**FR-123 A report nobody upheld** (Must; the failure path of FR-122)
If a report is higher than the highest demonstrated temperature of its family in the list of
FR-120, then InkMatter shall leave it out of the drawing and say on the page how many were
left out.
Rationale: the datasheet does not mark withdrawn or mistaken reports; it holds 323 K for 2001.
Acceptance: the number on the page equals the number left out; no dot stands above 250 K.

**FR-124 One superconductor** (Must)
When the reader opens a superconductor, InkMatter shall show the lowest, middle and highest
temperature reported, how many reports there are, its standing and the year of the first
report in the table; where its field at 0 K has a source, it shall draw the field it bears by
temperature, marked as worked out.
Acceptance: Nb₃Sn shows 27 reports from 17.2 to 18.3 K.

**FR-125 No field given** (Must; a failure path of FR-124)
If a superconductor has no sourced field, then InkMatter shall say "not known" and draw no
curve.
Acceptance: LaH₁₀ shows the words.

#### Spectra

**FR-140 The lines of each element** (Must)
InkMatter shall draw the lines an element gives between 380 and 750 nm on a black strip, each
in the nearest pure colour of its wavelength, with a scale in nanometres and the words "in
air".
Rationale: brightness is told by the width of a line and by a chart beneath, since every
colour is pure.
Acceptance: hydrogen's red line is at 656.3 nm.

**FR-141 One element's lines** (Must)
When the reader opens an element's lines, InkMatter shall show its strip, the brightness of
each line on a scale of tenfold steps and its brightest lines in figures; "Every line" shows
all that are held, those outside the visible range too.
Acceptance: calcium shows 393.366 and 396.847 nm.

**FR-142 A line that could not be checked** (Must; the failure path of FR-141)
If a line read from the printed table was not found a second time or does not fit the atom's
own energy levels, then InkMatter shall leave it out and say on the page that a missing line
is not one the element lacks.
Rationale: the table was read from scanned pages. 38,090 lines were confirmed; some real
ones were not.
Acceptance: a test finds no unconfirmed line in the packed data.

**FR-143 Match a line** (Must)
When the reader sets a wavelength, InkMatter shall list the elements with a line within
0.5 nm of it, the nearest first.
Acceptance: 589.0 nm lists sodium among them.

**FR-144 Nothing matches** (Must; the failure path of FR-143)
If no line is held within 0.5 nm of the wavelength set, then InkMatter shall say so and name
the nearest one held.
Acceptance: a wavelength between two lines shows the words.

#### Crystals

**FR-160 One recipe, several crystals** (Must)
InkMatter shall list at least nine compositions that form more than one crystal, each with
its forms and the system of each; a tap on one shows its forms side by side, drawn and with
their figures.
Acceptance: carbon shows diamond, graphite and C₆₀ with their densities; graphene is a tap
away.

**FR-161 More structures** (Must)
InkMatter shall draw the structures of the forms of FR-160 from the Crystallography Open
Database, each naming its entry and its authors; a form simple enough to be laid out from its
published cell names the article instead.
Acceptance: calcite and aragonite are drawn, each with its entry.

**FR-162 A form with no usable structure** (Must; the failure path of FR-161)
If a form has no entry that C-8 allows and FR-203 accepts, then InkMatter shall list the form
with its figures and say that its atoms are not drawn.
Acceptance: such a form shows the words.

#### Electromagnetism

**FR-170 How much each resists** (Must)
InkMatter shall list materials by resistivity on a scale of powers of ten, as metal, insulator
or between; a range in the source is drawn and written as a range.
Acceptance: silver shows 1.587 × 10⁻⁸ Ω·m; glass shows 10¹¹ to 10¹⁵ Ω·m.

**FR-171 Magnetic order** (Must)
InkMatter shall list magnetic materials by the temperature their order lasts to, with 20 °C
marked; it shall tell ferromagnets, ferrimagnets and antiferromagnets apart by colour and by
a drawing of their arrows.
Acceptance: iron shows 1,043 K as a ferromagnet and nickel(II) oxide 525 K as an
antiferromagnet.

**FR-172 Band gaps** (Must)
When the reader asks for band gaps, InkMatter shall open the ranking of FR-204 by band gap.
Acceptance: the same page opens from Materials and from here.

**FR-173 A magnet whose kind is not given** (Must; the failure path of FR-171)
If a source gives a temperature and no kind of order, then InkMatter shall draw its bar white
and write "kind not known".
Acceptance: such a material shows the words.

#### Extreme phases

**FR-180 Phases at high pressure or deep cold** (Must)
InkMatter shall draw the phases of ice, helium-4 with its superfluid, carbon and silica by
temperature and pressure, each from published sources of its own, with the points where three
phases meet.
Acceptance: ice shows I, II, III, V, VI, VII and VIII; helium's superfluid begins at 2.172 K
under its own vapour.

**FR-181 An edge that is only a sketch** (Must; the failure path of FR-180)
If no published equation or table gives an edge between two phases, then InkMatter shall draw
it dashed to join the points that are known and say that it is a sketch.
Acceptance: no solid line is drawn without a source.

**FR-182 Sources that disagree** (Must)
If published values of a point differ by more than their stated uncertainty, then InkMatter
shall show the range and the words "sources differ".
Acceptance: carbon's triple point shows 10.5 to 16.4 GPa and 4,100 to 5,000 K, with a dot for
each source.

#### Molecules

**FR-190 The molecules** (Must)
InkMatter shall hold at least 100 molecules in families, each shown as a small drawing with
its name and formula; hydrogen is white, carbon black, nitrogen blue, oxygen red and sulfur
yellow, with a key on the page.
Acceptance: water, glucose and caffeine are among them.

**FR-191 One molecule** (Must)
When the reader opens a molecule, InkMatter shall show its shape and its structural formula,
its molar mass, atoms, joins and their lengths and the figures its source gives.
Acceptance: caffeine shows 194.19 g/mol and 24 atoms.

**FR-192 A shape that was worked out** (Must)
InkMatter shall say beside each shape and each length taken from it that it was worked out,
never measured.
Rationale: PubChem computes these shapes with a force field.
Acceptance: inspection of the golden images.

**FR-193 No shape held** (Must; the failure path of FR-191)
If a molecule has no computed shape, then InkMatter shall show its structural formula alone
and say why.
Acceptance: such a molecule shows the words.

### 3.9 Non-functional requirements

| ID | Requirement | Measured by |
|---|---|---|
| NFR-SPEED-001 | From a tap to the frame handed to AppLoad takes at most 2 seconds on every page; the panel's own redraw is not counted | A timing run on the tablet |
| NFR-START-001 | A page shows within 5 seconds of launch | Stopwatch on the tablet |
| NFR-ACCURATE-001 | Every built-in value equals its source's, digit for digit, unit conversions aside | Making the data again with `cmd/packmatter`, which must give the same files; tests over every way a source writes a figure |
| NFR-ACCURATE-002 | Each fluid's results agree with the published check values of its equation to every digit those give | Domain tests, phase 2 |
| NFR-DIGITS-001 | No value shows more digits than its source gives | A test over every value shown |
| NFR-COLOUR-001 | Every colour drawn is one of ff0000, ff8000, ffff00, 00ff00, 00ffff, 0000ff and 8000ff, black, white or a grey | A test over the theme, as InkCosmos's |
| NFR-COLOUR-002 | Text on a colour is black or white, whichever has the higher WCAG 2 contrast | A test over the theme |
| NFR-COLOUR-003 | The screen is opened in AppLoad's content refresh mode, without which the panel shows green as grey | The shared `qtfb` test |
| NFR-COLOUR-004 | Nothing is told by colour alone: a letter or a value stands in each cell; the whole chart of nuclides, whose squares are too small for either, gives it in words after a tap | Greyscale review of the golden images |
| NFR-LEGIBLE-001 | Sentences, buttons and figures are at least 44 px; labels in cells and on charts, notes and credits may be smaller, never below 30 px | A test over the size table |
| NFR-NET-001 | Nothing is fetched except an article the reader asks for | A test counting requests |
| NFR-AWAKE-001 | The tablet is kept awake only while an article is being fetched, for at most 30 seconds after it ends | The shared `awake` tests |
| NFR-DATA-001 | Losing power during a save leaves the file as it was before or after it, never part of each | The shared atomic write's test |
| NFR-PRIV-001 | Nothing leaves the tablet but requests for articles and pictures, each naming the app, its version and its public page, with nothing about the reader | A test of the request |
| NFR-LOG-001 | Failures go to a log under `/home`, capped as the other apps' is | The shared runtime's test |

Not claimed: that it is fit for engineering, laboratory safety or medical use. It says so
in About these figures.

### 3.10 External interfaces

- Wikipedia's MediaWiki API and page HTML; Wikimedia Commons by picture name.
- AppLoad's qtfb protocol through the shared module.

### 3.11 Data requirements

- **Elements:** for each of 118 the figures of FR-026 as the source writes them, each with
  its form, conditions and the revision of the page it came from.
- **Nuclides:** the IAEA's ground states with their marks for limits, estimates and
  missing values kept as they are and the date they were taken.
- **Fluids:** the coefficients of each published equation, its range and the borders of its
  solid.
- **Materials:** the figures of each as its source writes them, with their conditions, their
  words and the places of the atoms in its cell.
- **Superconductors:** 111 with their family, pressure and standing; the reports of the NIMS
  datasheet by year.
- **Spectra:** the lines of 76 elements with their brightness where the source gives it.
- **Crystals:** nine compositions in 26 forms, 24 of them with the places of their atoms.
- **Electromagnetism:** 110 resistivities and 43 magnetic materials.
- **Extreme phases:** the equations and points of ice, helium-4, carbon and silica, each with
  its source.
- **Molecules:** 170 in 13 families, with the places and joins of their atoms.
- **State kept on the tablet:** the bookmarks, the notes, the pens as last left and
  articles. They stay until the reader deletes them; there is no storage limit.

## 4. Other requirements

### 4.1 Legal

The app's own code is GPL-3.0. Each source keeps its own terms, which NOTICE.md sets
out:

| Source | Terms as read on 2026-12-26 |
|---|---|
| IAEA LiveChart | Copying for commercial and non-commercial products allowed with acknowledgement of the IAEA |
| Wikipedia | CC BY-SA 4.0; pictures carry their own licences |
| CoolProp's fluid files | MIT |
| Crystallography Open Database | Each file by its own notice: only those placed in the public domain by their contributors are used, with nothing narrower beside it |
| NIMS SuperCon Datasheet | CC BY 4.0 |
| NBS Monographs 3 and 145, Technical Note 631 and the two papers of the gases' lines | Works of the United States government, with no copyright there |
| PubChem's shapes and drawings | Computed by the National Library of Medicine, in the public domain; it asks to be acknowledged and says that those who sent it records may claim rights in them |
| Published equations and points of a phase boundary | The equation or figure is used with its paper named; no text or drawing is copied |
| IAPWS's releases | May be published in whole or in part with acknowledgement of the association |

InkMatter is not connected with any of them and uses no emblem of theirs.

### 4.2 Localisation

English only, with IUPAC's spellings of the elements: aluminium, caesium, sulfur. Find
accepts "aluminum", "cesium" and "sulphur" as well.

### 4.3 Risk

A personal reader; FMEA is disproportionate. The main risk is a figure that is wrong
while looking exact, above all one lifted out of its conditions. Values are compared with
their source by a test, every page says what kind of figure it shows and nothing is
guessed past a source's end.

## Appendix A: Where this differs from the original plan

| Plan | Here | Why |
|---|---|---|
| Four subjects in the first release | Two; the next two in 1.1.0 | The fluid work is the riskiest and need not hold up the rest |
| PubChem for the elements | Wikipedia's data boxes | PubChem's element pages include IUPAC's contribution under CC BY-NC-ND, which cannot go in a GPL app sold commercially as well |
| CIAAW's tables | The same ranges as Wikipedia gives them | No terms of reuse were found on CIAAW's tables |
| NIST WebBook and Atomic Spectra Database | Neither | Copyright of the United States with all rights reserved |
| Ready-made tables of fluid properties | The published equations, solved in Go | No C++ tool to run and no error from reading between points |
| Data packs, downloaded apart | Built into the app | As InkCosmos: the tablet has the space |
| Original articles | Wikipedia's own sentences and articles | No text written by AI |
| NIST's superconductor and spectra data | NIMS's datasheet and NBS Monograph 145 | NIST's databases reserve their rights |
| Restrained colours | Pure colours on white | Muted shades read as grey on this panel |
| No notes | Notes by hand in 1.1.0 | The user asked for them |

## Appendix B: Open questions

None.

## Appendix C: Traceability

The test that fails when the requirement breaks. Paths are under `internal` unless they
start with `cmd` or `tests`; the golden images are those of `cmd/screenshot`:
`TestTheScreensMatchTheirGoldens`.

| Requirement | Test |
|---|---|
| FR-001 | `application`: `TestTheSubjects`; `ui/layout`: `TestThePartsOfEachScreenStayApart` |
| FR-002, FR-003 | `application`: `TestTheFrame`; the golden images |
| FR-004 | `application`: `TestAboutTheseFigures`; `ui/app`: `TestTheMenu` |
| FR-005 | `application`: `TestAnElement` |
| FR-006 | `application`: `TestBookmarks`; `ui/app`: `TestBookmarks` |
| FR-007 | `application`: `TestABookmarkThatCannotBeSaved`; `ui/app`: `TestBookmarks` |
| FR-008 | `ui/app`: `TestTurning`, `TestReading` |
| FR-009 | `application`: `TestOpensOnTheFrontPage`, `TestAStateThatCannotBeUsed`; `ui/app`: `TestBookmarks` |
| FR-010 | `ui/app`: `TestTheMenu`, `TestBookmarks` |
| FR-011 | `infrastructure/packed`: `TestTheWordsBuiltIn`; `infrastructure/sources`: `TestSentencesAreHeldToTheirArticles` |
| FR-012 | `ui/app`: `TestReading`, `TestAnArticleThatComesLate` |
| FR-013 | `ui/app`: `TestAnArticleThatCannotBeHad` |
| FR-014, FR-015 | `application`: `TestFind`; `ui/app`: `TestFinding` |
| FR-020 | `domain/elements`: `TestEveryElementHasItsCell`, `TestGroupsAndBlocks` |
| FR-021 | `domain/elements`: `TestTheFamilies`; `ui/theme`: `TestOnlyPureHuesAndGreys` |
| FR-022, FR-024 | `domain/elements`: `TestAPropertyIsSpreadOverSevenBands`; `application`: `TestTheTable` |
| FR-023 | `application`: `TestTheTable`; `ui/layout`: `TestThePartsOfEachScreenStayApart` |
| FR-025 | `application`: `TestChoosing`; `ui/app`: `TestTheElements`; the golden images |
| FR-026, FR-027 | `application`: `TestAnElement`; `ui/app`: `TestTheElements` |
| FR-028, FR-031 | `infrastructure/sources`: `TestAFigureAsItIsWritten`, `TestTheElementsAreMade`; `application`: `TestAnElement` |
| FR-029 | `domain/elements`: `TestShellsAreCounted`; `infrastructure/packed`: `TestTheShellsAddUp` |
| FR-030 | `application`: `TestTwoElements`; `ui/app`: `TestComparing` |
| FR-039 | `application`: `TestTowersAndChart`; `ui/app`: `TestTheTowers`; the golden images |
| FR-040 | `infrastructure/packed`: `TestTheChartBuiltIn`; `application`: `TestTowersAndChart` |
| FR-041, FR-042 | `application`: `TestTheRegion`, `TestTheRingStaysInTheRegion`, `TestASquareSaysAHalfLifeShortly`; `ui/app`: `TestTheNuclides` |
| FR-043 | `domain/nuclides`: `TestADecayLeavesWhatItShould`; `application`: `TestANuclide` |
| FR-044, FR-045 | `domain/nuclides`: `TestAHalfLifeHasItsBand`; `infrastructure/packed`: `TestTheChartBuiltIn`; `application`: `TestEveryHalfLifeSaysWhatItsSourceDoes`; `infrastructure/sources`: `TestTheNuclidesAreRead` |
| FR-046, FR-047 | `domain/nuclides`: `TestAQuarterIsLeftAfterTwoHalfLives`, `TestOnlyAKnownHalfLifeHasACurve`; `application`: `TestHowMuchIsLeft` |
| FR-048 | the golden images |
| FR-049 | `domain/nuclides`: `TestAnElementIsShownByItsLongestLived`; `ui/app`: `TestComparing` |
| FR-050 | `application`: `TestOneTower`; `ui/layout`: `TestATowerStandsInItsPlace`, `TestASlabIsTappedWhereItIsDrawn`; `ui/app`: `TestOneTower`; `tests/fit`: `TestEveryTowerFits` |
| FR-060 | `domain/fluids`: `TestBoilingAgreesWithThePapers`, `TestTheSolidsBorders`; `application`: `TestTheDiagrams`, `TestThePhasesAreNamedWhereTheyAre` |
| FR-061 | `domain/fluids`: `TestWaterAgreesWithItsCheckValues`, `TestAStateByTemperatureAndPressure`; `application`: `TestOneSubstance` |
| FR-062, FR-063 | `domain/fluids`: `TestTheThirdIsWorkedOut`, `TestTwoPhasesStandTogether`; `application`: `TestTwoTellTheThird`, `TestTyping`, `TestWhatIsWorkedOut`; `ui/app`: `TestThePhases`, `TestAQuantityAskedFor` |
| FR-064 | `application`: `TestOnTheBoilingLine` |
| FR-065 | `domain/fluids`: `TestOutsideTheRange`; `application`: `TestWhyThereAreNoFigures`, `TestAStateThatCannotBe`, `TestTooNearTheCriticalPoint` |
| FR-066 | `domain/fluids`: `TestHeating`, `TestSqueezing`; `application`: `TestAPathAtOnePressure`, `TestAPathAtOneTemperature`, `TestEveryPath`; `ui/app`: `TestThePaths` |
| FR-080, FR-081 | `application`: `TestTheFamilies`, `TestOneMaterial`; `infrastructure/sources`: `TestAMaterialIsHeldToItsSource`; `ui/app`: `TestTheMaterials` |
| FR-082 | `application`: `TestTwoMaterials` |
| FR-083 | `domain/materials`: `TestTheStructures`, `TestTheCrystalsReadFromFiles`; `infrastructure/sources`: `TestACrystalIsRead`; the golden images |
| FR-100 | `application`: `TestNotes`, `TestSeveralPagesOfNotes`, `TestThePenIsKept`; `ui/app`: `TestTheNotes` |
| FR-103 | `application`: `TestNotes`; `ui/app`: `TestTheNotes` |
| FR-101 | WildFolio's own gate over the shared notebook |
| FR-102 | the shared `ui/writing`: `TestInkThatCannotBeSaved` |
| FR-120, FR-121 | `application`: `TestTheSuperconductorsByTemperature`; `infrastructure/packed`: `TestHowManySuperconductorsAreBuiltIn`; `infrastructure/sources`: `TestAClaimWithdrawnIsKeptApart` |
| FR-122, FR-123 | `application`: `TestTheSuperconductorsByYear`; `domain/superconductors`: `TestTheAtlas` |
| FR-124, FR-125 | `application`: `TestNiobiumTin`, `TestWhatIsNotKnownOfASuperconductor`; `tests/fit`: `TestEverySuperconductorFits` |
| FR-140 | `domain/spectra`: `TestTheHueOfAWavelength`, `TestHydrogenIsWorkedOut`; `application`: `TestTheListOfSpectra`; `tests/fit`: `TestTheListOfSpectraFits` |
| FR-141 | `application`: `TestOneSpectrum`, `TestEveryLine`; `tests/fit`: `TestEverySpectrumFits` |
| FR-142 | `infrastructure/sources`: `TestNoLineNotConfirmedIsPacked`; `application`: `TestSpectraWithLessTold` |
| FR-143, FR-144 | `domain/spectra`: `TestMatchingAWavelength`; `application`: `TestMatchingALine`; `ui/app`: `TestMatchingALine` |
| FR-160 | `application`: `TestOneRecipeSeveralCrystals`, `TestFormsSideBySide`; `ui/app`: `TestTheCrystals` |
| FR-161 | `application`: `TestAFormNamesItsEntry`; `infrastructure/sources`: `TestAFormIsHeldToItsSources` |
| FR-162 | `application`: `TestAFormThatIsNotDrawn`; `infrastructure/sources`: `TestAFormWithNoFile` |
| FR-170 | `domain/electromagnetism`: `TestSorts`; `application`: `TestTheConductors` |
| FR-171, FR-173 | `application`: `TestTheMagnets`; `infrastructure/sources`: `TestHowLongAnOrderLasts` |
| FR-172 | `application`: `TestTheBandGaps` |
| FR-180 | `domain/extremes`: `TestTheEquationsAgreeWithTheirSources`, `TestWhichPhaseStandsWhere`; `application`: `TestTheExtremeFigures` |
| FR-181 | `domain/extremes`: `TestEverySolidEdgeHasASource`; `application`: `TestTheLinesOfAnExtreme` |
| FR-182 | `domain/extremes`: `TestWhereSourcesDiffer`; `application`: `TestTheDotsOfAnExtreme` |
| FR-190 | `application`: `TestTheMolecules`; `domain/molecules`: `TestTheFamilies`; `tests/fit`: `TestTheMoleculeListsFit` |
| FR-191, FR-192 | `application`: `TestOneMolecule`; `domain/molecules`: `TestTheLengths`, `TestAShapeIsOnlyTurned`, `TestTheStructuralFormula`; the golden images |
| FR-193 | `application`: `TestAMoleculeWithNoShape` |
| FR-200 | `application`: `TestEveryFigureOfAnElement`; `infrastructure/sources`: `TestABoxIsRead` |
| FR-201 | `infrastructure/packed`: `TestHowManyAreBuiltIn`; `application`: `TestTheFamilies`; `tests/fit`: `TestTheFamiliesFit` |
| FR-202 | `application`: `TestEveryFigureOfAMaterial`; `ui/app`: `TestTheFiguresOfTheMaterials` |
| FR-203 | `infrastructure/sources`: `TestACellIsHeldToItsDensity`; `application`: `TestTwoThatAreNotDrawn` |
| FR-204 | `application`: `TestRankedByAFigure` |
| FR-205 | `application`: `TestTheNucleus`; `domain/nuclides`: `TestWhatADecayLetsGo`; `tests/fit`: `TestEveryNucleusFits` |
| FR-206, FR-207 | `domain/nuclides`: `TestAChain`; `application`: `TestWhatANuclideBecomes`, `TestWhyAChainStops`, `TestEveryNuclideHasItsPages` |
| FR-208 | `infrastructure/packed`: `TestHowManyAreBuiltIn`; `domain/fluids`: `TestEverySubstanceAgreesWithItsReferenceValues`, `TestEveryBoilingLineRises`; `application`: `TestTheSubstancesAreListed`, `TestABorderThatIsNotHeld` |
| FR-209 | `domain/fluids`: `TestWaterAtARoomsTemperature`, `TestEverySubstanceAgreesWithItsReferenceValues`; `application`: `TestEveryFigureOfASubstance`; `infrastructure/sources`: `TestAnEquationOfFlow` |
| NFR-SPEED-001 | `tests/speed`: `BenchmarkPages`, run on the tablet: 0.05 to 1.61 seconds. The slowest is the towers together: 0.35 seconds with the processor at full speed, up to 1.61 when it runs slowly to save power |
| NFR-START-001 | `tests/speed`: `BenchmarkLoad`, run on the tablet: 0.91 seconds to read the data, 0.20 to draw the first page |
| NFR-ACCURATE-001 | making the data again; `infrastructure/sources`: `TestAFigureAsItIsWritten` |
| NFR-ACCURATE-002 | `domain/fluids`: `TestEverySubstanceAgreesWithItsReferenceValues`, `TestWaterAgreesWithItsCheckValues`, `TestBoilingAgreesWithThePapers` |
| NFR-DIGITS-001 | `domain/figures`: `TestANumberKeepsItsDigits`; `domain/elements`: `TestACellsFigureIsShort` |
| NFR-COLOUR-001 | `ui/theme`: `TestOnlyPureHuesAndGreys`; `tests/structural`: `TestTheTreeKeepsEveryInvariant` |
| NFR-COLOUR-002 to NFR-COLOUR-004 | the shared `ui/theme` and `qtfb` tests; the golden images |
| NFR-LEGIBLE-001 | `ui/layout`: `TestTheSizesOfTheWords`; `tests/fit` |
| NFR-NET-001 | `ui/app`: `TestReading` |
| NFR-PRIV-001 | `TestTheAppNamesItselfAndItsPage`, at the root |
| NFR-AWAKE-001, NFR-DATA-001, NFR-LOG-001 | the shared `awake`, `statefile` and `launch` tests |
