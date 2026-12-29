---
judge: spec
verdict: fail
sha: d3a3cad9e2efdcd92d127c1375c8a6ec33669d4e
step_hash: 95d10e9d3084
release: v0.4.2-0.20261229144027-5eb0b1b89a69
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-4: its try cannot show what it asks for on the unchanged seed. AC-1, AC-2 and AC-3 hold: each reads the output of `factory brief` on a fixture |
| 2 one session's worth | yes | one change in `internal/brief/brief.go`, its tests and two view lines |
| 3 scope in and out | yes | Scope names both lists, their fallbacks and what stays as it is |
| 4 no open call | no | Not in scope, first bullet, and Notes: an existing T-021 assertion the change breaks is said to stay; Notes, last bullet: the stage call rests on a wrong premise |
| 5 within the vision | yes | the brief is in scope; the engine lists what is cited and judges nothing |

## Findings

- 1 testable from outside, AC-4: the walk stages the `roadmap` seed, whose only planned item, T-2, names no file in its item or its plan (`tools/stage/stage.sh`: `item`, `plan`, `branch T-2`; the plan's one stage is "The whole item, test-first."), so after this change its build brief prints AC-3's sentence and never "the files to read first", and a correct build fails the try; either have the seed's T-2 plan cite `bin/greet` and `tests/greet_test.sh` in backticks and put that edit in Scope, which also lets J-3 E-1 hold (recommended), or reword AC-4 to "saying which files to read first, or that none is named".
- 4 no open call, Notes last bullet and Why: "The stage is unchanged" and Why's "though the item and plan name the files the work touches" both assume the seed cites files, and it cites none; correct the Why sentence, and record the call taken for AC-4 (the seed's plan cites files while its adapter still sets no `read_first`, or the seed stays and the brief says none is named).
- 4 no open call, Not in scope first bullet: it says the T-021 tests in `cmd/factory/statustest/readfirst_test.go` keep checking the list as it is, but line 88 there asserts that a build brief with only a ship set has no `## Read first` at all, which AC-3 reverses; name that assertion in the first draft decision beside `brief_test.go:119-135` as one the build updates (the section is present with the sentence, `read_first` stays `[]`).
