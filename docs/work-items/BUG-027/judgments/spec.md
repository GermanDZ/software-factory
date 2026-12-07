---
judge: spec
verdict: pass
sha: 35a8dd7cb8094f28c582af84a20990e50c6e2184
step_hash: 39a04210de02
release: v0.3.1-0.20261207110800-9909983e9202
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | AC-1 is a `git commit`'s failure and output under `testgit.Env()` (git 2.56 prints "Author identity unknown" when `user.useConfigOnly` refuses a guess); the test should clear `GIT_AUTHOR_*`, `GIT_COMMITTER_*` and `EMAIL` in its command so "every machine" holds. AC-2 is `make check`'s result under that config, naming the four tests the release run failed. AC-3 is marked `[tried]` with how to try it: only a pushed tag on GitHub's Ubuntu runner reaches it, which no test in the repository can. |
| 2 one session's worth | yes | One config line, one test, the fixtures `make check` then names, two doc lines; Notes record a fallback (identity in `Config`, superseding D-104's consequence) if the fixture count outgrows a session. |
| 3 scope in and out | yes | Scope lists `testgit.Config`, the fixtures, `docs/gotchas.md` and `docs/architecture/development-view.md`; leaves out the engine's commits in real repositories (D-104) and both workflows. |
| 4 no open call | yes | Notes draft the decision (`useConfigOnly` and per-fixture identity over an identity in `Config`) with its reason and the fallback, including how AC-1 changes under it. |
| 5 within the vision | yes | Test environment and the release of the engine; keeps D-104 and D-022; touches nothing in `docs/vision.md`'s scope. |
