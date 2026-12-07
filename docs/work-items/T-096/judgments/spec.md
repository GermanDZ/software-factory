---
judge: spec
verdict: pass
sha: a979d3c740b8f30fe2af61571654b568b95af8f4
step_hash: 39a04210de02
release: v0.3.1-0.20261207173428-235417bb72f7
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1..AC-4 are each the output of `factory state <ID>` (text or `--json`) on a fixture repository; AC-1 also keeps `factory status`'s one row |
| 2 one session's worth | yes | one command's output for two cases, read from files the engine already reads (`openQuestions`, `state.go:2193`; `decisionOf`, `decisions.go:127`; `Of`, `state.go:922`) |
| 3 scope in and out | yes | Scope names `state` text and JSON and the two views; Not in scope leaves out `status`, dashboard, `brief`, spec-judge and round-limit `needs-owner`, and F-4's overrule command |
| 4 no open call | yes | the decision-text parser, the print shape and `omitempty` JSON fields, and when questions are read are drafted as agent's-choice decisions in Notes; JSON field names are left to the plan, which AC-4 does not fix |
| 5 within the vision | yes | shows the owner what waits on them; changes no scope, measure or the owner judge's role (vision line 42) |

## Findings

None.
