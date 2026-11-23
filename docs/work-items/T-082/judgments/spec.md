---
judge: spec
verdict: fail
sha: 5f52ad11594e07957f2de5d9d06083b6d5f09fd2
step_hash: 39a04210de02
release: v0.2.1-0.20261123115756-10af504f1685
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 to AC-4 reach a command's output, a directory's contents or a parsed file; AC-5's `[tried]` mark is right, since it spends money and a person merges and reads (D-085) |
| 2 one session's worth | yes | two make targets, a seed script, three adapter lines and doc lines |
| 3 scope in and out | yes | Scope In and Out |
| 4 no open call | no | Scope "read_first for study-design and study"; AC-3; AC-5 |
| 5 within the vision | yes | `docs/vision.md` In scope, "Studying a product in a controlled stage" (D-140 §10) |

## Findings

- 4 no open call, Scope In ("`read_first` for `study-design` and `study`") and AC-3: the item never says how a study-design session learns which seeds `make stage` knows, or what `make stage` does when `FACTORY_SEED` is empty. A journey's `seed` is optional (`internal/product/product.go:63`) and `steps/study-design.md:62` gives `empty` as its example, so the journeys AC-5 merges can name `empty` or no seed at all, and then every walk fails on AC-3's exit. That is a call the build would make silently and AC-5's study would reopen. Smallest rewrite: add a Notes draft decision naming where the known seeds are listed for the design session (for example a `## Seeds` section of process.md, or the stage script's `--help`, named under `read_first: study-design`) and saying whether an empty `FACTORY_SEED` means `roadmap` or is refused. Then extend AC-3 to cover the empty seed as well, with its outcome (it stages `roadmap`, or it exits non-zero naming the known seeds).
