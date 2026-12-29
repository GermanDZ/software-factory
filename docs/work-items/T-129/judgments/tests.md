---
judge: tests
verdict: pass
sha: b755b107dbb3ddb200ef02e73e44c53275eb981e
step_hash: 5def8a236b95
release: v0.4.2-0.20261228125553-74026a66532a
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result |
|----|------------------|--------|
| AC-1 | `tools/judgeeval/fullerprompt_test.go:14` (`TestFullerPromptArm`) | pass at b755b10; On base: red by a failed read, the arm's file is absent there; Mutants 0/0 (no code lines changed). It runs the real judge-eval tool and factory binary over the repository's own arm file, with a stand-in `claude`, and reads the prompt each session was given: the three instructions appear in order ahead of the refutation in the arm's prompt, and are absent from the baseline's |
| AC-1, `TestJudgeEvalArms` passes with the arm | `tools/process/judgeevals_test.go:189` | run by the judge: `ok github.com/GermanDZ/software-factory/tools/process 0.019s`, `--- PASS: TestJudgeEvalArms`; it reads the repository's real `evals/judges/arms/` |
| AC-2 [tried] | none | waiting for a try; the mark is right, since a real comparison needs paid sessions that a person starts (D-129). Its counts were checked with `git ls-tree` on each `test` case's commit: 3 incidents and 4 controls run, 9 are skipped |
| smoke | `make smoke` | `smoke: pass` |
| documents | `evals/judges/README.md`, `docs/decisions/D-259.md` | the README names the arm, its command and its limit; D-259 is a new file with its owner verdict and no earlier decision is edited; the item's status is `in-progress`; there is no plan |

No earlier round.

## Findings

- no findings
