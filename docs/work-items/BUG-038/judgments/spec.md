---
judge: spec
verdict: pass
sha: 49db026a5b167f6d0ae8452cded374500c76d8d8
step_hash: 39a04210de02
release: v0.3.1-0.20261208154759-b7be53b6750e
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-4 each name a command (`factory status`, `factory state`), a fixture adapter and what its output or exit says |
| 2 one session's worth | yes | one function, `adapter.Parse` (`internal/adapter/adapter.go:562`), plus the raw `items_dir` joins |
| 3 scope in and out | yes | Scope: in, the three values, cleaning, unknown keys; out, a forge other than GitHub |
| 4 no open call | yes | Notes draft the decision: a bad value is an error, an unknown key is a note |
| 5 within the vision | yes | adapter validation; nothing in vision.md's scope changes |

Checked against the code: `KnownJudges` (`internal/adapter/adapter.go:475`) gives AC-1 the list to name; `Runs` is a bare `slices.Contains` (`:478`); `Forge` and `Merge` are only compared with `none` and `self` (`:266-268`, `:580`); `Parse` uses `yaml.Unmarshal`, which drops unknown keys (also recorded as a gotcha in D-047). Refusing a bad adapter value follows `Parse`'s existing refusals (`judge_rounds`, `gate_owner_exit`, `observe:`) and is not a gate on work (D-001).

Not findings, for the build: Scope also says `decisions` is cleaned once but no criterion names it, so a test of a trailing slash on `decisions` would be worth adding beside AC-4. AC-3's example is a top-level key; nested sections (`session:`, `product:`, `inbox:`) get the same note if the build decodes with known fields.
