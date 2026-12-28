---
judge: tests
verdict: pass
sha: 7ed6a32758d6443ea1c9e193474ffb24bfa15e68
step_hash: 5def8a236b95
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result |
|----|------------------|--------|
| AC-1 | `internal/runner/walkpush_test.go:78`, `:93`, `:132` | pass; mutants 3/3. On base red (does not build: the tests call `environ.Locked` with its new argument); the assertion itself would fail there, since the base gives every walk `no-push/nowhere.git`. A stub session records the push URL git reads in the stage's clone and pushes for real; the branch's sha is read from the stage's bare origin through `product_data`, after the session |
| AC-2 | `cmd/factory/mergetest/walkstage_test.go:63` | pass; mutants 3/3. On base red (a failed assertion). Runs the built binary's `walk` with this repository's `make stage`; the staged `factory claim T-1` and `factory file` exit 0 and their branches are read from the stage's origin and from the committed data file |
| AC-3 | `internal/runner/walkpush_test.go:106`, `:144`, `:164` | pass; mutants 3/3. On base red (does not build). The item's Notes say it guards the lock and holds on the base, so its red there proves little; `:144` also requires the push from the checkout to land in the stage, which the base fails. The checkout's own origin is read for `refs/heads/walked`, the session's `env` for each of `environ.CredentialVars`, and a build's and a spec judge's session for `nowhere.git` |
| AC-4 | none, `[tried]` | waiting for a try: a paid walk by a real model after the merge; the part a test can reach is AC-2's, so the mark holds |
| smoke | `make smoke` | `smoke: pass` |

Each row's results are the evidence table's; the two test functions were also run by name here, every subtest `PASS`, as were `./internal/environ` and `./tools/process` (`ok`).

Decisions: D-263 is new and accepted by the owner judge; D-096 and D-148 only gain a `Superseded in part by` line. The physical, process and development views, the scenarios and the gotchas name the walk's push URL. The item's status is `in-progress`.

## Earlier findings

No earlier tests verdict exists on this branch; these are the lines under `## Not checked` (written in 8205744). The one commit since changes only D-263 and its verdict.

| Finding (round's sha) | Now |
|-----------------------|-----|
| Important: a walk session that claims or pushes in the operator's checkout sees it succeed, the forge not holding the branch (8205744) | left: the item's Notes and AC-3 choose the redirect, and the owner judge accepted that cost in D-263 |
| Pre-existing: a checkout's own `remote.origin.pushurl` is still pushed to under every lock (8205744) | left: the other locks are out of the item's scope; the trap is in `docs/gotchas.md` |
| Nit: AC-4 is `[tried]`, no walk with a real model was run (8205744) | left: a person's try after the merge |

## Review rules

| Rule | Holds |
|------|-------|
| R-3 | held: `walkstage_test.go` sits in `mergetest` beside `walk_test.go`, its helpers are `stagedWalkFake` and `stagedSource`, and its test calls `t.Parallel()` first |
| R-4 | held: the changed code reads the environment through `r.Environ` and `environ.Locked`, starts the session through `environ.Command`, and prints nothing new |

## Findings

- Nit: steps/walk.md:55: "Commit nothing and push nothing. You hold no checkout" is meant for the walk's record, but a walker on a stage whose journey is `factory claim` or `factory file` can read it as forbidding the pushes this item makes possible; say that it is about the record, not about what the product itself commits and pushes in the stage
