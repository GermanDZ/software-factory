---
judge: questions
verdict: owner
sha: eb8f17e002bb0bb33cb9ced9509afd87e5f0fbe8
---

## Kept for the owner

- Reading every project's usage on the machine through `ccusage` (AC-3) (case 4: safety, privacy or legal exposure). `ccusage blocks --json` reads the local Claude usage files of every project on the machine, not only this repository's, and the runner would start it as an outside npm tool; D-054 §2 keeps privacy exposure among the cases that reach a person. Recommendation: allow it; keep only each block's `startTime`, `endTime`, `isActive`, `isGap` and `costUSD`, write them nowhere but the wait line, run nothing unless `block_usd` or `weekly_usd` is set, fall back to the run log when the command is missing, and let `budget.usage_command` pin or replace it.

## Answered

- The vision's out-of-scope line "Orchestrating sessions: parallel runs, schedules, queues. The platform does it." (`docs/vision.md:42`): the owner already made this scope call in D-054 §5 (accepted): "`factory run` keeps going and waits for the next window instead of stopping". So case 1 is settled, and only the wording is left. The build narrows the line to "Orchestrating sessions: parallel runs, and schedules or queues started by the platform; `factory run` paces itself to the adapter's budgets (D-054 §5)", the same way D-054's Consequences reworded `docs/vision.md:40` (D-054).
