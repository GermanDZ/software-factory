---
judge: spec
verdict: pass
sha: 1b9a3be92c70c351a37ccce4ec3e96e7ea6213dd
step_hash: 95d10e9d3084
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 is read from the workflow file, each condition checkable, as `tools/process/process_test.go:44` does today; AC-2 needs GitHub after the merge, so `[tried]` is right, and it says what to look at for both kinds of merge |
| 2 one session's worth | yes | one workflow file, one conformance test, one decision, seven doc lines |
| 3 scope in and out | yes | Scope names the T-022 AC-4 test and the doc lines, each found where it says; nothing in the factory reads a workflow run on `main` (`internal/tools/merge.go:122` reads a pull request's checks, `internal/tools/forge.go:126` commit statuses) |
| 4 no open call | yes | Notes: the owner judge's answer, with a draft decision that supersedes D-022 §1's sentence and names the `checks:` paths |
| 5 within the vision | yes | this repository's own development; the run reports and gates nothing |

## Findings

None. The merge counts the draft decision rests on were counted again: 164 first-parent merges in 30 days, 87 of them changing a file outside `docs/`. The account's plan and other use were not checked, as the draft says.

For the build, not a reason to fail: `docs/landscape.md:98` also says "GitHub Actions starts no job" and that nothing runs on the base after a merge. Scope covers it by its description ("the lines that say ... Actions starts no job") but not in its list of seven.
