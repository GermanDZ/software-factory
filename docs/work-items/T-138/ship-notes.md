# T-138 ship notes

## Not checked

- Nit: `internal/tools/verdict.go` (`RenderVerdict`) still joins a finding's whitespace, so a `ran:` command with two spaces in a quoted argument reaches the build changed. Left by instruction, not code: the item's scope keeps the tools and the engine unchanged, and `steps/judge-tests.md` now tells the judge to write the command with single spaces; the build drops no finding whose command does not print what it quotes (D-227 §1).
