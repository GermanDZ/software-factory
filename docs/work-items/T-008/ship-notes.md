# T-008 ship notes

The spec judge (`sf-judge-spec`) and the `sf-revise-item` route are in. The tests judge passed fb93d5c with no findings. The gate and smoke are green at the head.

## Test plan

`factory gate T-008` (`make check`, `make smoke`), `factory state T-008` (verified), `/code-review medium`.

Gotchas: `spec` is a default judge, so a test that starts a ready or claimed item and is not about judges must set `judges` (see docs/gotchas.md, Writing tests).

## Not checked

`/code-review` findings left, with the reason:

- No cap on judge-spec / revise-item rounds: the runner's `retries` and `--max` bound a run, and D-036 records it as a consequence. Escalation to the owner is a follow-up item.
- `to` of `judge-spec` leaves out `ready`: by design, the judge claims the item first, so it reads `claimed`. A session that never claims is retried.
- `now.Next != st.Skill` in the runner: recorded in D-037.
- Bugs and chores pay one judge session before `sf-build`: AC-1 and D-036 §4 choose this; `judges:` turns it off.
- A spec verdict goes stale on any edit to the item file, `done` included: AC-3 requires it. `done` reads from status, not the verdict.
- A `fail` verdict with no finding lines gets a placeholder note naming the file: cosmetic, not fixed.
- `Skills()` order: not changed by this branch in a way I checked; no test or generated file depends on it.
