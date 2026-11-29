---
judge: spec
verdict: pass
sha: 9752d532b3120b739368c929a67448c54c92522e
step_hash: 39a04210de02
release: v0.2.1-0.20261129093951-989f28a42de1
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1: `factory pr` on a fixture branch holding only `docs/PULL_REQUEST_TEMPLATE.md` shows the template in the body; `factory brief` for the ship step shows the path |
| 2 one session's worth | yes | one entry in `templatePaths` (internal/tools/pr.go:31) and one line in steps/ship.md:126-129, then `make skills` |
| 3 scope in and out | yes | Scope adds `docs/PULL_REQUEST_TEMPLATE.md`; the `.github/PULL_REQUEST_TEMPLATE/` directory form is out, left to its own decision |
| 4 no open call | yes | the new path's place in the order follows GitHub's (D-149 §1), next to `docs/pull_request_template.md`, which is already listed; no call is left for a later session to reopen |
| 5 within the vision | yes | the step library and the GitHub forge are in scope (docs/vision.md, In scope) |

## Notes

The title names the `.github/PULL_REQUEST_TEMPLATE/` directory too, but the Scope leaves it out, and the criterion follows the Scope. The lowercase `docs/pull_request_template.md` that Scope also mentions is already in `templatePaths`. Neither point changes what the build has to do.
