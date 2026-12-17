# T-125 ship notes

The item's draft route for `CLAUDE.md`, `--append-system-prompt-file`, was replaced by `--add-dir` with `CLAUDE_CODE_ADDITIONAL_DIRECTORIES_CLAUDE_MD=1` after the code review found that an `@`-import `CLAUDE.md` (kaze's is two imports) reached the session as bare lines; tried on claude 2.1.351, D-216 §2. AC-3 allows either ("the text there or the file named for loading").

Ship summary: the branch merged origin/main cleanly (already up to date). The tests judge passed 380dd00 and no commit outside `docs/work-items` came since, so `/code-review` and the acceptance reviewer did not run here. The judge's one nit (D-216's title still says "prompt file"; retitle when a later decision touches it) is left.

Test plan: `make check`.

Gotchas: none new.

## Not checked

- Nit: docs/decisions/D-216.md:1: the title still says `CLAUDE.md` "reaches it as a prompt file", the draft route that §2 rejected for `--add-dir`; retitle it when a later decision touches it. Left: a title only.


- Important: dropping every setting source also drops the operator's and the repository's deny rules, hooks (kaze's `Stop` hook), `sandbox` and `autoMode` settings for runner sessions, not only their allow rules. Left as the item's scope chose it; written as D-216's consequences, with an operator-named `--settings` file as the follow-up, and T-126 for the sandbox.
- Important: `apiKeyHelper` and settings `env` (a Bedrock or Vertex provider) no longer reach a session; an operator who sets the provider there exports the variables instead. Written in D-216; OAuth and `ANTHROPIC_API_KEY` were tried and work.
- Important: under `permission_mode: dontAsk` or `default`, a settings allow rule for `Edit`/`Write` was the only way to let a print-mode session edit, and `session.allowed_tools` takes only `Bash(<cmd>:*)`. This repository and kaze run `auto`, tried to edit and run commands with no setting source; another mode needs the adapter to take file tools, a later item (D-216).
- Nit: whether a project allow rule widens a `-p` session in a directory the operator once trusted interactively was not tried, since that means editing the operator's `~/.claude.json`; in an untrusted directory the CLI ignored the rule (D-216 §3). The criteria hold either way.
- Nit: a branch's `CLAUDE.md` link or `@` import can name a file outside the worktree and the CLI loads it into the session's memory, as the `project` source did before T-125; the session can read that file with its own tools anyway, so confining it is T-126's (OS sandbox). A branch-planted `.claude/skills/` skill was tried and does not load (D-216 §2).
