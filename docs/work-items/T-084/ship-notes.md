## Summary

`docs/PULL_REQUEST_TEMPLATE.md` joins the paths `factory pr` and the ship step's brief read the pull request template from. The tests judge passed 6f50cee; no commit outside `docs/work-items` has landed since, so `/code-review` was not run again and the reviewer agent was not started. The base merge was a no-op.

Test plan: `make check`; `TestPRTemplateUnderDocs` (AC-1).

Gotchas: the directory form `.github/PULL_REQUEST_TEMPLATE/` is still not read (out of scope).

## Not checked

- Nit: the several-templates directory form `.github/PULL_REQUEST_TEMPLATE/` is not read; the item's scope leaves it to a decision of its own.
