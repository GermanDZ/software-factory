---
judge: spec
verdict: fail
sha: 4736e2e2d618bd684cada6669583d0b24f93037a
step_hash: 39a04210de02
release: v0.3.1-0.20261210132326-9a7f6c39a725
model: opus
effort: medium
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | no | AC-1 |
| 2 one session's worth | yes | one change to the session's arguments in `internal/runner/runner.go` and a test on the fake `claude`'s arguments |
| 3 scope in and out | yes | Scope: the arguments in; the OS sandbox (T-126) out |
| 4 no open call | no | Scope ("`CLAUDE.md` still loads"), Notes |
| 5 within the vision | yes | the runner is in vision.md's "In scope" |

## Findings

- 1 testable from outside, AC-1: "names the setting sources it loads" holds for any list, `--setting-sources user,project` included, so the title's "not the operator's" settings has no criterion; AC-2 covers only the project file. Rewrite AC-1 to say which sources the arguments name: e.g. "the arguments carry `--setting-sources` naming none of `user`, `project`, `local`, and `--strict-mcp-config`", or name the one source kept.
- 4 no open call, Scope and Notes: the item keeps `CLAUDE.md` loading but does not say how once the `project` source is dropped (in the Agent SDK, `CLAUDE.md` loads only with the `project` source; whether the CLI's `--setting-sources` does the same is unverified). Which sources the runner passes, and what the build does if `CLAUDE.md` stops loading (keep `project` and override its permissions with `--settings`, or give `CLAUDE.md` to the session another way), is a call the build would reopen. Draft it in Notes, with the check the build runs against the installed CLI first, as the Notes already do for the allow rule.

The Why cites `internal/runner/runner.go:1381-1409` and `:1553-1556`; on this branch the arguments are built at `runner.go:1719-1743` and the adapter-from-base comment is near `:1972`. A rewrite may refresh them.
