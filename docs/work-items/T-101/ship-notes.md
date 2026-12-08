# T-101 ship notes

## Summary

`factory journeys` with no `product:` now says how to declare one, that `factory study-design` writes personas and journeys onto `docs/study-design-<date>`, and what that session runs at and is capped at; `study-design --help` says the same without reading an adapter. The tests judge passed at da923fe, and no commit outside `docs/work-items` has landed since, so `/code-review` did not run. The base was already merged (up to date).

Test plan: `make check`.

Gotchas: `--help` stays adapter-free, so it names where the model and cap come from, not their values.

## Not checked

- Nit: with `--config <file>` the declare line still names `.claude/factory.yml` on the base, not the file read; AC-1 asks for the adapter's path `.claude/factory.yml`, and `journeysCmd` does not know whether `--config` was given. Left as is.
- Nit: the model, effort and cap `journeys` names come from the local `origin/main`, while `factory study-design` fetches first; an override merged but not fetched reads stale. `--fetch` makes them current. Left as is: every read-only command reads the last fetch (D-010).
