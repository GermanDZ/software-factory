---
judge: spec
verdict: pass
sha: c2ee4076b377ecf309d174b2f888fb9cfc5ae8f8
step_hash: 39a04210de02
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-5 each name a command's output or a file written: `status` rows and reasons, `done`'s commit and the files at the ref, `brief`'s text, the path `new item` writes |
| 2 one session's worth | yes | a feature with a plan; Notes name the split (finder and state engine, then the tools, then `new` and the adapter) |
| 3 scope in and out | yes | Scope lists what changes and what stays; out: decision files with slugs, renaming existing files |
| 4 no open call | yes | slug form, `item_file`'s values and the per-ref duplicate rule are drafted decisions in Notes |
| 5 within the vision | yes | serves M2 adoption: an adopting repository keeps its own conventions (vision, Who it is for) |

## Findings

None that fail the item. For the plan to settle as a draft decision: what `factory new item <ID>` writes under `item_file: "{id}-{slug}"` when no title is given (the title is optional, `internal/tools/new.go:36`), or when the title yields an empty slug: `<ID>.md`, or a refusal.
