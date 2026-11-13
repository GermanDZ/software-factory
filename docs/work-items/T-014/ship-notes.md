## Summary

Ship session at ecbce82: the tests judge passed 57b7e6f (no findings); the branch has no own commits outside `docs/work-items` since, so `/code-review` and the acceptance reviewer were not run again (the build ran `/code-review` before the judge). `factory gate T-014` after the base merge: `make check` pass, smoke pass.

Test plan: `factory gate T-014` (pass, smoke pass); `factory evidence T-014`.

Gotchas: a tool whose `Args` changes upstream (T-025 `gate --base`) can silently fall out of `tools.ItemTool`; `go test ./steps` catches it.

## Not checked

- A real step with `after:` tools through the binary: no step in the library lists any yet (the item's Scope), so AC-3 to AC-6 are proved on `runner.Step` with the `stepOverride` test hook, `Runner.Out` standing for `factory step`'s progress output.
- `stepOverride` is a package-level test hook, not a `Runner` field: runner tests that set it must not run in parallel (none does). Kept as the plan named it.
- `runTools` builds a fresh engine and registry for every tool (a review note on efficiency): left, since a claim moves the repository and the lists are one to three tools long.
- A `Runner` with `Tools` unset resolves tools with no command shadowing; `cmd/factory` always sets it with factory's commands, and nothing else builds a runner outside tests.
- Under `factory run`, an error after the before tools that is not a tool's (the engine, the brief, the worktree) still ends the run, as it did before T-014; it is now logged with the tools' runs.
