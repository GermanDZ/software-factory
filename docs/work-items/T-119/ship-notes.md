# T-119: ship notes

This repository's adapter now sets `observe: [spec]` (D-257): the spec judge
still runs and writes its verdict, and a `fail` or `owner` routes as a `pass`,
until thirty items have merged and a decision ends the trial. The tests judge
stays enforced. The change is one setting with its comment, a test that holds
both (`tools/process/observe_test.go`), and the matching lines of the logical
view and the gotchas.

The branch changes `checks:` paths (`.claude/factory.yml`, `tools/process/`),
so the pull request is the owner's to merge (D-254).

The tests judge's pass at d938e12 covers this head's code: no commit outside
`docs/work-items` follows it on the branch, so `/code-review` and the
acceptance reviewer were not run at ship. The merge of origin/main was clean.

Test plan: `go test -count=1 -run TestSpecJudgeIsObserved ./tools/process`
passed after the merge. The gate runs after this session, in the runner.

Gotchas: nothing ends the trial by itself. `observe:` stays until a decision
changes the adapter (D-257 §5).

## Owed checks

- AC-2: after thirty items have merged, a retrospective compares the observed
  items with the thirty before them (tests judge refutals, rework after merge,
  median cost, as D-257 §2 to §4 define them), and a decision says whether the
  spec judge routes again.
