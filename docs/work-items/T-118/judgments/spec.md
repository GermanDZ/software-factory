---
judge: spec
verdict: fail
sha: 9dd906dc280b5f68ae6f23859352406a010ed22b
step_hash: 95d10e9d3084
release: v0.3.1-0.20261218025413-5c8e2477e096
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1, AC-2 |
| 2 one session's worth | yes | two flags on an existing command over `state.Engine.OwnerCalls`; one session |
| 3 scope in and out | yes | Scope: two flags and the sheet's form in; routing out |
| 4 no open call | no | AC-1 (what is printed, the seed), AC-2 (labels) |
| 5 within the vision | yes | a read-only report the engine computes by string equality, no grading; fits M3 verification |

## Findings

- 1 testable from outside, AC-1: "writes a sheet to fill in" names neither where the sheet goes nor its form, and Scope puts "the sheet's form" in without stating it, so no test can check the file or feed it to AC-2; say where it is written (e.g. `--out <path>`, or a named default path printed on stdout) and its form (e.g. one line per decision `<id>\t<label>` with the label blank, or a markdown table with an empty `label` column).
- 1 testable from outside, AC-1: one criterion carries four outcomes (20 printed, a printed seed, the judge's call withheld, a sheet written); split it so each AC-n is one outcome, e.g. AC-1 prints N decisions and the seed, AC-1b the same seed gives the same sample, AC-1c the sheet is written at <path> in <form>.
- 4 no open call, AC-1: "without the judge's call" is not blind if the decision's text is printed as the base holds it: base decisions carry `**status**: accepted` / `superseded` and `**Accepted by**: owner judge, <date>, verdict …` (e.g. docs/decisions/D-029.md, D-035.md), which give the call away; state what "its question and what was proposed" prints (e.g. the title, Context and Decision sections only, from the decision as proposed, with status and Accepted by left out), and add that to AC-1 so a test can assert no verdict word or `Accepted by` line appears.
- 4 no open call, AC-1 and Notes: the draft decision says the sample is seeded "so the same sheet can be made again", but Scope allows only two flags and no criterion says how a seed is given back; decide whether `--audit` takes a `--seed <n>` (then Scope says three flags) or the seed is read back from the sheet, and add a criterion that the same seed prints the same sample.
- 1 testable from outside / 4 no open call, AC-2: the label's allowed values and how they compare to the judge's call are unstated; the judge's verdicts are `accept`, `supersede` and `person` (D-170 §1), so say the label takes one of those (case-insensitive or not), what happens to a blank or unknown label or an id not judged (skipped and counted apart, or an error naming the line), and the share's printed form (e.g. `agree 17/20 (85%)`), so a test can assert the exact output.
