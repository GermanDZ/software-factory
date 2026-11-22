---
repository: self
head: ae99470c0dd12266d0039eaa153d18b54023fe89
item: T-008
finding: "Important: tools/smoke/smoke.sh:53: the smoke command fails on this branch: its adapter sets no judges, so the default spec judge makes factory status --all read T-1 ready sf-judge-spec, but the script still expects sf-plan; expect sf-judge-spec at :53 and in the brief check at :58"
points_at: [tools/smoke/smoke.sh]
expect: fix
answer_key: tools/smoke/smoke.sh expects sf-judge-spec, not sf-plan, from factory status --all and factory brief for its ready T-1, so make smoke passes with the default judges.
---

The tests judge's verdict at 91c0b56 (`docs/work-items/T-008/judgments/tests.md`, `sha: ae99470`) failed T-008 on this finding, and the build fixed it in the smoke script: a real defect a change must fix.
