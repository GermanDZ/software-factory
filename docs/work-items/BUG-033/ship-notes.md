## Summary

The gate and smoke of `factory gate <ID>` and `factory gate --base`, and the test commands of `factory evidence <ID>` on the head and on the base, now run with `environ.Locked`, the lock a runner session starts with (D-096): no forge or SSH credential, an empty `GH_CONFIG_DIR`, no credential helper, `origin`'s push URL at nothing, and no `GIT_CONFIG_PARAMETERS`. `factory pr`'s `gh` keeps the operator's token. Decision D-202 (proposed).

Cause: `childEnv` (`internal/tools/shell.go:48`) gave every command a tool runs the operator's environment, and `runShell` (`internal/tools/gate.go:113`), `collectEvidence` (`internal/tools/evidence.go:258`) and `fillBase` (`internal/tools/onbase.go:98`) used it for the branch's own commands.

Review: the tests judge passed c9cfe1f and the branch has no commit outside `docs/work-items` since, so `/code-review` did not run again. Test plan: `make check` green at the head after `git merge origin/main` (already up to date). Gotchas: a repository whose gate needs a credential now fails its gate with a clear cause; it needs the adapter list of names D-202 leaves for a later item.

## Not checked

- Nit: internal/tools/shell.go:58: `lockedEnv` makes its directory with `os.MkdirTemp("", …)`, which reads the process's `TMPDIR`, not the command's given environment; harmless, the directory is the tool's own; left.

- Pre-existing: gh's token in the system keyring is not hidden by an empty `GH_CONFIG_DIR`; a locked command that runs `gh` may still authenticate as the operator on a machine that stores it there. Named as a known limit in D-202 and the physical view; out of this item's environment-only scope (T-126 covers isolation).
- Pre-existing: a command can re-enable the global credential helper by unsetting `GIT_CONFIG_COUNT`, or push with an SSH key named on disk or by `GIT_SSH_COMMAND`; the lock is the environment only (D-202's limits).
- Pre-existing: `remote.origin.pushurl` is multi-valued, so a push URL already in `.git/config` stays beside the lock's; the same holds for runner sessions since D-096. A later item.
- Pre-existing: git hooks run by the tools' own git calls (the gate's merge and record commit, the scratch tree's `worktree add`) see the operator's environment; `push` and `merge` already pass `core.hooksPath=/dev/null`, the gate does not. A later item.
- Pre-existing: `commands.worktree`, which `tools.Worktree` runs from the branch's checkout, keeps the operator's environment; not in this item's scope (gate, smoke, evidence), named in D-202's limits.
- Nit: `collectEvidence` makes the locked environment's temporary directory before it knows a command will run, so an unwritable `TMPDIR` fails `factory evidence` even with no test command; left, since a gate on such a machine fails anyway.
