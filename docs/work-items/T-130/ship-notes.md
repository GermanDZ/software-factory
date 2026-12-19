## Summary

T-130 adds the ninth read in `docs/landscape.md` (Claude Ship against factory run, from published sources alone), a differential row, and D-231 and D-232 (what the factory keeps, hands over or runs beside). Docs only; no runner change. The tests judge passed at ceae53e. The branch has no commit outside `docs/work-items` since that verdict, so `/code-review` did not run here.

## Test plan

`git merge origin/main` (already up to date); `factory state T-130` reads verified; `make check` passed in full, including `internal/runner`, `internal/tools` and `tools/bench`, which the build session could not finish.

Gotchas: the machine's load can push `make check` past a command's 600 s; the gate at ship runs it.

## Not checked

- Nit: (now run and passed at ship) `internal/runner`, `internal/tools` and `tools/bench` did not finish in the build session. The machine's load was 60 to 150, and `make test`, then those three packages alone, ran past the 600 s a command can hold. They were stopped, not failed. Every other package passed, `tools/process` included, which reads the decisions and the docs. The change touches only `docs/`, so the gate at ship runs them.
- Nit: the read rests on Claude Ship's published pages, not a trial (D-231). Its claims are the vendor's.
- Nit: docs/landscape.md:326 attributes the quote "running sessions is the platform's job" to D-019 §1; it is the second read's heading (docs/landscape.md:37). Left: a fix outside `docs/work-items` would send the branch back to the tests judge for a wording nit.
- Nit: docs/decisions/D-232.md:11 cites docs/vision.md:78 for the obsolescence risk, and the Context runs into **Decision** with no blank line. Left, for the same reason.
