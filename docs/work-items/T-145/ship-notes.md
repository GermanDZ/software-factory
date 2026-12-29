# T-145 ship notes

A replay arm can now join a feature's plan and build into one session (`benchmarks/replay/arms/joined.md`, `join: [plan, build]`, D-258), and the replay report gives held-out results, sessions, cost and seconds per case and per run. The engine and the steps are unchanged.

Review: the tests judge passed the branch at 771ee0e with no findings. origin/main was already merged, and the branch has no commit of its own outside `docs/work-items` since that verdict, so `/code-review` was not run again here.

Test plan: the tests verdict's runs (`tools/replay`, `tools/judgeeval/evalcase`, `steps`, the `tools/process` tests it names, `make smoke`); the gate is the runner's `gate` after this session.

Gotcha: a joined arm runs two binaries and two adapters in one case (`docs/gotchas.md`, "Running sessions").

## Owed checks

- AC-4 [tried]: after the merge, the owner runs `make bench B=replay ARM=joined BUDGET=250` (it spends real money) and records the result in `docs/landscape.md`'s tenth read and in a decision.

## Not checked

- Important: no real replay ran; AC-1 to AC-3 are tested with a stubbed session command, so how a real joined session behaves is unseen until AC-4's run.
