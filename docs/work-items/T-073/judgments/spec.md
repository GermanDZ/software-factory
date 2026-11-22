---
judge: spec
verdict: fail
sha: 68df9aa3c02cbb2d7438c4d5510c56756add4879
step_hash: 39a04210de02
release: v0.2.1-0.20261122182420-54c13180d79d
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 (`make smoke` passing under the set variables is reachable) |
| 2 one session's worth | yes | |
| 3 scope in and out | no | Why, Scope, title |
| 4 no open call | no | Why, Scope |
| 5 within the vision | yes | |

## Findings

- 3 scope in and out, Why and Scope: the fix the item asks for has already landed. 9e32666 (fix(T-050), 2026-11-21, an ancestor of origin/main) added tools/smoke/smoke.sh:18-26, which unsets GIT_CONFIG_KEY_n/GIT_CONFIG_VALUE_n for n < GIT_CONFIG_COUNT, then GIT_CONFIG_COUNT and GIT_CONFIG_PARAMETERS. So "smoke.sh:17 clears ... but not GIT_CONFIG_COUNT" is no longer true. Rewrite Why to cite 9e32666. Narrow Scope to what is left: a test that pins AC-1 (no test or script anywhere runs the smoke with GIT_CONFIG_COUNT or GIT_CONFIG_PARAMETERS set; grep finds those names only in smoke.sh, internal/testgit and internal/runner). If no test is wanted, park the item or mark it done instead.
- 4 no open call, Scope: whether a test of the smoke under a hostile git environment belongs in a Go test (for example beside cmd/factory/gatetest, which already runs smoke.sh) or in a shell check is left open. Name the place in Notes as the agent's choice.
- 3 scope in and out, title: "every git environment variable that redirects a push" is broader than the Scope and AC-1, which cover only GIT_CONFIG_COUNT/KEY_n/VALUE_n and GIT_CONFIG_PARAMETERS. Retitle to name those variables, or say in Scope that other variables (GIT_DIR, GIT_WORK_TREE, GIT_SSH_COMMAND and the like) are out.
- 3 scope in and out, AC-1: Scope names GIT_CONFIG_PARAMETERS but no criterion covers it. Add "AC-2 With GIT_CONFIG_PARAMETERS set to give remote.origin.pushurl a path that refuses pushes, `make smoke` still pushes to its temporary origin and passes", or drop it from Scope.
