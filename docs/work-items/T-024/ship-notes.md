## Summary

Built on T-023's branch (PR #50, not merged when this build ran): `f37e64b` merges `origin/feat/T-023-a-shipped-item-whose-pull-request-has-un` so `openPR`, `reviewed` and `commented` exist. Once #50 merges, merging `origin/main` drops its commits from this diff. `/code-review` covered T-024's own commits (`f37e64b..HEAD`), not T-023's, which were reviewed and judged on their branch.

Ship: the gate passed at a538fbd (smoke pass). The tests verdict (pass at bf100e3, no findings) holds for this head; no commit outside `docs/work-items` since it, so `/code-review` and the reviewer did not run.

Gotchas: T-023's PR #50 may be unmerged; merge `origin/main` once it is to drop its commits from the diff.

## Not checked

- `conflicted` reads the branch the engine reads, so a resolution committed locally and not pushed clears it while the forge's pull request still conflicts. Kept as the plan and the engine read every unpushed build (local strictly ahead of its remote); the ship's `factory pr` pushes it, and docs/gotchas.md says so.
- A base that gets another conflicting commit while the ship runs leaves the item `conflicted`, the state the ship started from, so the runner resumes the ship instead of counting it done. Left: a ship that ends where it started has moved nothing (D-024 §3), and the resumed session merges again; `--max` and `--budget` bound it.
- The conflict check sits in `Engine.Of` after `openPR` rather than inside `reviewed`, as the plan placed it; every path that returns `shipped` for an open pull request with work passes through that one line.
- `gate ran … behind` shows beside other notes for every state with an open pull request (AC-2 asks for any item with an open pull request and a gate record); it adds a `git show` and a `git rev-list` per such item on each read.
- With git older than 2.38, `merge-tree --write-tree` fails: a note, and the item reads `shipped`. Not tested here (git here is newer).
