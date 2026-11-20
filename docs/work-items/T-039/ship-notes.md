# T-039 ship notes

## What changed

- A judge's brief renders `step_hash` (the step file's git blob id, 12 hex digits), `release` (`internal/release`, what `factory version` prints), and `model` and `effort` after the adapter's `models:` into the verdict frontmatter example of all four judge steps; `factory brief --json` reports `step_hash` and `release` beside `model` and `effort`.
- `state.Verdict` reads the four; `factory status --json` lists each current verdict under `verdicts`. Nothing routes on them (D-112, proposed).
- AC-3 on this repository, by hand: `status --all` from the base's binary and from this branch's are identical on every row, and no note names the new fields.

## Ship summary

- The tests judge passed the head (round 1, verdict `4f24e0b`, no findings); no commit of the branch's own outside `docs/work-items` since its sha, so `/code-review` and the acceptance reviewer did not run. `git merge origin/main` was already up to date (the fetch could not reach the forge from this session).
- Test plan: `make check` green at the head (lint, every test, build).
- Gotchas: the verdict's `step_hash` is of the embedded file bytes; editing a judge step's frontmatter changes it.

## Not checked

- Nit: AC-3's test passes on the base too: the criterion is behaviour the base already had (an unknown frontmatter key is dropped by `yaml.Unmarshal`), so the test guards it against a regression rather than proving new code.
- Nit: under `merge: self`, a decision whose judge branch no longer merges reads `proposed` while `verdicts` still lists its owner verdict: the verdict is current (it pins the base's blob); the conflict, not the verdict, sends it back. Left as is.
- Nit: the tests verdict is listed only where the derivation checks it (`tested`), so a `shipped` stage of several or a `building` item shows no tests verdict even when one is current; checking it everywhere costs a diff per item (D-112 §6).
- Nit: a verdict on a decision an item's branch adds (`Engine.BranchDecisions`) is not listed on the item's row.
- Nit: `step_hash` hashes the bytes the binary embeds; a build from a checkout that rewrites line endings (`core.autocrlf`) embeds other bytes, whose hash `git log --find-object` cannot find.
