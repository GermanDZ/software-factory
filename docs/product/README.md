# The product directory

This repository's product, for studies (D-140, D-141, D-147): the adapter's `product: {dir: docs/product}`.

- `personas/<slug>.md`: who uses the factory, from the vision's stakeholders.
- `journeys/J-<n>.md`: one task in a persona's words, with the expectations written before any walk, and the seed it walks (process.md, [Seeds](../process.md#seeds)).
- `studies/<date>/`: a study's walks, the product's data after each, and its report.

`factory study-design` writes the personas and journeys on a branch the owner merges; `factory study` walks them at a release, staged by `make stage` and read by `make product-data`. This README is neither a persona nor a journey: `factory journeys` reads only the two directories.
