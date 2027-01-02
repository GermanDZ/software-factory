---
judge: spec
verdict: pass
sha: 794f8f25140a84b4296f7a12d710ca93de46a18b
step_hash: 95d10e9d3084
release: v0.4.2-0.20270102102815-368fac1ea929
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 and AC-2 are marked `[tried]` rightly (D-085): each asks whether the board is of use to the owner, which no test reaches, and each says how to try it, what to report, and what counts as a result when the board goes unopened or kaze-webapp is dropped |
| 2 one session's worth | yes | one line changed and one short section added in `docs/bridge.md`; the tries are the owner's, after the merge |
| 3 scope in and out | yes | Scope names the line (`docs/bridge.md:233`) and the section, and leaves out the bridge, the engine, kaze-webapp and a fixed length |
| 4 no open call | yes | the shorter try and the second repository's place were agreed on issue #431; Notes say how T-151 AC-5 is closed |
| 5 within the vision | yes | an operator's own tracker with `factory-bridge` is in `docs/vision.md`'s scope text (D-272); M5 asks for work the adopting repositories need |

## Findings

None.
