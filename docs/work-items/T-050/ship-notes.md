## Not checked

- Nit: `internal/outcome/observed.go`: `ObservedRows` reads which judges were observed from the adapter at each merge, but where the verdict lives (`items_dir`) and what counts as work (`bookkeeping`) from today's adapter, so a repository that moved `items_dir` since an older merge counts that merge for no judge. Left: no repository here has moved `items_dir`, and the T-049 VERIFIED table it sits beside reads the same way (D-125 §3).
- Nit: AC-3's brief half is tested through `brief.Build` for the ship's and the build's step (`--step build`) on a `verified` item, not on a `commented` item with a review thread as the plan suggested; the threads part never reads a verdict, so the build's brief text is the same either way.
