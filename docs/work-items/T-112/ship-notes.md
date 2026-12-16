# T-112 ship notes

## Summary

`factory verdict` writes and commits the tests judge's verdict from the judge's JSON answer; the tests judge step lists `after: [verdict, push]` and commits nothing. The tests judge passed this head's code (f3fdd7b) with no findings, and no commit outside `docs/work-items` has landed since, so no `/code-review` ran in ship. The branch changes `steps/judge-tests.md`, a `checks:` path, explained by D-205.

Test plan: merged origin/main cleanly, `make check TEST_P=8 TEST_PARALLEL=8` green at the merged head.

Gotchas: a judge's answer file is removed by the tool whether it writes or refuses, so a refused answer must be written again.

## Not checked

- Important (left by choice): `factory verdict` writes a `fail` answer with no Important finding (its `## Findings` reads `- no findings`) and a `pass` that lists Important findings as given. The review asked the tool to refuse both; D-205 §3 keeps that check out of the tool, since matching the verdict to its severities is the judge's rubric, not the tool's (D-001). The judge step still says to fail exactly when an Important finding stands.
- Pre-existing: every after tool the runner runs with the operator's environment (`push`'s fetch, `gate`, now `verdict`) runs git in a worktree whose shared `.git/config` the session before it could edit, so a planted `core.fsmonitor`, `filter.*` driver or `core.sshCommand` would run there. `verdict` turns hooks off as `push` does; hardening every tool's git against repository config is its own item, not this one's.
