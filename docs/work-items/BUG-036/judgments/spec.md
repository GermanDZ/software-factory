---
judge: spec
verdict: pass
sha: 2cf8d608a8da0293a7add32b80103cec9b8b81c9
step_hash: 39a04210de02
release: v0.3.1-0.20261208154759-b7be53b6750e
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 and AC-2 are `factory state <ID>` output on a git fixture with a fake `gh` returning the merged pull request's head; AC-3 is `factory brief <ID>` output on the same fixture |
| 2 one session's worth | yes | one lookup field (`GitHubPR` adds the head sha), one ancestry check in `Of` (`internal/state/state.go:980-986`), and `Ref` agreeing with it (`internal/state/state.go:878-890`) |
| 3 scope in and out | yes | Scope names the rule (released only when the tip is the head or behind it) and leaves out squash and rebase merges and a filing pull request closed without merging |
| 4 no open call | yes | the release rule is stated in Scope; T-122's ordering is recorded by its `depends_on`; `docs/design.md:75`'s "a merged or closed PR releases its branch" stays true for a branch that holds nothing new, so no decision is superseded |
| 5 within the vision | yes | the engine reading what git holds so a second session does not start on a claimed item is the engine's own job; no gate, check or grading is added (D-001) |

## Findings

None. A note for the build, not a finding: AC-1's "(`building`, or what the branch holds)" lets the test assert the state the fixture's branch leads to; a closed, unmerged non-filing pull request falls under the same rule as a merged one, since Scope says "not open".
