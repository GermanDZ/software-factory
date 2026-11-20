## Not checked

- Nit: internal/tools/pr.go: a passing verdict's every `- ` or `* ` body line is carried, not only those under `## Findings` (the review's finding); left: `Verdict.Findings` reads the whole body for every judge since D-017 §4, the judge step keeps everything else in tables, and `docs/gotchas.md` says so; narrowing it to one section would change the refuted notes and the spec judge too.
- Nit: docs/decisions/D-122.md: the id was taken with `factory next-id D` while the fetch failed (no credentials in this session), so it counts only what this clone has; the ship's fetch shows whether another clone took D-122 meanwhile.
