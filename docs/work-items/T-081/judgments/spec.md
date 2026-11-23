---
judge: spec
verdict: fail
sha: 335c7b96fa3ed66edc8d275e0b96b381cdf93a18
step_hash: 39a04210de02
release: v0.2.1-0.20261123115756-10af504f1685
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-5; the four earlier findings are fixed |
| 2 one session's worth | yes | a field, step text and one section of `log --outcomes`; a plan can stage it |
| 3 scope in and out | no | Scope In, Notes' first draft decision |
| 4 no open call | yes | |
| 5 within the vision | yes | the vision's measures table names this measure (T-081) and M4's third condition |

## Findings

- 3 scope in and out, Scope In: the first draft decision says the owner files "the report's sentence, which ends `(finding <date>/F-n)`", but the study step that writes the report (`steps/study.md`, step 3 and the `### F-1` template) writes a filing sentence with no such suffix, and Scope In names only the item step's text, not the study step's, so the build either edits a step the item does not cover or leaves the owner to add the suffix by hand (and a filing under `product.filings` would carry no `finding:`); add to Scope In "the study step's text, so each finding's sentence ends `(finding <date>/F-n)`", or say in the draft decision that the owner appends the suffix and put the study step in Out.
