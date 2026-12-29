# Decisions and trade-offs

The deliberate choices InkMatter rests on: what was chosen, what it costs and why. The detail is in
[ARCHITECTURE.md](ARCHITECTURE.md). What every reMarkablePro app shares is recorded once, in
reMarkablePro-common's
[DECISIONS-TRADEOFFS.md](https://github.com/oernster/reMarkablePro-common/blob/main/DECISIONS-TRADEOFFS.md).

## What it is

**A handbook to explore, not a data sheet to work from.** Ten subjects lead from an element to its
nuclides, from a substance to its phases and from a material to its atoms. It says itself that it is
not fit for engineering, laboratory safety or medical use, however exact its figures look.

**No instructions and no dose.** It never says how to prepare a chemical or process a material; it
works out no activity, dose, enrichment or reactor figure. Someone who came for those leaves without
them.

**Pure things in their ordinary state.** Mixtures, reactions, ionised gases and nuclei in states of
higher energy are left out. Each page can say plainly what its figures hold for; how two things act
on each other is beyond it.

**The data is built in, not downloaded.** Everything but the articles is there with no network.
Newer figures come only with a new version of the app.

## Figures

**A word for the kind of figure on every page**, such as measured, evaluated, worked out, estimated
or schematic. A measurement and an estimate look alike in print. The word takes room at the head of
every page.

**Each figure keeps the digits its source wrote.** 12.0 and 12 are not the same measurement. Figures
have to be kept as text beside their numbers, so every sum and unit has more to look after.

**"Not known" rather than a value from the neighbours.** A guess would look as exact as the rest.
Tables have holes in them, most of all among the heaviest elements; the page counts them.

**Wikipedia's data boxes at recorded revisions, not PubChem or NIST.** Part of PubChem's pages on the
elements may not be used commercially, no terms were found for the tables of standard weights and
NIST keeps its rights. The figures come at second hand; the recorded revision lets anyone check
them.

## Elements and nuclides

**Bands with equal numbers of elements in each**, not bands of equal width. One or two extreme values
would otherwise put nearly every element in one colour. Two elements in one band can lie far apart,
so the value stands in the cell.

**Nuclides open on towers standing on the periodic table.** An element's nuclides are found where the
element is. The flat chart that physicists know is a button away.

**A bare limit is coloured as not known.** Where all that is known is that a half-life is longer than
some tiny time, the source does not say that it is short. The limit is written beside it, so grey
stands for two things.

**A decay is followed down its likeliest way only.** The steps fit a page and end at a stable nuclide
where the source allows it. Rarer ways are named as left out and not followed.

## Phases

**The published equations are solved on the tablet** rather than read from ready-made tables. Any
state in range can be asked for, with no error from reading between points. The solving had to be
written here and checked against each equation's own published values; a long path is slow at first,
so it is kept while the app runs.

**The coefficients come from CoolProp.** Its licence allows it; the papers are named on each page. A
fault in one of its files has to be found here, as one was in water's melting line.

**Outside an equation's range there is no figure.** What was set stays on the page with the range that
is held. Near the critical point the app says it is too near to tell instead of showing what the
solver last reached.

**The solid has a border and no figures.** The equations are of the liquid and the gas. Where no
border is held, the diagram is grey and says so. Hydrogen's is left out since the one found misses
the triple point.

**Two of three are set; the third is worked out.** No one can enter a state that contradicts itself.
To change the third, the reader changes one of the others.

## Materials and crystals

**Atoms are drawn only where the structure was checked** against the formula and the density. A
source can name several forms of one material, so a structure read by machine can be the wrong one.
More than half of the materials have no drawing and say why.

**Balls of one size.** The drawing shows where the atoms are, not how large they are; the page says
so. Crystals of large and small atoms look more alike than they are.

**Unlike figures are not compared.** A sheet one atom thick is measured by its area and a solid by its
volume, so the page says why it sets no figures side by side. That is a gap where graphene and
diamond would be the obvious pair.

**Crystal files only where they are in the public domain by their own notice.** Whatever is drawn may
be passed on and each page names the authors. A few forms have no such file and are listed without a
drawing.

## Light, cold and pressure

**A report nobody upheld is left out of the drawing.** The table of superconductors does not mark
withdrawn reports, so anything above the highest demonstrated for its family is not drawn. A true
record not yet confirmed would be missing too; the page counts what it left out.

**A retracted claim is shown and crossed out**, not removed. The reader who has heard of it learns
what became of it. It takes a place on the chart beside results that stand.

**Spectra from the scanned tables of a national laboratory.** They are free to pass on where the
modern database is not. A line is held only when it was confirmed a second way, so some real lines
are missing and the page says that too.

**Brightness is the width of a line; its colour is the nearest pure one.** The screen has no dim red
to offer. Close shades of one colour look the same, so the wavelength is written out.

**An edge no source gives is dashed.** Without it the phases under great pressure would have no shape.
The reader has to learn that a dashed line is a sketch and a solid one is not.

**A molecule's shape is worked out, not measured.** PubChem's computers found each one and every page
says so. Shape, joins and lengths can be drawn for nearly all of them; a real molecule bends into
other shapes. The few with none held show their formula alone.

## Words and notes

**Wikipedia's sentences, unchanged, rather than text written for the app.** Each can be checked
against its article at a recorded revision. They were not written to fit together, so the tone varies
from page to page.

**A note belongs to a thing, not to a page.** What is written about water is there whatever state it
is set to. A note cannot be tied to one state or one chart; pages about many things have no Notes
button.

**A tile opens its subject at the start**, not where it was left. The way in is always the same. Going
back to a page takes a bookmark or a search.
