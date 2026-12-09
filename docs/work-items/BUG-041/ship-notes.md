## Not checked

- Pre-existing: a proposed or judged decision on a `docs/D-NNN-judge` branch keeps `sf-judge-owner` or `sf-merge` on a failed lookup (`internal/state/decisions.go:141`), so `factory run` can still start a session on it while `gh` fails. BUG-041's scope is items; D-196's consequences name it, and a follow-up item can extend the same rule.
- Nit: `factory run`'s `--max` end line (`endAtMax` → `nextPick`) does not print the forge-unread items; a pass before it does, once per run, so only a run whose every pass picked something misses the line.
- Nit: the override drops every `sf-` next, `sf-revise-item` and `sf-judge-owner` on the branch included, though neither reads the forge. D-196 §1 chooses that on purpose: with the forge unread, the branch may already be shipped or released, and the engine does not guess which steps are safe.
