# T-057 pilot record: bugbunny-sim

What bugbunny-sim's repository holds, read on 2026-11-20 from the local clone's
refs (`~/personal-code/gps/bugbunny-sim`; no fetch and no `gh` ran: the build
session has no credentials). Forge facts (statuses) are not read here yet.

## Adoption

- Pull request: GermanDZ/bugbunny-sim #1, `chore/adopt-factory` at
  `cbf3e56d6cce3e1492392c7fd0323b473a369a4e`, merged into `main` as `a8858a0`.
  Its `factory/gate` status at that head: not read (needs `gh`). (AC-1)
- Adapter `.claude/factory.yml` at `origin/main`: names `commands.gate`
  (`scripts/gate`), `commands.test` (`scripts/test {paths}`),
  `commands.worktree` (`scripts/worktree`) and `commands.smoke`
  (`scripts/smoke`). (AC-2)
- Items filed: T-001 to T-018 by the survey (D-015 §4, from docs/12 and
  docs/13), T-019 to T-023 by German after it (`4bea109`). Decisions: D-001 to
  D-013 (docs/07's taken decisions), D-014, D-015 (the adoption, `proposed`).

## Where the adoption departs from the criteria

- **AC-13** — the adapter reads `merge: owner` (D-015 §2, proposed: German
  merges, since no CI checks a pull request there), not `merge: self`.
- **AC-12** — `read_first` is `[CLAUDE.md, docs/factory.md]`; the bugbunny-pro
  contract docs and the clean-room rule are named inside CLAUDE.md, not by
  `read_first` itself.
- **AC-7** — the survey filed items from docs/12 and docs/13 and left M5, M6,
  U2, G4, the distribution track and the hand checks in docs/07 (D-015 §5), so
  the items are not one per open docs/07 row by docs/07 id.
- **AC-8, AC-10, AC-11** — D-015 §5 leaves every "to check by driving" row,
  the open decisions and the outside actions in docs/07 and D-014; whether they
  are `[tried]` criteria and the person's queue is not yet checked.
- **AC-16** — bugbunny-sim's T-008 reads `status: pending` at `origin/main`; no
  run has taken it. It waits on T-058 (here `pending` at `origin/main`) and on a
  person starting `factory run` there (D-084 §3, D-054 §2 case 3).

## What makes these true

Each change above is a commit in bugbunny-sim, which no session of this
repository sends (D-084 §3). AC-13 also reverses bugbunny-sim's own proposed
D-015 §2, which is German's to accept or supersede. So: German (or a session
he starts in bugbunny-sim) either changes the adapter and items there, or this
item's criteria are revised to the adoption as run; then T-058 ships, a person
runs `factory run` in bugbunny-sim until T-008 merges, and this record gets the
pull request, its gate status and the run log's pacing lines.

## Re-read by the build session, 2026-11-20

Nothing above has changed. bugbunny-sim's `origin/main` is still `4bea109`, the
adapter still reads `merge: owner`, and T-008 still reads `status: pending`.
T-058 is now done here, so AC-16 waits only on a person.

The build session stopped without naming any criterion by a test. A test here
that read this record would only repeat sentences a person wrote, and for
AC-7, AC-12, AC-13 and AC-16 those sentences would be false today. The session
cannot make them true: it may not commit to bugbunny-sim or start `factory run`
there (D-084 §3, D-054 §2 case 3), and it holds no `gh` or fetch credentials
for AC-1's status. Before this item can be built, a person has to do two
things:

1. Make bugbunny-sim match AC-7, AC-8, AC-10 to AC-13 there, or have this
   item's criteria revised (`sf-revise-item`) to match the adoption as run.
   AC-13 would reverse bugbunny-sim's proposed D-015 §2.
2. Start `factory run` in bugbunny-sim until its T-008 merges, then add the
   pull request, its `factory/gate` status and the run log's pacing lines
   here.
