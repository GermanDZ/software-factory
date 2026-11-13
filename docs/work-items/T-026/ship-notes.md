## Summary

Adds the `sf-retro` project step and `factory retro`, which gives an opus session `factory log` and `factory log --outcomes` and succeeds only when a new file appears under `docs/retros/` on the pushed `docs/retro-<date>` branch (D-050). The tests judge passed this head's code (verdict sha 41e143d); no commit outside `docs/work-items` follows it, so `/code-review` and the acceptance reviewer were not run here. The judge had no findings.

Test plan: `factory gate T-026` (`make check` plus `make smoke`, both pass at d220197); `factory evidence T-026`.

Gotchas: `factory retro` needs `--allow-cmd factory` to file and `--allow-cmd gh` to open its pull request (written in docs/gotchas.md).

## Not checked

- A real `factory --allow-cmd gh --allow-cmd factory retro` session: it costs a real opus run (and up to five nested filings), the owner's call; the tests use a fake `claude` that writes and pushes one file and never calls `factory file`.
- `factory retro` renders the outcomes from the engine built before `runner.Retro`'s fetch, so without `--fetch` an item merged since the last fetch is missing from the outcomes in the prompt (the plan's order; `--fetch` closes it). Left as is.
- `runner.Retro` fetches even under `--offline`, as `runner.File` does; `--offline` is about GitHub, not git.
- `runner.Retro` and `runner.File` share their run-and-log shape line for line; folding them into one helper is a refactor for a later item, not done here to keep `File`'s tests untouched.
- A test run that crosses local midnight between `factory retro`'s date and the fake's `date +%F` reads stuck (written in docs/gotchas.md).
