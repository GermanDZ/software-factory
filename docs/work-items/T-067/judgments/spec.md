---
judge: spec
verdict: fail
sha: eebb48d3964752c010ae7bc7090a1a3a4d85856b
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1, AC-2, AC-3: process counts from a logging `git` wrapper, golden outputs, `go test -list` and `git grep` |
| 2 one session's worth | yes | one function in `internal/state/state.go`, one fixture, one view line |
| 3 scope in and out | yes | Scope and "Not part of this item" |
| 4 no open call | no | Scope's second bullet; Notes |
| 5 within the vision | yes | engine speed; no judging, no new check |

## Findings

- 4 no open call, Scope's second bullet ("states, nexts, notes, broken items ... stay exactly the same for every branch"): the skip cannot keep this for a branch whose item blob equals the base's but whose merge-base holds a different blob, when that blob does not parse. Today `git diff <base>...<branch>` lists the file (it compares the merge-base with the branch), the overlay parses the branch's copy and records the broken item as `<branch>:docs/work-items/<ID>.md: <err>` (`internal/state/state.go:369`); after the skip the base's record stands, `docs/work-items/<ID>.md: <err>` (`internal/items/items.go:100`), so the item's note changes, and no AC's fixture holds this case, so the build would meet the call unrecorded. Smallest rewrite: add a Notes draft decision (agent's choice) that on equal blobs the base's broken record stands and names the base's path, since the bytes are the same; narrow Scope's bullet to "except the path a broken item's note names when the branch's broken copy is the base's blob"; and either add that branch (base and branch both holding the same unparseable item file, edited on both sides after they split) to AC-2's fixture with its expected note, or say in Notes why AC-2 leaves it out.
