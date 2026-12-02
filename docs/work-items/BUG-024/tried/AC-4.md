---
verdict: accepted
by: GermanDZ
date: 2026-12-02
---

Tried in kaze-webapp, whose adapter names `gate_owner_exit: 3` since its T-248 (#758). On 2026-11-30 at 21:14, `factory run` on bin/factory 2fda2f7 shipped T-251, whose branch changes check-set files (`.claude/factory.yml`, `AGENTS.md`, `docs/process.md`). The gate exited 3 at 62da5e1 ("every failure under the checks of origin/main (bb5d3e97) is a check-set file the branch changes"), as kaze's `docs/work-items/T-251/gate.md` records. `factory pr` opened #771 as a draft, and the run log has one ship entry, verified → shipped, with no retry. The kaze-dev session reported it, and this session checked the run log and gate record.
