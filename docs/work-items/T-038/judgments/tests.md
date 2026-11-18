---
judge: tests
verdict: pass
sha: c532c83204e94c5ecd30480315645d0ec527d185
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `tools/process/bugbunny_test.go:19` (`T-038 AC-1: docs/vision.md's Repositories running on the factory row reads …`) | `--- PASS` (0.00s); `ok github.com/GermanDZ/software-factory/tools/process 4.913s`; On base: red (fails): the row's target reads "this one, then kaze-webapp and studiolo", no D-084 |
| AC-2 | `tools/process/bugbunny_test.go:49` (`T-038 AC-2: the pilot item for bugbunny-sim is filed by a docs(T-038) commit, …`) | `--- PASS` (4.74s); `ok github.com/GermanDZ/software-factory/tools/process 4.913s`; On base: red (fails): 0 items depend on T-038 alone and name bugbunny-sim |
| smoke | `make smoke` | `smoke: pass` |

AC-1 reads the real `docs/vision.md` and checks the row's target cell and its D-084 citation. AC-2 loads the real item files, finds T-057, checks its status, kind, milestone, title words and criteria AC-1 to AC-16, checks in git history that the file was added by `docs(T-038)` commit 3ef8684 with nothing else in it, and runs the freshly built `factory status --json` on a clone at HEAD, finding T-057 listed with no parse error. Both are red on the base. Merges keep history (merge commits on `origin/main`), and CI checks out with `fetch-depth: 0` (`.github/workflows/check.yml:13`), so the `--diff-filter=A` lookup still finds the adding commit after the merge. The whole `tools/process` package passes (`ok … 17.687s`), conformance and architecture tests included. The diff edits no decision, and the item's `status: in-progress` claims nothing past what the tests show.

## Findings

- Nit: tools/process/bugbunny_test.go:79: AC-2's "the criteria Notes \"Pilot item\" lists" is checked only as the ids AC-1 to AC-16, not as their text; by reading, T-057's sixteen criteria match the Notes list one for one (AC-7 reworded, same outcome); comparing each criterion with the matching Notes clause would close it.
