---
judge: spec
verdict: pass
sha: 7b9e72b5aabc5bb214fcd816ef9edc8b566ed8a5
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 and AC-5 reach `make check`; AC-2 to AC-4 reach `report.json`, the grader's file and the exit code, with stand-in judge and grader commands |
| 2 one session's worth | yes | a plan can stage it: the case format and its check, the tool with stand-ins, the grader, the seed |
| 3 scope in and out | yes | Scope In/Out: no engine reading, no rubric tuning, no CI run, no kaze cases |
| 4 no open call | yes | both earlier findings answered: BUG-005 is out of the seed and AC-5 asks for incidents whose cause is a merged item; the brief is rendered by the binary and `steps/` under test against a clone whose refs the tool sets. The history holds candidates (BUG-016 names T-038 as its cause, BUG-019 names T-060), so AC-5's two incidents are reachable and the Notes' one-incident fallback should not arise; if it does, AC-5 is unmet and the item is revised, not shipped |
| 5 within the vision | yes | the report gates nothing and the engine reads none of it (D-001, D-005); a real run spends money only when someone runs it, as `make bench` |
