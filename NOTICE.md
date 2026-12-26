# What each licence covers

InkMatter's own code is © Oliver Ernster, under the GNU General Public License,
version 3: see [LICENSE](LICENSE). The data and words built into it are separate
works by other people. They keep their own terms; the GPL does not replace them.
None of their authors endorses InkMatter.

## Elements

`internal/infrastructure/packed/data/elements.json` is made from Wikipedia's data box
for each element and its tables of electron affinities and oxidation states, under [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).

- **By:** Wikipedia's contributors. `cmd/packmatter/pages.json` names each page with
  the number of the revision used; the page's history names who wrote it.
- **Changed here:** only the figures shown are kept. Densities are turned to kg/m³.
  Where a page gives several forms of an element, each figure names its form.

You may use the file under CC BY-SA 4.0 alone, without the GPL.

## Nuclides

`internal/infrastructure/packed/data/nuclides.bin` is made from the ground states table
of the [LiveChart of Nuclides](https://www-nds.iaea.org/relnsd/vcharthtml/VChartHTML.html)
of the International Atomic Energy Agency, taken on 26 December 2026. Its figures may be
copied for commercial and non-commercial products with this acknowledgement.

- **By:** the Nuclear Data Section of the International Atomic Energy Agency.
- **Changed here:** only the figures shown are kept, written shorter.

InkMatter is not connected with the Agency and uses no emblem of its.

## Phases

`internal/infrastructure/packed/data/fluids.json` is made from the files of 24 fluids in
[CoolProp](https://github.com/CoolProp/CoolProp), release 8.1.0, which is
© 2012-2018 Ian H. Bell and other CoolProp developers, under
[the MIT licence](internal/infrastructure/packed/LICENSE-CoolProp.txt).

- **The equations are by** the authors the file names beside each substance; the app names
  them on its pages.
- **Changed here:** only what the app works with is kept. The equations of viscosity and
  conduction that CoolProp has in its program rather than its files are written out in
  `cmd/packmatter/flows.json`, under the same licence.

`internal/domain/fluids/testdata/coolprop.json` holds figures CoolProp 8.1.0 worked out,
for the tests to compare with.

The borders of ice are those of the International Association for the Properties of Water and
Steam, IAPWS R14-08(2011), which may be published in whole or in part with this
acknowledgement.

## Materials

`internal/infrastructure/packed/data/materials.json` holds figures and whole sentences of
Wikipedia's articles and data boxes, under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).

- **By:** Wikipedia's contributors. `cmd/packmatter/materials.json` and
  `cmd/packmatter/boxed.json` name each page with the number of the revision used.
- **Changed here:** only the figures shown are kept; units may differ by a power of ten.

You may use the file under CC BY-SA 4.0 alone, without the GPL.

The structures of three materials in it are from the
[Crystallography Open Database](https://www.crystallography.net/cod/), whose files for them
were placed in the public domain by their contributors:

| Material | Entry | Authors |
|---|---|---|
| Gallium nitride | [1010168](https://www.crystallography.net/cod/1010168.html) | Juza and Hahn, 1938 |
| Quartz | [1011097](https://www.crystallography.net/cod/1011097.html) | Wei, 1935 |
| Ice | [1538173](https://www.crystallography.net/cod/1538173.html) | Goto, Hondoh and Mae, 1990 |

## Superconductors

`internal/infrastructure/packed/data/superconductors.json` is made from two sources.

- **The reports:** [SuperCon Datasheet, version 240322](https://doi.org/10.48505/nims.4487), by the
  National Institute for Materials Science (NIMS), Japan, under
  [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). Changed here: only the year, the
  temperature, the field and the family worked out from the formula are kept.
- **The list and the words:** Wikipedia's articles, under [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).
  `cmd/packmatter/superconductors.json` names each with its revision.

## Spectra

`internal/infrastructure/packed/data/spectra.bin` is made from tables of the United States National
Bureau of Standards, works of the United States government with no copyright there:

- Meggers, Corliss and Scribner, [NBS Monograph 145](https://nvlpubs.nist.gov/nistpubs/Legacy/MONO/nbsmonograph145p1.pdf), 1975;
- Martin, [the spectrum of helium](https://nvlpubs.nist.gov/nistpubs/jres/64A/jresv64An1p19_A1b.pdf), 1960;
- Meggers and Humphreys, [neon, argon, krypton and xenon](https://nvlpubs.nist.gov/nistpubs/jres/13/jresv13n3p293_A2b.pdf), 1934;
- [NBS Monograph 3](https://nvlpubs.nist.gov/nistpubs/Legacy/MONO/nbsmonograph3v1.pdf), 1960, for the refraction of air.

The scans were read by machine; a line not confirmed a second way is left out. The words, the
letters of the Sun's lines and the constants are Wikipedia's, under [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).

## Crystals

`internal/infrastructure/packed/data/crystals.json` holds figures and sentences of Wikipedia, under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/), with places of atoms from files of
the Crystallography Open Database that their contributors placed in the public domain. The app
names the entry and its authors on each form's page; `cmd/packmatter/crystals.json` lists them.

## Electromagnetism

`internal/infrastructure/packed/data/electromagnetism.json` holds figures of Wikipedia's articles,
under [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).
`cmd/packmatter/electromagnetism.json` names each with its revision.

## Extreme phases

`internal/infrastructure/packed/data/extremes.json` holds published equations and figures, each with
the name of its source; no text or drawing of the papers is copied. Ice's melting is IAPWS
R14-08(2011), as above. Helium's lines are McCarty's, NBS Technical Note 631, 1972, a work of the
United States government. A figure of carbon's melting is from
[arXiv 2503.02069](https://arxiv.org/abs/2503.02069), under
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). The words are Wikipedia's, under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/). `cmd/packmatter/extremes.json` names every source.

## Molecules

`internal/infrastructure/packed/data/molecules.json` holds shapes and drawings worked out by
[PubChem](https://pubchem.ncbi.nlm.nih.gov), of the National Library of Medicine, in the public
domain. It asks to be acknowledged; those who sent it records may claim rights in them. Changed here:
the places are rounded and turned. The figures and words are Wikipedia's, under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/); `cmd/packmatter/molecules.json` names
each article with its revision.

None of these bodies is connected with InkMatter; it uses no emblem of theirs.

## Words

`internal/infrastructure/packed/data/words.json` holds whole sentences of Wikipedia's
articles, unchanged, under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).

- **By:** Wikipedia's contributors. The file names each article with the number of the
  revision its sentences are from; the article's history names who wrote it.
- **Changed here:** nothing within a sentence; the sentences around it are left out.

You may use the file under CC BY-SA 4.0 alone, without the GPL.

## Articles

Those a reader opens are Wikipedia's, under CC BY-SA 4.0; each picture has its own
licence, shown with the article. They are fetched, not built in.

## Libraries and fonts

`golang.org/x` libraries are under the BSD 3-Clause licence. The DejaVu fonts are
under [their own](https://github.com/oernster/reMarkablePro-common/blob/main/ui/canvas/fonts/LICENSE-DejaVu.txt),
kept beside them in reMarkablePro-common. A built copy given to anybody else must
have both licences with it, as well as CoolProp's.

## Additional permission

Under section 7 of the GNU General Public License, version 3, I give this
additional permission for my own code here and in reMarkablePro-common:

> You may combine this program with the material listed above and convey the
> result, with that material under its own licence rather than under the GPL.
> The GPL still governs the program's own code.

You may leave this permission out of your own copy, as that section says.
