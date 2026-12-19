---
judge: spec
verdict: fail
sha: 5c33939deaf7a99da1567a4354509ba4d53fdfa6
step_hash: 95d10e9d3084
release: v0.3.1-0.20261218025413-5c8e2477e096
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-5, AC-2 |
| 2 one session's worth | yes | Notes: a plan splits it into four stages, each one build session |
| 3 scope in and out | no | AC-5 against "Not in scope: BUG-049" |
| 4 no open call | no | AC-2's exempt package; AC-1's bound against the Notes' fallback |
| 5 within the vision | yes | |

The cited code holds: `claim.go:34`, `plugin.go:54`, `ownerjudge.go:21` and `parity.go:130` each run `git init --bare`; no Go file passes `--template=`; 52 `_test.go` files hold `"init"` today (the item counted 49 on the same day; a count, not a criterion).

## Findings

- 1 testable from outside and 3 scope in and out, AC-5: its second half, "`$TMPDIR` holds no more after the run than before", is what BUG-049 covers, which the item puts out of scope, and it is a count a test can take, so the `[tried]` mark does not fit it; drop that clause and keep AC-5 to the `fseventsd` CPU try only.
- 1 testable from outside and 4 no open call, AC-2: it lists `internal/gitfixture` among the packages that must not start `git init` or `git clone` itself, yet the shared fixture is "built on `internal/gitfixture`" and must run `git init --template=` there; and `internal/gitfixture/built_test.go:36` and `internal/testgit/testgit_test.go:92` test those packages' own repository building. Name in AC-2 the one package (and file) allowed to run `git init`/`git clone`, the shared fixture's own, and say whether its own tests are exempt; a test cannot fail "on the base" for a package whose code the criterion also requires to init.
- 4 no open call, AC-1: the criterion fixes the bound at a tenth of the base's total, but the Notes' draft decision lets the build set it "just above" the reached figure if a tenth is out of reach, which would leave AC-1 (and the title) unmet with no rewrite named; either drop the fallback from the Notes, or write AC-1 as "the bound written in the tool, a tenth of the base's total unless a decision records a higher figure and why" so the criterion and the note agree.
