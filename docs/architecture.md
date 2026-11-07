# Architecture

How the engine is built: its packages, the path one step takes through them, the files it reads and writes, the rules that keep it honest, and where to add things. [design.md](design.md) says why; this says what and where.

## Packages

```
cmd/factory          the CLI: flags, commands, output
internal/adapter     reads a repository's .claude/factory.yml and fills defaults
internal/items       reads work items (frontmatter) from a directory or a git ref; sorts them
internal/state       derives each item's state from git and the forge; the graph lives here
internal/brief       renders one step for one item: text, item, plan, cited decisions
internal/runner      starts claude -p sessions, judges them by state, retries, logs
steps/               the step library (embedded *.md) and the skill generator
skills/, agents/     the plugin's skills (generated) and agents (hand-written)
```

Dependencies point one way: `adapter` and `items` know nothing of the rest; `state` uses both; `brief` uses `state` and `steps`; `runner` uses `brief`, `state`, `steps` and `adapter`; `cmd/factory` wires them. `steps` depends only on `yaml` and `text/template`, and its tests import `state` to check the graph.

## One step, end to end

`factory step T-7` does this:

1. **Adapter.** `loadAdapter` takes `--config`, else the adapter as `origin/main` holds it, else the file in the checkout. Reading it from the base means a change to the adapter takes effect when it merges, like everything else the engine reads.
2. **Engine.** `state.New` reads every item from the base ref in one `git cat-file --batch`, lists local and `origin/` branches, and overlays on each item the version its own branch holds. Nothing is read from a working tree.
3. **State.** `Engine.Of` finds the item's branch (`branchFor`: the id a whole segment of the name, remote before local unless the local one is strictly ahead), asks the forge for its pull request, then walks the switch in `Of` to one of the names in `state.Names()`. `Missing` lists the criteria no test file on the branch names; `Waiting` lists dependencies not done.
4. **Brief.** `brief.Build` picks the step the state says is next (or `--step`), renders its body with the adapter's commands, merge rule and forge, then appends the item, its plan, the items and decisions they cite (first mention first, up to `MaxDecisions` copied in full), and the `read_first` list. Which parts appear is the step's `reads` list.
5. **Worktree.** `runner.worktree` reuses `../<repo>-worktrees/<ID>`, or creates it on the item's branch, or detached at the base when no branch claims the item yet.
6. **Session.** `runner.claude` runs `claude -p --output-format json` with the step's `model` and `effort` as `--model` and `--effort`, the adapter's permission mode and budget, `--plugin-dir` pointing at this checkout, and the brief on stdin. Its stdout and the prompt are kept under `.git/factory/sessions/`. `checkSession` keeps the adapter from widening what a session may do: the permission mode must be one Claude Code supervises, and an `allowed_tools` rule is passed only when it is a scoped `Bash(<cmd>:*)` for a command on `runner.SafeCommands` (make, go, git, npm and the like) or one the operator named with `--allow-cmd`; other rules are dropped with a log line, never fatal.
7. **Judgment.** A fresh engine re-derives the state. If it is one of the step's `to` states the step advanced. Otherwise the runner resumes the same session with `retryPrompt`, which names the state read, the branch, the missing criteria and the notes, up to `session.retries` times (default 3), then records the item as stuck.
8. **Log.** One JSON line per attempt goes to `.git/factory/runs.jsonl` (`runner.Entry`). It is never committed and never read back as state.

`factory run` repeats this: in-flight items whose next step is a skill first, in the adapter's order, then the next ready item; an item that sticks is skipped for the rest of the run; `--max` and `--budget` bound it.

`factory inception <brief.md>` renders the one project-scope step in the main checkout and afterwards checks that `origin/main` holds an adapter and at least one item.

## What the state reads

| Input | How | Where in code |
|---|---|---|
| Item frontmatter | `git cat-file --batch` at the base; the branch's own version overlaid | `items.LoadRef`, `state.overlayBranches` |
| The item's branch | `git for-each-ref refs/heads refs/remotes/origin`, matched by `(^|/)<ID>(-|$)` | `state.branchFor` |
| Local ahead of remote | `git merge-base --is-ancestor` and `rev-list --count` | `state.ahead` |
| The plan and its owner questions | `git show <ref>:<items_dir>/<ID>/plan.md`, the `## Owner questions` section | `state.exists`, `state.openQuestions` |
| Work on the branch | commits beyond the base that touch anything but `items_dir` | `state.hasWork` |
| Criteria named by tests | `git grep -E '<ID> AC-n([^0-9]|$)' <ref> -- <test_globs>` | `state.missing` |
| The pull request | `gh pr list --head <branch> --state all --limit 1`, or nil offline | `state.GitHubPR`, `PRLookup` |

A criterion counts as named when the id and criterion appear together in a test file; a word boundary keeps `AC-1` from matching `AC-10`. The engine cannot tell a declaration from a comment; that is the reviewer's job (`agents/sf-ac-reviewer.md`).

## The graph

The nodes are the constants in `internal/state/state.go`; the edges are the steps' `from` and `to` lists, and `nextStep` maps each node to the skill, `merge` or `owner` that moves it on. `steps.TestStepsMatchTheGraph` fails when a step names a state the engine does not derive, or the engine names a skill with no step file. The picture is in [design.md](design.md#the-graph).

## Files and formats

**The adapter**, `.claude/factory.yml` (`adapter.Adapter`). Defaults in `adapter.defaults`:

