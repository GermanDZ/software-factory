## Summary

`factory pr` puts `ship-notes.md` in the pull request template's place when the notes hold every `## ` heading of it, and otherwise keeps the template as written and says under Not checked that the ship session did not fill it, naming the headings the notes lack. The ship step now tells the session to read the template from the head and fill it in `ship-notes.md`: every section, the checkbox groups by the template's own rules, and a section of owed checks (D-149).

The tests verdict held for this head: no commit outside `docs/work-items` since e259b86, so `/code-review` and the acceptance reviewer did not run. The merge of origin/main was a no-op (offline; the fetch could not reach the forge).

## Not checked

- Pre-existing: `templatePaths` (`internal/tools/pr.go:31`) leaves out `docs/PULL_REQUEST_TEMPLATE.md` and the `.github/PULL_REQUEST_TEMPLATE/` directory of several templates that GitHub also reads, so a repository keeping its template there gets no template in the body and no instruction to fill it. Left: it predates this item, and choosing among several templates needs its own call; filed as T-084
- Nit: whether the session ticked the right box is not checked by `pr`, by design (D-001, D-149 §2); a repository that wants the rule enforced writes its own check.
- Nit: cmd/factory/prtest/template_test.go:13: the helpers `riskTemplate`, `filledNotes`, `templateHeadings`, `notCheckedOf` and `countLines` lack a `tmpl` prefix. Left: no name collides today, and a fix outside `docs/work-items` would send the branch back to the tests judge for a rename.
- Nit: docs/architecture/development-view.md:117: the dependency paragraph omits that `steps`' tests import `tools`. Left: a wording nit; a fix would send the branch back to the tests judge.
