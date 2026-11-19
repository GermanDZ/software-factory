---
judge: tests
verdict: pass
sha: 494f222f690b08fe13f04eab6ff66f0c44043ae9
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `cmd/factory/shipdone_test.go:65` `TestTheShipMergesOnlyADoneItem` "BUG-019 AC-1: …" | `--- PASS: TestTheShipMergesOnlyADoneItem (36.30s)`, `ok github.com/GermanDZ/software-factory/cmd/factory 37.211s`; On base: red (fails) |
| AC-2 | `cmd/factory/shipdone_test.go:87` "BUG-019 AC-2: …" | pass (same run); On base: red (fails) |
| AC-3 | `cmd/factory/shipdone_test.go:105` "BUG-019 AC-3: …" | pass (same run); On base: red (fails) |
| AC-4 | `cmd/factory/shipdone_test.go:119` "BUG-019 AC-4: …" | pass (same run); On base: red (fails) |
| AC-5 | `steps/steps_test.go:495` `TestTheShipSkillMergesOnlyADoneItem` "BUG-019 AC-5: …" | `--- PASS: TestTheShipSkillMergesOnlyADoneItem (0.00s)`, `ok github.com/GermanDZ/software-factory/steps 0.149s`; On base: red (fails, the skill lacks every new sentence) |
| smoke | `make smoke` | `smoke: pass` |

Every criterion test runs the real binary on a temp repository (`shipPRRepoFiles`, `factory --offline brief T-1` with T-1 at `verified`, next `sf-ship`) or reads the generated skill and checks it against the step (`checkSkill`). The strings they look for are the step's rendered text, not values the test handed in, and every one is red on the base. AC-1 also checks the order: `Run factory done` comes before `Run factory pr` and before the merge sentence (`gh pr merge` with a forge, `fast-forward of the base` without one). AC-3's negatives (`status: done`, `merge: self`) would catch the `merge: self` branch of the template leaking into `merge: owner`. Also run: `go test ./steps ./tools/process ./internal/brief`, all `ok`; the scenario quotes (`tools/process/scenarios_test.go`) resolve.

Diff checks: D-100 is a new file, accepted with the owner verdict `docs/decisions/judgments/D-100.md`. No decision is edited. `docs/process.md` §5, `docs/architecture/physical-view.md`, `scenarios/T-035.md` and `brief.mergeRule` all name the new rule. The item reads `in-progress`, which claims no more than the tests show.

## Earlier findings

| Finding (round's sha) | Now |
|-----------------------|-----|
| Not checked, Pre-existing: under `merge: owner` with a forge, an unfinished ship still opens a green, non-draft pull request the owner can merge (0787c22) | left |
| Not checked, Nit: `skills/sf-ship/SKILL.md` renders step 5's `merge: self` wording for every repository, since `SkillCtx` names no adapter (0787c22) | left |
| Not checked, Nit: under `merge: self` with `forge: none`, an item the ship cannot finish stays `verified` and `factory run` resumes it until it logs it stuck (0787c22) | left |

## Findings

- Nit: steps/ship.md:268: under `forge: none`, step 5 tells an unfinished item's session "don't run `factory pr`", but step 6 still reads "Run `factory pr`" unconditionally, so the two steps disagree for that path; prefix step 6 with "Unless step 5 left the item unfinished," under `{{if eq .Forge "none"}}`.
