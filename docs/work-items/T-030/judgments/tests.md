---
judge: tests
verdict: pass
sha: e59ffc80fe7ede77b537e42e022212a4b6b8f468
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `tools/process/scenarios_test.go:328` `TestScenarios` "T-030 AC-1: two branches that each add their item's scenario merge into the base one after the other with no conflict" | `--- PASS: TestScenarios/T-030_AC-1:_…` (0.32s); On base: red (fails). A real temp git repository with the branch's `docs/architecture`; `git merge-tree --write-tree` exits 0 for the second branch, and a control of two appends to `scenarios.md` conflicts, so the check can fail |
| AC-2 | `tools/process/scenarios_test.go:396` "T-030 AC-2: a scenario's name is a frozen number or an item id with an item file, and no two scenarios share one" | `--- PASS: TestScenarios/T-030_AC-2:_…` (0.00s); On base: red (fails). It checks the real tree first, then a fixture with 10 bad names (28, 03, T-999 with no item file, lower case, a word, a duplicate across directories, wrong headings) and 3 good ones, dotfiles ignored |
| AC-3 | `tools/process/scenarios_test.go:436` "T-030 AC-3: a reference to a scenario in the views or process.md names one that exists" | `--- PASS: TestScenarios/T-030_AC-3:_…` (0.01s); On base: red (fails). It checks the real views and process.md, then a fixture with 12 dangling references (prose, lists, links, own-file and `scenarios.md#…` anchors, nested files), each named with its file; decisions are not checked |
| AC-4 | `tools/process/scenarios_test.go:481` "T-030 AC-4: a scenario file in the new layout that quotes a missing test fails the check" | `--- PASS: TestScenarios/T-030_AC-4:_…` (0.00s); On base: red (fails). The real check, `TestScenariosQuoteRealTests` "T-015 AC-3: …" (`architecture_test.go`), now reads every scenario file through `citationProblems` and passes |
| AC-5 | `tools/process/scenarios_test.go:506` "T-030 AC-5: every numbered scenario keeps its number as its name and its heading from the base" | `--- PASS: TestScenarios/T-030_AC-5:_…` (0.01s); On base: red (fails). It compares the frozen list with `git show e1b3877:docs/architecture/scenarios.md` (the merge base; `origin/main` has not moved) and each file's heading; the 25-for-26 sentence now reads 26 (`scenarios.md:84`) |
| smoke | `make smoke` | `smoke: pass` |

Checked by reading: all 27 section bodies on the base match their new files word for word, ignoring whitespace. Every remaining numeric "scenario N" in `docs/architecture` and `docs/process.md` names the use case its sentence means (17 tools, 25 base gate, 24 conflict, 16 judged, 14 plugin, 11 run, 10 inception, 5 filing, 3 `factory step`, 2 build by hand). No step mentions scenarios, so no `make skills` change is needed. D-052 is a new, proposed decision, and no decision was edited. README, process.md §2 and §8, the development view and gotchas say how to add and name a scenario. The status reads `in-progress`.

## Findings

- no findings
