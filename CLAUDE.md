# Software factory — start here

A delivery process for one-task Claude sessions and the engine that says, from what a repository already holds, what each work item needs next. This repository develops itself through that process (D-004).

**Everything a session needs is in this repository, not in chat history.** What a session learns goes into these files before it ends (docs/process.md §8).

A session run by the factory reads what its brief names under `## Read first` (D-027); a person, or a session with no brief, reads in this order:

1. [`docs/process.md`](docs/process.md): how we work: items, criteria named by tests, branches, decisions, steps.
2. `make roadmap`: every item with its derived state and next step (reads `origin/main`, so fetch first).
3. [`docs/vision.md`](docs/vision.md): the problem, who it is for, scope, measures, milestones.
4. [`docs/design.md`](docs/design.md): the design and why: the state graph, what the engine will not do, judges, models, lineage. [`docs/architecture/`](docs/architecture/README.md): the code in 4+1 views (logical, process, development, physical, scenarios); a plan session reads the scenarios and the view the change lives in and names, in the plan's `## Read first`, the sections later steps need; every other session reads what its brief names.
5. [`docs/decisions/`](docs/decisions/): every call made, one file each, append-only. [`docs/landscape.md`](docs/landscape.md): what other agentic SDLCs do and what was taken or rejected.
6. [`docs/gotchas.md`](docs/gotchas.md): traps already found.

Rules that bite:

- **Edit `steps/*.md`, never `skills/*/SKILL.md`.** Then `go test ./steps -update`. `make check` fails on drift.
- **The engine reads git, not your checkout.** Items and the adapter are read from `origin/main` and from pushed branches. Commit and push before expecting `factory status` to change.
- **How to build is decided from `docs/architecture/`.** The plan reads the views and names the sections the build needs; a plan names the invariants it keeps and the extension point it uses, from the view's "For the next milestones"; breaking one is a decision first. A change to a package, state, step, field, runtime flow or deployment piece updates its view in the same commit; `make check` fails when a view stops naming the code (D-008).
- **The engine adds no checks, gates or fences and never grades.** A rule it seems to need goes into a repository's tests, or into a judge's rubric (D-001, D-005). Judges are sessions whose verdict is a file; the engine only reads it.
- **Decide, record, go on.** A call the owner has not made is the agent's choice: write it as a `proposed` decision and continue. Stop for the owner only for the cases D-005 lists.
- **Work in your own worktree** (`../software-factory-worktrees/<ID>`), branch `<type>/<ID>-<slug>` from the latest `origin/main`, commits `type(scope): description` naming the item.
- **The factory merges green work** (`merge: self`, D-054 §6, D-071): the ship step merges its pull request once the gate is green on the base's tip and the owner judge has judged its proposed decisions. Open it green, with the evidence table.

Commands: `make build` (`bin/factory`), `make test-fast` (the loop while working: every package but `cmd/factory`'s six command-test packages), `make test` (under `nice -n 10`, `-p` and `-parallel` from `TEST_P` and `TEST_PARALLEL`; set `TEST_P=8 TEST_PARALLEL=8` on an idle machine, D-183), `make test-times` (each package's elapsed seconds, slowest first, and the wall clock; for timing a try, D-152), `make fuzz T=<duration>` (every fuzz target fuzzed for that long, one after another; not in the gate, D-226), `make lint`, `make check` (lint with staticcheck, test, `-race` on `internal/runner` and `internal/state`, build; run it before pushing), `make stage` (with `FACTORY_STAGE` an empty directory and `FACTORY_SEED` a seed of process.md's Seeds: the built binary and a seeded bare origin and clone, for a study's walk, D-147), `make product-data` (that clone's status, its origin's branches and its run log), `make skills` (regenerate from steps), `make roadmap`, `make next-id P=T|BUG|D`, `make bench B=<name> [ARM=…]` (a pinned benchmark, outside the checkout; `B=replay` re-runs merged items of this repository, D-223; a real one spends money). The engine on this repository: `bin/factory status`, `bin/factory next`, `bin/factory brief <ID>`, `bin/factory step <ID>`, `bin/factory file "<sentence>"` (files an item, D-035), `bin/factory retro` (a retrospective of the run log and the outcomes, D-050), `bin/factory journeys` (the product's journeys and the walks a study would run, D-141), `bin/factory decisions [--since YYYY-MM-DD]` (the decisions the owner judge judged in your place, newest first, D-170); its tools `bin/factory claim <ID>`, `bin/factory new item|plan|decision <ID>`, `bin/factory next-id <PREFIX>`, `bin/factory done <ID>`, and `bin/factory gate --base` (the gate at `origin/main`'s tip, posting `factory/gate` there; D-045).
