---
judge: spec
verdict: pass
sha: def8cfab93ed45af612b60a845d6f93ac50f11ce
step_hash: 39a04210de02
release: v0.2.1-0.20261123200311-311a98c3c1c6
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 and AC-2 are reached by `factory pr` on a fixture branch with a fake `gh` logging its body file, or `shipped.md` with `forge: none`; AC-3 by the rendered skill and brief text, as the `steps` tests already check other steps (T-041 AC-4, T-070 AC-3); AC-4 is marked `[tried]` with how to try it, and needs a live ship session's choice in another repository, which no test here reaches |
| 2 one session's worth | yes | one step's text and one branch in `pr`'s body assembly (`internal/tools/pr.go:72-101`); a bug with no plan |
| 3 scope in and out | yes | Scope names the step and `pr.go` changes; leaves out judging the box, the push half of the report, and kaze-webapp's template, `bin/inbox` and deploy skill |
| 4 no open call | yes | Notes draft the calls: the notes file, "filled" read as every `## ` heading present, a template with no headings, no draft for an unfilled template, the push half not filed |
| 5 within the vision | yes | the step library and the engine's tools; the tool checks presence, never the answer (D-001), so nothing grades |

## Findings

None.
