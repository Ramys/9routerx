## Changed

- Published competitor figures in the README, comparison wiki pages and diagram prose now come from `data/competitors.json`: a dated snapshot with the canonical repository, star count, catalog counts and the source for each number.
- OmniRoute catalog claims were refreshed from its current README (516 providers, 78 with free access, 304 free models, 22 routing strategies) instead of the older 375–380 / 1,400+ figures.

## Added

- `scripts/refresh-competitors.sh` updates star counts with `gh api` and regenerates the marked docs; the weekly `Competitor refresh` workflow opens a pull request instead of pushing to `main`.
- Comparison pages publish a visible `Last verified` date, and their TechArticle JSON-LD uses it as `dateModified`.
