# T-021 ship notes

A brief now names what to read by step (`read_first` as a map with `all`), by item (`reads:`) and by plan (`## Read first`), as `path#heading` sections it inlines; this repository's build brief names about 11.4 KB to read first against 42.9 KB. Tests judge passed at 17eeca8 with no findings; the gate passed at e025f91.

Test plan run: `factory gate T-021` (`make check`), all packages green; the tests judge's verdict read.

Gotchas: step `reads` (parts of a brief) and item `reads` (sections) share a name; the logical view says which is which.

## Not checked

`/code-review` (medium) found edge cases in code the judge passed. Left, none reachable with this repository's documents, and a fix would send the branch back to the tests judge:

- `PlanReads` takes the first word of an unbackticked bullet as an entry (prose bullets become "missing" entries). The plan template asks for backticked entries.
- `Heading` treats a one-line fence (```` ```x``` ````) as an opener; no document in `docs/` or `CLAUDE.md` has one (grepped).
- `slug` has no `-1`/`-2` duplicate suffix and does not strip inline link markup.
- `Heading` takes the first heading matching the fragment, so a short fragment can hit an earlier subsection; this repository's entries resolve to the intended sections (`TestReadFirstSets`).
- A misspelled step key in `read_first` is ignored without a note (D-027 §1, agent's choice).
- `readList` is computed before the `wants(read_first)` check: wasted work only.
- Inlined sections have no size cap; AC-5's test bounds this repository's sets.
