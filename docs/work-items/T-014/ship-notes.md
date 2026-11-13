## Summary

Ship session: `origin/main` conflicted with the branch in `development-view.md` and `scenarios.md`; resolved by hand (the base's scenario 25 stays, this item's is now 26). The base made `gate` take `<ID> | --base`, which `tools.ItemTool` then refused for `after: [gate]`; fixed (`internal/tools/registry.go`: a built-in whose Check names a known item takes an item). `make check` and `make smoke` pass at 186b819. The fix is outside `docs/work-items`, so the tests verdict is stale and the branch goes back to sf-judge-tests before `factory pr`; not pushed.

Test plan: `factory gate T-014` (green after the fix); `TestStepToolsAreKnown` covers it.

Gotchas: a tool whose `Args` changes upstream (T-025 `gate --base`) can silently fall out of `tools.ItemTool`; `go test ./steps` catches it.

## Not checked

- A real step with `after:` tools through the binary: no step in the library lists any yet (the item's Scope), so AC-3 to AC-6 are proved on `runner.Step` with the `stepOverride` test hook, `Runner.Out` standing for `factory step`'s progress output.
- `stepOverride` is a package-level test hook, not a `Runner` field: runner tests that set it must not run in parallel (none does). Kept as the plan named it.
- `runTools` builds a fresh engine and registry for every tool (a review note on efficiency): left, since a claim moves the repository and the lists are one to three tools long.
- A `Runner` with `Tools` unset resolves tools with no command shadowing; `cmd/factory` always sets it with factory's commands, and nothing else builds a runner outside tests.
- Under `factory run`, an error after the before tools that is not a tool's (the engine, the brief, the worktree) still ends the run, as it did before T-014; it is now logged with the tools' runs.
