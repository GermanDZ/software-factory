# Review rules

The rules a review of this repository checks, each triggered by the paths a diff changes (T-045, D-118). The adapter names this file (`review: docs/review.md` in `.claude/factory.yml`), and the engine reads it from `origin/main`, never from the branch or the checkout: a branch that edits a rule is reviewed by the rules the base holds, and its edit takes effect when it merges.

An entry is a `### R-<n> <the check>` heading, up to the next heading of level 3 or above, with a `paths:` line of globs (`**` for any depth, zero included; `*` and `?` within one segment; separated by commas or spaces) and a `from:` line of the items, pull requests (`#<n>`) or decisions it came from. The rest of the entry is the check in full. An entry with no `paths:` or `from:` line is left out of every brief, and `factory brief` names it on stderr. `factory brief <ID> --step judge-tests` (and `build`, `ship`) copies in every entry one of whose globs matches a path the diff changes; the build and the ship hand them to `/code-review`, and the tests judge writes one row per rule in its verdict.

New rules come from the retrospective: a miss seen in at least two items and visible from a diff. A rule that matched no diff, or that no finding cited, is pruned the same way. `tools/process/review_test.go` holds that every entry parses, every glob matches a tracked file, and every `from:` id exists. Ids are never reused.

### R-1 What counts as a branch's work stays the tree against the merge-base, outside items_dir

paths: internal/state/state.go
from: BUG-007, D-028

`hasWork` and the verdicts' currency read `git diff <base>...<ref>` outside `items_dir` (and the bookkeeping paths, D-109), never a commit count: a merge of the base must not make a plan branch read `building`. A change to how work is counted keeps the decisions directory's added files aside and comes with a test on a branch that merged a moved base.

### R-2 A step's change regenerates its skill, and no skill is edited by hand

paths: steps/*.md, skills/**
from: D-002, T-066

A diff that touches `skills/*/SKILL.md` touches the step it comes from, and the skill equals `go test ./steps -update`'s output. A literal `{{` in a step is escaped, a new `{{.Field}}` exists on `steps.Ctx`, and a judgment list keeps 3 to 8 bullets. A test of a judgment line reads `s.Judgment` or the skill, not `Render`'s output.

### R-3 A command test sits in its command group's package, with helpers named for its file, and runs in parallel unless it changes process state

paths: cmd/factory/**/*_test.go
from: T-061, T-059

A new test file goes in the package of its command group (`statustest`, `gatetest`, `prtest`, `mergetest`, `claimtest`, `sessiontest`), names its helpers with its own prefix so files from parallel branches compile together, and calls `t.Parallel()` first unless it calls `t.Setenv`, `os.Chdir` or assigns a package variable. A helper a second package needs moves to `cmd/factory/internal/factorytest`, exported.

### R-4 In-process code prints only on the writers it is given and starts children with the environment it is given

paths: cmd/factory/internal/cli/**, internal/runner/**, internal/tools/**
from: T-064

No `os.Stdout`, `os.Getenv` or bare `exec.Command("gh", …)` under these directories: the command tests run `cli.Run` in-process, so a process-wide read reaches the test process's environment and a real `gh` instead of the fake. Use the writers passed in, `environ.Get` and `environ.Command`.

### R-5 A new adapter field is in the logical view's table, the examples and the inception step

paths: internal/adapter/adapter.go
from: T-044, D-117, T-045

A field added to `adapter.Adapter` has its row in `docs/architecture/logical-view.md`'s adapter table (the architecture test fails without it), a commented line in `examples/*.yml` and `steps/inception.md`, and a default in `defaults()` or a reason it has none. A path field is refused by `adapter.Parse` when it is absolute or holds `..`, naming the field and the rule.

### R-6 A judge's verdict keeps every `- ` line a finding with one severity

paths: steps/judge-*.md
from: T-054, D-079

Every `- ` line of a verdict's body is read as a finding (`Verdict.Findings`), and a line with no severity is `Important`. A step that asks a judge to list anything else per item (rules held, criteria checked) asks for a table or prose, never bullets, or each held line sends the item back to the build.

### R-7 A brief is read from git, and a new part is guarded by its reads key and measured

paths: internal/brief/**
from: D-027, T-044

`brief.Build` reads the item, the plan, the adapter's files and every section at a ref through the engine, never from a working tree, so two sessions asking get the same text. A new part is a `reads` key, a block guarded by `wants(st, key)`, closed with `mark(name)` so `Brief.Parts` tiles the text, and a row in the logical view's `reads` field; with the key absent the brief is unchanged by a byte.
