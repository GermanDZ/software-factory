# T-112 ship notes

## Not checked

- Important (left by choice): `factory verdict` writes a `fail` answer with no Important finding (its `## Findings` reads `- no findings`) and a `pass` that lists Important findings as given. The review asked the tool to refuse both; D-205 §3 keeps that check out of the tool, since matching the verdict to its severities is the judge's rubric, not the tool's (D-001). The judge step still says to fail exactly when an Important finding stands.
- Pre-existing: every after tool the runner runs with the operator's environment (`push`'s fetch, `gate`, now `verdict`) runs git in a worktree whose shared `.git/config` the session before it could edit, so a planted `core.fsmonitor`, `filter.*` driver or `core.sshCommand` would run there. `verdict` turns hooks off as `push` does; hardening every tool's git against repository config is its own item, not this one's.