| Field | Default | Used by |
|---|---|---|
| `items_dir` | `docs/work-items` | items, state, brief |
| `base` | `origin/main` | everything that reads git |
| `test_globs` | none (required for `built`) | `state.missing` |
| `order` | `[priority, id]` | `items.Sort`, `next`, `run` |
| `skip_plan_kinds` | `[bug, chore]` | `state.next` |
| `commands` | none | brief (`{{cmd "name"}}`), the skills' prose |
| `decisions` | none | brief: a directory of `D-NNN.md`, or one file with `## D-NNN` headings |
| `read_first` | none | brief |
| `merge` | `owner` | the ship step's last line (`brief.mergeRule`) |
| `forge` | `github` | state (`done` with no forge waits for the base), the ship step |
| `session.*` | `permission_mode: auto`, `retries: 3`, worktrees `../<repo>-worktrees`; `allowed_tools` filtered by the safe list | runner |

**A step**, `steps/<name>.md` (`steps.Step`): frontmatter `step`, `skill`, `description`, `argument_hint`, `model`, `effort`, `scope` (item or project), `from`, `to`, `reads`, `source`, `judgment` (3 to 8 bullets); the body is a Go template over `steps.Ctx` with the functions `cmd` and `merge`. `steps.parse` rejects a file that breaks these rules.

**A skill**, `skills/<skill>/SKILL.md`: `Step.SkillFile` rendered with `steps.SkillCtx`, where the item is `$0` and the commands are named in prose. Regenerate with `go test ./steps -update`; `TestSkillsInSync` fails on drift.

**A work item**, `<items_dir>/<ID>.md` (`items.Item`): frontmatter `id`, `title`, `status`, `kind`, `priority`, `milestone`, `depends_on`, `acceptance` (strings starting `AC-n`). Its plan is `<items_dir>/<ID>/plan.md`; the engine reads only its `## Owner questions` section (anything but "None" means the item waits on the owner). With `forge: none`, the ship step writes `<items_dir>/<ID>/shipped.md` in place of a pull request.

**The run log**, `<git common dir>/factory/runs.jsonl` (`runner.Entry`): time, item, step, attempt, model, session id, turns, cost, seconds, from, reached, outcome (advanced, retry, stuck), missing, error, worktree. Beside it, `sessions/<time>-<item>-<step>.json` and `.prompt.md` keep each session's output and input.

## Rules the code keeps

These are the invariants; a change that breaks one records a decision first.

1. **Read from git, never from a working tree.** Every input comes from a ref. An uncommitted edit changes nothing (`state_test.go`, "an uncommitted edit in the checkout changes nothing").
2. **Derived, never stored.** The engine keeps no database and no status file. Stopping it loses nothing; a session that works by hand moves the same states.
3. **No checks, gates or fences of its own.** The engine reads the repository's tests and the forge. The adapter names the commands; the engine's state function never runs them (D-001).
4. **A step is judged by state, not by its report.** The runner ignores the session's `result` text except to log it (D-003).
5. **Steps are the single source.** Skills are generated; `factory brief` renders the same body (D-002).
6. **The plugin ships the process; a repository holds one adapter.** No step text is copied into an adopting repository.
7. **Optional.** Any skill runs by hand, and a repository without the binary still has the skills.

## Where to add things

- **A new step.** Add `steps/<name>.md` with valid frontmatter. If it is a node of the item graph, add its skill to `nextStep` in `state.go` and list its `from` and `to` states. Run `go test ./steps -update` to generate the skill, then `make check`. A project-scope step (like inception) gets its own `factory` command in `cmd/factory` and a `runner` method.
- **A new state.** Add the constant, add it to `state.Names()` and `nextStep`, derive it in `Engine.Of`, draw it in design.md's graph, and cover it in `state_test.go`.
- **A new forge.** Implement `state.PRLookup` and choose it in `cmd/factory` from the adapter's `forge`; teach `brief.mergeRule` and the ship step's template what changes.
- **A new adapter field.** Add it to `adapter.Adapter` with a default in `defaults()`, document it in the table above, add it to `examples/*.yml` and to the inception step's template.
- **A new part of the brief.** Add a key for the step's `reads` list and a block in `brief.Build` guarded by `wants(st, key)`.
- **A new CLI command.** Add a case in `cmd/factory/run`; keep the read-only commands free of side effects on the repository they read.
- **A deterministic tool** (D-007, once T-011 lands). Implement it in `internal/tools`, register it, and call it from a step with `{{tool "name"}}` or list it in the step's `before:` or `after:`. A repository swaps it with `tools:` in its adapter; an executable `factory-tool-<name>` on the path is picked up without code.

## Known limits

- `origin/main` is hardcoded where the adapter's `base` should be used: `loadAdapter` in `cmd/factory/main.go` and the render and check in `runner.Inception` (BUG-001).
- One item file with broken frontmatter fails every command, since `items.LoadRef` returns the first error (BUG-002).
- The plugin directory is found only when the binary runs from `bin/` inside this checkout, or `FACTORY_PLUGIN_DIR` is set (T-005).
- The forge is asked once per in-flight item on every `status`; a repository with many open branches pays one `gh` call each.
- A criterion named only in a comment counts as named. The acceptance reviewer and the repositories' own conformance tests catch that.

## Testing

Tests build a real git repository in a temp dir with a bare `origin`, so refs are read exactly as in a clone (`state_test.go`, `brief_test.go`). The runner test replaces `claude` with a shell script that moves the repository on the second attempt, proving the runner judges by state (`runner_test.go`). `steps` tests keep the skills and the graph in sync. `tools/process` holds this repository's own conformance test: every item parses, its id matches its file, and every criterion of a done item is named by a test. `make check` runs gofmt, vet, the tests and the build; CI runs the same.
