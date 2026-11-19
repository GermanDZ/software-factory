---
judge: spec
verdict: fail
sha: 089715c1db606517e80094c8607bf9ee4f3d1fbe
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1, AC-2, AC-3 are greps, a diff listing and `make check` |
| 2 one session's worth | yes | one bullet in `docs/gotchas.md` |
| 3 scope in and out | yes | Scope names the bullet; leaves out code, an engine warning, the plugin lookup |
| 4 no open call | no | AC-1, Why: the mechanism the bullet must state does not match the code |
| 5 within the vision | yes | documentation only; no engine check (D-001) |

## Findings

- 4 no open call, AC-1 and Why: the item says `factory step`, `run` and `file` "read their step files from the checkout above the binary's `bin/`". The code has two sources. The session's skills come from the plugin directory, which `withPlugin` (`cmd/factory/main.go:473`, `pluginDir` in `cmd/factory/plugin.go`, D-014) finds in the checkout above `bin/`. The brief is rendered from the steps compiled into the binary (`steps/steps.go:23` `//go:embed *.md`, `steps.Get`). D-014's Consequences already says this. Because of that second source, pulling `main` alone does not fix a stale brief, and that is why `make build` is needed. As written, AC-1 makes the build session choose between the criterion's wording and the code, and either way the gotcha ends up describing the wrong mechanism. Smallest rewrite: in AC-1 and Why, replace "read their step files from the checkout above the binary's `bin/`" with "load the session's skills from the checkout above the binary's `bin/` (the plugin lookup, D-014) and render its brief from the steps built into the binary, neither from `origin/main`". Keep "a local `main` behind `origin/main` runs the old steps with no warning" and the line "pull `main` and run `make build`". Optionally add that pulling without rebuilding leaves the brief stale while the skills are new.
