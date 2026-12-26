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
  Where a page gives several forms of an element, the first is kept and named.

You may use the file under CC BY-SA 4.0 alone, without the GPL.

## Nuclides

`internal/infrastructure/packed/data/nuclides.bin` is made from the ground states table
of the [LiveChart of Nuclides](https://www-nds.iaea.org/relnsd/vcharthtml/VChartHTML.html)
of the International Atomic Energy Agency, taken on 26 December 2026. Its figures may be
copied for commercial and non-commercial products with this acknowledgement.

- **By:** the Nuclear Data Section of the International Atomic Energy Agency.
- **Changed here:** only the figures shown are kept, written shorter.

InkMatter is not connected with the Agency and uses no emblem of its.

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
have both licences with it.

## Additional permission

Under section 7 of the GNU General Public License, version 3, I give this
additional permission for my own code here and in reMarkablePro-common:

> You may combine this program with the material listed above and convey the
> result, with that material under its own licence rather than under the GPL.
> The GPL still governs the program's own code.

You may leave this permission out of your own copy, as that section says.
