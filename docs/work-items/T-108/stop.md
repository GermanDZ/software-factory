---
kind: spec-mismatch
sha: b1889c6150e09111f23bc25a869f8af851dab78c
---

# T-108: build stopped

The build is done and green on its branch (933b0468: `undone` and its `clause` in `internal/tools/claim.go`, tests in `cmd/factory/claimtest/claimundo_test.go`), but the item cannot pass `make check` as written.

- `docs/work-items/T-108.md` names a criterion `AC-1b`, which is not an `AC-n` id: `items.Criteria` reads only `AC-<digits>`, so the engine lists T-108's criteria as AC-1, AC-2, AC-3 and never sees AC-1b, and `TestWorkItemsAreWellFormed` (`tools/process/conformance_test.go:56`) fails with "T-108.md: an acceptance line does not start with AC-n", so `make check` is red on this branch whatever the build does.
- The build stopped rather than renumber the criterion itself, since a build does not rewrite the item's criteria: the change would also void the spec verdict, which is keyed to the item file's blob.
- Recommended rewrite: renumber `AC-1b` to `AC-4`, text unchanged, and update the Notes line that names AC-1b. The next build then renames the existing test "T-108 AC-1b: …" in `cmd/factory/claimtest/claimundo_test.go` and its quote in `docs/architecture/scenarios/12.md` to "T-108 AC-4: …", runs `/code-review` and `make lint test`; nothing else in the code needs to change.
