# T-058 ship notes

Summary: the base merged cleanly (nothing new; the fetch was offline). No commit outside `docs/work-items` since the tests verdict's sha (0742e87), so `/code-review` and the reviewer did not run. `make check` is green. Test plan: `make check`.

Gotchas: a worktree that exists is never filled again; to refill, remove it (after saving its work) and run the step again.

- T-057 should carry `depends_on: [T-058]` for its AC-16 (T-058's Notes); that is an edit on T-057's own branch, left to T-057's session.

## Not checked

- Important: a worktree whose fill is killed mid-way (Ctrl-C, SIGTERM, a killed `factory run`) is left and reused unfilled, since the cleanup runs only when `commands.worktree` returns. A marker for a finished fill would make a worktree made before T-058, or by hand, read as unfilled, and refilling or removing it risks a person's work; the gotcha says to remove such a tree. A later item can add the marker if it bites.
- Nit: a `commands.worktree` that hangs holds `factory claim`, `factory step` and an unattended `factory run`, with no timeout and no progress line naming it (D-110 §5, as `factory gate` has none).
- Nit: every `tools.Worktree` failure in a step (a failed `git worktree add`, a full disk), not only the command's, is now a `runner.ToolError`: logged stuck, and `factory run` goes on to the next item instead of stopping (D-110 §4 says every path).
- Nit: `commands.worktree` gets `FACTORY_SOURCE` and no other `FACTORY_*` variable (D-081 §1; adopt has no item), unlike a tool override.
- Nit: no T-058 test runs `factory run`; its going on past the stuck item is the `ToolError` path T-014's tests already cover.
- Nit: cmd/factory/claimtest/worktreecmd_test.go:133: AC-5 says "claim and steps", but its test runs only claims; the step half rests on `TestToolsAroundTheSession`.
- Nit: cmd/factory/claimtest/worktreecmd_test.go:58: AC-1 runs claim from the main checkout, so no test tells `FACTORY_SOURCE` = main worktree from the directory factory runs in (the code is right, `internal/tools/worktree.go:40`).
- Pre-existing: tools/smoke/smoke.sh:17: the smoke does not unset `GIT_CONFIG_COUNT`/`GIT_CONFIG_PARAMETERS`, so inside a factory session its `git push` fails with exit 128.
