# T-041 plan: Sessions started by factory step and factory run hold no forge credentials; the session commits in its worktree, and the runner's tools do every push and forge call

## Owner questions

None.

## Answers taken

- **Inception loses its credentials too** (the item's first owner question; agent's choice, decision A §5 below). It tightens what a session may do and changes no scope, so it is not a D-005 case. The session commits in the new repository, and the runner pushes `HEAD:<base>` after it, before its existing check (`runner.Inception`'s `ok`). The item's recommendation stands: one exception would be read as the pattern.
- **Ship is not split off into a follow-up item** (the item's second owner question; agent's choice). The item's condition for splitting was "if the plan's stages run past one session". The stages below give ship a stage of its own (stage 3), so no stage runs past one session. Every AC stays in T-041, and the item ships stage by stage (D-042 §3: an open pull request whose criteria are not all named reads `shipped`). Splitting would mean editing the item's acceptance list, which the spec judge has passed.
- **How the session is denied credentials**: the item's draft, written as decision A, with two additions (agent's choice). `GH_CONFIG_DIR` points at an empty directory, and `credential.helper` is reset to empty through `GIT_CONFIG_COUNT`. Without these, `gh` still reads the operator's stored token (hosts.yml or the keychain), and git's credential helper (osxkeychain, `gh auth git-credential`) still answers for any HTTPS URL, whatever `GH_TOKEN` says.
- **`--allow-cmd gh` no longer reaches runner sessions**: the item's draft, as decision B (agent's choice). It supersedes D-071 §5 and the T-035 AC-2 tests that pass `Bash(gh pr merge:*)` through.
- **A failed after-tool push is reported, and the state decides** (D-047 §3), as decision C. One change from the item's draft (agent's choice): no `push` in `before:`. A before push on `build` would push a refuted build's unpushed fix, which breaks AC-3's "the fix stays local until ship's gate" (D-024 §4). A later after push carries the earlier commits anyway, since it pushes the whole branch.
- **`factory adopt` keeps its credentials**: the item's draft, as decision D (agent's choice).
- **The merge is a runner tool**: the item's draft, as decision E (agent's choice). It supersedes D-071 §1 in part.
- **Review-thread replies are a file in the worktree** (AC-7), as decision F (agent's choice: the path and the format).
- **Briefs and skills render from one body through a new `Ctx` field**, as decision G (agent's choice). AC-4 needs the brief to drop `factory claim`, push and `gh` lines while the hand-run skill keeps them, and today nothing in `steps.Ctx` tells the two apart.

## Facts

Each checked against the code at `1c2f930`.

- `runner.claude` builds the session's argv. It passes one `--allowedTools` per rule `checkSession` keeps, and `--disallowedTools "Bash(gh pr merge:*)"` only when `merge` is not `self`. It sets `cmd.Dir`, `Stdin`, `Stdout` and `Stderr`, but never `cmd.Env`, so the session inherits the operator's whole environment (`internal/runner/runner.go:1036-1073`, `:1134-1137`).
- `SafeCommands` includes `git`, and `checkSession` keeps any scoped rule whose first word is on it or on `--allow-cmd` (`internal/runner/runner.go:1143`, `:1149-1166`). This repository's adapter allows `Bash(git:*)`, `Bash(gh pr merge:*)`, `Bash(gh pr view:*)` and `Bash(gh pr checks:*)`, and its comment says gh is kept with `--allow-cmd gh` (`.claude/factory.yml:62-65`). `--allow-cmd` is parsed at `cmd/factory/main.go:66` and handed to the runner at `:89`.
- Five callers share `runner.claude`: `Step` (`internal/runner/runner.go:363`), `Inception` (`:852`), `file` (`:959`, used by `factory file` and by the inbox's `fileIssue`, `internal/runner/inbox.go:187`), `Retro` (`internal/runner/retro.go:71`) and adopt (`internal/runner/adopt.go:100`). Adopt is the named exception, so `claude` needs a way to tell which kind of session it starts.
- `item` and `retro` are project steps: `brief.Build` refuses them for an item (`internal/brief/brief.go:85`), and they run only through `factory file`, the inbox and `factory retro`. **AC-3's "a filing … from `factory step`" has no such path in the code.** A filing comes from `factory file` or from the inbox under `factory run` (`runner.fileIssue`). The build tests both of those for AC-3.
- `runner.Step` runs `st.Before` once, before the worktree is made (`internal/runner/runner.go:283-345`). It runs `st.After` after every attempt's session and before the state is read again; a failure's error is joined into `entry.Error`, and its runs go into `entry.Tools` (`:406-415`). `runTools` resolves each name through the registry with the item's id only (`:503-545`), and `tools.ItemTool` accepts only built-ins (`internal/tools/registry.go:87-98`). The built-ins are `noop, next-id, new, claim, done, gate, evidence, pr` (`internal/tools/registry.go:117`).
- `File`/`file`, `Retro` and `Inception` run no tools, and their run-log entries have no `Tools` (`internal/runner/runner.go:904-977`, `internal/runner/retro.go:35-97`, `internal/runner/runner.go:825-902`). Each judges the session by what reached origin after a fetch: `filed` → `pushedFor` (`runner.go:979-1034`), `newRetro` on `refs/remotes/origin/docs/retro-<day>` (`retro.go:38`, `:100`), and inception's `ok` reads the adapter at `refs/remotes/<base>` (`runner.go:863-883`). So a runner push must happen between the session and those checks.
- Only `plan` lists `before: [claim]` today; no step lists `after:` (`steps/*.md` frontmatter). Build, judge-spec and revise-item tell the session to run `{{tool "claim"}}` (`steps/build.md:23`, `steps/judge-spec.md:24`, `steps/revise-item.md:23`), and so does plan (`steps/plan.md:24`). judge-questions says a pushed branch is the claim (`steps/judge-questions.md:28`).
- Steps that tell the session to push or call the forge today:
  - `steps/item.md:70-71`: `git push -u origin docs/<ID>-file` and `gh pr create`.
  - `steps/plan.md:58`, `steps/revise-item.md:45`, `steps/judge-spec.md:82`, `steps/judge-questions.md:86`: commit and push.
  - `steps/judge-owner.md:85-87`, `:109`, `:139`, `:158`: push `docs/<ID>-judge` or the item's branch, and `gh pr create --fill`.
  - `steps/retro.md:58-59`: push `docs/retro-<date>` and `gh pr create`.
  - `steps/inception.md:85-86`: `git push origin HEAD:{{.BaseBranch}}`.
  - `steps/merge.md:24-38`: `gh pr view`, `gh pr merge`, `git fetch`.
  - `steps/build.md:51-55`: `gh api graphql` `addPullRequestReviewThreadReply`.
  - `steps/ship.md:27-102`: `factory gate`, `evidence`, `done` and `pr` in-session, and `{{merge}}`.
  - `steps/judge-tests.md:142` and `steps/build.md:85` already say don't push.
- `steps.Ctx` has no field that tells a runner brief from a hand-run skill (`steps/steps.go:126-148`). `{{tool …}}` renders through `Ctx.Tool` or `factoryTool` (`:160-165`).
- **The forge interface has no merge.** The item says D-007 §3's interface "already has merge", but `tools.Forge` is `Prepare`/`Publish` only, and its comment says "Merging is not here: the merge rule is the session's and the owner's (D-004)" (`internal/tools/forge.go:27-34`). D-071 §1 makes the merge a session's. The merge tool adds the method (decision E).
- Reusable pieces: `tools.PushSHA(dir, remote, sha, branch)` and `tools.OpenPR(dir, forge, Shipment)` exist for the dashboard (`internal/tools/steer.go:88`, `:102`). `github.gh` runs `gh` with `childEnv` (`internal/tools/forge.go:200-215`, `internal/tools/shell.go:48-63`). `Engine.Ref` names a decision's `docs/D-NNN-judge` branch, local or remote (`internal/state/state.go:477-481`, `internal/state/decisions.go:112-115`).
- `factory gate` fetches the base's remote, merges, and pushes nothing (`internal/tools/gate.go:23-28`, `:146`, `:228`). `done` commits locally and never pushes (`internal/tools/done.go:12`, `:42`). `pr` pushes and publishes, which posts `factory/gate` on the pushed sha (`internal/tools/pr.go:118`, `internal/tools/forge.go:78-95`). `claim` fetches and pushes (`internal/tools/claim.go:69`, `:97`, `:173`). `next-id` fetches but falls back to what the clone has when the fetch fails (`internal/tools/nextid.go:52-56`). **So without credentials, the only in-session tool that fails is `gate`, on its fetch.** Ship's gate must move to the runner (stage 3).
- The engine reads a local branch that is strictly ahead of its remote (gotchas, "The engine reads git"). A decision's judge branch counts when it is local too (`internal/state/decisions.go:115`). **So an after push that fails does not loop a judge on this clone**: the verdict is read from the local branch. Only other clones and the forge miss it. That is weaker than the item's Risk note says.
- A review thread counts as answered when its last comment's first line is a `factory:` answer (`state.Answer`, `internal/state/state.go:913-922`). The engine reads this only from the forge, so a reply in a file counts once the replies tool posts it.
- Existing tests whose fake `claude` pushes, all of which break once stage 4 points `origin`'s pushurl at nothing:
  - `internal/runner/`: `runner_test.go` (5 pushes), `around_test.go`, `apierror_test.go`, `file_test.go`, `pace_test.go`, `mergeself_test.go`, `retro_test.go`, `spec_test.go`, `tokens_test.go`.
  - `cmd/factory/`: `file_test.go`, `inbox_test.go`, `retro_test.go`.
  - `adopt_test.go` in both packages also pushes, but stays as it is (decision D).
  - `TestMergeSelfPermissions` asserts the opposite of AC-1 under `merge: self` (`internal/runner/mergeself_test.go:59-86`).
  - `cmd/factory/mergeself_test.go:247` asserts that the ship brief says `gh pr merge --merge`.
- The fake forge used for ship is `shipFakeGH`, with `shipGH` (`cmd/factory/ship_test.go:804`, `:917`), plus `cmd/factory/mergeself_test.go:12-21`, which answers `api graphql` with no threads. The review-thread fakes are in `cmd/factory/review_threads_test.go`.
- Docs that stage 4 makes stale:
  - `docs/architecture/physical-view.md:65`: the "Merging" trust-boundary line.
  - `docs/architecture/process-view.md:110`: the sequence step "C->>W: edits, commits, pushes".
  - `docs/architecture/process-view.md:226`: "Moving ship's gate, evidence and pr to `after:` needs a design … (a later item)". Stage 3 makes this one stale.
  - `docs/gotchas.md:135-136`: `factory file` and `factory retro` need `--allow-cmd gh`.

## Stages

Stages merge in order. The credentials are removed last (stage 4), so that every push has a runner tool before any session loses the means to push. Each stage rewrites the fake `claude` of the steps it moves so the fake commits only. That keeps stage 4 to the denial itself.

**Extension points used**: a step's `before:`/`after:` (process view, "Where new runtime pieces plug in"), and built-in tools in `internal/tools` (`builtIns`, `tools.ItemTool`).

**Invariants kept**:
- Judge after, by state (D-003).
- The engine runs no repository command.
- One session per item, in its own worktree.
- The run log is append-only.
- Every tool reports and never grades (D-001, D-007 §1).
- The adapter cannot widen permissions (physical view).

### Stage 1: pushes and pull requests move to runner tools (AC-3, AC-3b, AC-3c)

Adds:
- Built-in tool `push <ID>` (`internal/tools/push.go`). It pushes the branch that `Engine.Ref` names for the item or decision, `refs/heads/<b>:refs/heads/<b>`, with no force. It does nothing, and says so, when the remote already has that sha. It refuses a branch that is the base's own (decision C §2).
- Built-in tool `open-pr <ID>` (`internal/tools/openpr.go`). It opens a pull request for that branch through `tools.OpenPR` when none is open, titled from the last commit. With `forge: none` it does nothing and says so.
- Exported helpers for branches no item names, used by retro: `tools.PushBranch(dir, remote, branch)` and the `OpenPR` that already exists.

Changes:
- `after:` lists:
  - `plan`, `revise-item`, `judge-spec`, `judge-questions`: `[push]`.
  - `judge-owner`: `[push, open-pr]`. `open-pr` opens a pull request only for a `docs/D-NNN-judge` branch, and is a no-op on an item's branch, where the ship opens one.
- `before: [claim]` on `build`, `judge-spec` and `revise-item`. `judge-questions` starts from `questioned`, which is always claimed, so it gets none.
- `runner.file`, `runner.Retro` and `runner.Inception` run the push, and the pull request where the brief used to ask for one, between the session and their origin check. Each records them as `Tools` on its entry and joins a failure into `error` (AC-3c):
  - `file` finds the new id from the engine's local overlay and runs `push` and `open-pr` with that id.
  - `Retro` pushes `docs/retro-<day>` from `r.Root`'s local branch and opens its pull request.
  - `Inception` pushes `HEAD:<base>`.
- Step bodies `item`, `plan`, `revise-item`, `judge-spec`, `judge-questions`, `judge-owner`, `retro` and `inception` say "commit; the runner pushes after the session" under the new `Ctx` flag (decision G). The hand-run skill keeps the push and `gh pr create` lines. Run `make skills`.
- The fakes in `internal/runner/{file,retro,spec,around,tokens,pace,apierror}_test.go`, `runner_test.go`'s claim, and `cmd/factory/{file,inbox,retro}_test.go` commit only.

Leaves alone: build, judge-tests, ship and merge; `runner.claude`; adopt.

Tests reach the system through a fake `claude` on `PATH` that commits in its worktree and exits, a local bare origin, and `shipFakeGH`-style fake `gh` for the pull requests:
- `T-041 AC-3`, a table over plan, revise-item, judge-spec, judge-questions and judge-owner through `runner.Step`, and `factory file`, the inbox and `factory retro` through the binary: `git ls-remote` of the bare origin shows the session's commit on its branch. Build and judge-tests through `runner.Step`: the origin's refs are unchanged.
- `T-041 AC-3b`: with `forge: github`, the fake `gh`'s log holds a `pr create` for `docs/<ID>-file`, `docs/D-NNN-judge` and `docs/retro-<day>`.
- `T-041 AC-3c`: the run log entry's `tools` lists `push` (and `open-pr`). With an origin whose `pre-receive` hook exits 1, `error` names `push`, and the outcome is what `factory state` reads.

### Stage 2: review-thread replies through a runner tool (AC-7)

Adds:
- Built-in tool `replies <ID>` (`internal/tools/replies.go`). It reads `<items_dir>/<ID>/replies.json` in the item's worktree (decision F) and posts each reply through `gh api graphql addPullRequestReviewThreadReply`, skipping a thread whose last comment is already that reply (so a rerun posts nothing twice). It then removes the file when git does not track it. With no file it prints `replies: none` and exits 0.

Changes:
- `build` gains `after: [replies]`.
- `steps/build.md`'s `commented` paragraph: under the runner flag, write the replies file and don't run `gh`. The skill keeps the `gh api graphql` line.
- The `forgeRule` sentence "anything you read with `gh`" stays, since the hand-run skill still uses `gh`.

Leaves alone: the engine's thread lookup (`state.reviewed`), and ship.

Test, `T-041 AC-7`, in `cmd/factory/review_threads_test.go`'s setup: a `commented` item, and a fake `claude` that commits a fix and writes the replies file, with a fake `gh` that logs its argv and fails any call the session makes. After `factory step`, the fake `gh` log holds one `addPullRequestReviewThreadReply` per thread, issued by the runner (the session's call log is empty), and the run log's `tools` has `replies ok`. A second case has no file: no `gh` mutation, `replies ok`, and no `error`.

### Stage 3: ship and merge finish through after tools (AC-5, AC-6)

Adds:
- Built-in tool `merge <ID>` (`internal/tools/merge.go`) and a `Merge(branch)` method on the forge (`github`: `gh pr merge <branch> --merge`; `none`: an error naming it). Under `merge: owner` it prints `merge: the owner merges` and exits 0. Under `merge: self` it merges only when the state the fresh engine reads is the one D-071 §2 and `steps/merge.md` already require. Otherwise it prints why and exits 0 (decision E):
  - For an item: `shipped` with no gate-behind detail; a pull request that is not a draft, is `MERGEABLE`, and has `factory/gate` `success` at its head.
  - For a decision: `judged`; a pull request that is open, not a draft, `MERGEABLE`, with every file under the decisions directory and every check green.

Changes:
- `ship` gains `after: [gate, evidence, pr, merge]`, and `merge` gains `after: [merge]`.
- `steps/ship.md`, under the runner flag:
  - The session runs `{{cmd "gate"}}` (the repository's gate command) to check its fixes, not `factory gate`. It still runs `factory done` (local only).
  - It commits its fixes and `ship-notes.md`, and ends.
  - A merge conflict from the after gate comes back as the retry prompt's tool error: merge `{{.Base}}` by hand and commit.
  - The D-024 send-back stays: a fix outside items_dir with a judge running ends at `built`. The after `pr` then opens or updates a draft whose Not checked names the unjudged commits (D-024 §1), and `merge` declines it.
- `steps/merge.md`, under the runner flag: the session checks nothing and runs nothing, and the runner merges. The step could become session-free, but that is a later item; this one keeps the step.
- `mergeRule`/`{{merge}}`.
- `TestMergeSelfShipBrief` (`cmd/factory/mergeself_test.go:247`), whose assertion moves to the skill.
- Process view: the "Where new runtime pieces plug in" row's "a later item" sentence (`docs/architecture/process-view.md:226`).

Leaves alone: what `gate`, `evidence` and `pr` do (unchanged tools, run by the runner instead of the session); `Engine.reviewed`; judge-tests.

Tests through `factory step` with a fake `claude`, a bare origin and `shipFakeGH` extended with `pr merge`:
- `T-041 AC-5`: the fake session commits a fix in its worktree and holds none of the variables. After the step, the fake `gh` log holds `pr create` with the evidence table in its body, and a status post of `factory/gate` at the origin branch's head sha.
- `T-041 AC-6`: under `merge: self`, a `judged` decision and a shipped item whose gate is green. The fake `gh` log holds `pr merge`, the run log's `tools` lists `merge ok`, and the fake session made no `gh` call. A red `factory/gate` has no merge.

### Stage 4: the session holds no credentials (AC-1, AC-2, AC-4)

Changes:
- `runner.claude` (`internal/runner/runner.go:1036`) takes the session kind: adopt keeps today's argv and environment; every other kind gets the following (decision A):
  - `--disallowedTools` for `Bash(git push:*)`, `Bash(gh:*)` and `Bash(git -c:*)`, always, the `merge: owner` rule subsumed.
  - `cmd.Env`: `os.Environ()` without `GH_TOKEN`, `GITHUB_TOKEN`, `GH_ENTERPRISE_TOKEN` and `SSH_AUTH_SOCK`, plus:
    - `GIT_TERMINAL_PROMPT=0`;
    - `GH_CONFIG_DIR=<an empty directory under the run log's dir>`;
    - `GIT_CONFIG_COUNT`/`KEY_n`/`VALUE_n` that set `remote.origin.pushurl` to a path that does not exist and reset `credential.helper` to empty. An operator's own `GIT_CONFIG_COUNT` is appended after these, renumbered.
  - `checkSession` drops a rule whose first word is `gh` for these sessions even with `--allow-cmd gh`, and says so in its "not passing" line (decision B).
- `.claude/factory.yml:62-65`: drop the gh rules and the comment.
- Rewrite `TestMergeSelfPermissions`.
- Physical view, Trust boundaries: a new line "Sessions hold no forge credentials" with adopt as the exception, and rewrite "Merging" (`docs/architecture/physical-view.md:65`).
- Process view, the sequence's `C->>W` line and the One step prose.
- Gotchas (from below).
- Add `docs/architecture/scenarios/T-041.md`.

Leaves alone: the dashboard, `factory inbox`'s and the engine's read-only `gh` calls (made by the engine, not a session), and adopt.

Tests:
- `T-041 AC-1`, in `internal/runner`: a fake `claude` writes its argv and `env` to files. The adapter allows `Bash(git:*)`, the runner has `AllowCommands: ["gh"]`, and `t.Setenv` sets the four variables. Run through `runner.Step` and `runner.Run`; also through `File` and `Retro`, which the spec verdict asked for. Assert:
  - the three `--disallowedTools` rules;
  - no `--allowedTools` beginning `Bash(gh`;
  - none of the four names in the recorded environment.
- `T-041 AC-2`: the fake runs `git push origin HEAD`, `git push origin HEAD:main` and `git commit --allow-empty -m x` in its worktree, writing each exit code. Under `Step` and `Run`, the two pushes are non-zero and the commit is zero. `git for-each-ref` of the bare origin is equal before and after, with no after tool listed, through `stepOverride`.
- `T-041 AC-4`, in `cmd/factory`: `factory brief <ID> --step <s>` for every item-scoped step in `steps.All` (build, judge-spec, revise-item, judge-questions, judge-owner, judge-tests, plan, ship, merge), and `brief.Project` for item and retro. The text matches none of:
  - `git push`;
  - a line beginning with `gh ` or holding `` `gh ``;
  - `factory claim`, `factory gate`, `factory pr`.

  Where the step used to push, it says "the runner pushes". `skills/sf-item/SKILL.md` and `skills/sf-ship/SKILL.md` still contain `git push` and `factory pr`.

## Decisions to record

Each written by the stage that makes it true, as `proposed`, through `factory next-id D` right before writing.

**A: Sessions the runner starts hold no forge credentials** (stage 4, agent's choice; it extends D-047).

Context: T-041. A session misled by forge or repository text can push to any ref and call the forge, since `runner.claude` passes the operator's environment and the adapter's `Bash(git:*)`.

Decision:
1. Every session `runner.claude` starts, except adopt's (D), runs with `--disallowedTools` `Bash(git push:*)`, `Bash(gh:*)` and `Bash(git -c:*)`.
2. Its environment drops `GH_TOKEN`, `GITHUB_TOKEN`, `GH_ENTERPRISE_TOKEN` and `SSH_AUTH_SOCK`, and sets:
   - `GIT_TERMINAL_PROMPT=0`;
   - `GH_CONFIG_DIR` to an empty directory;
   - through `GIT_CONFIG_COUNT`, `remote.origin.pushurl` to a path that does not exist, and an empty `credential.helper`.
3. The runner's tools, which run in the factory process with the operator's environment, do every push and forge write.
4. This is how the runner starts sessions. It checks nothing and grades nothing (D-001).
5. Inception is included: the runner pushes `HEAD:<base>` after its session.

Rejected:
- Dropping `Bash(git:*)` alone: auto mode can still run a push.
- An OS user or a container: the operator's platform, out of scope.
- Revoking `~/.config/gh`: the operator's own file, which the dashboard uses (D-065 §1).

Consequences:
- A session's own `git fetch` of a private remote may fail. The runner fetches before filing, retro and run rounds, and claim (now a before tool) fetches. `next-id` already falls back to the clone's refs.
- Known limit: a session that unsets its own environment, or reads a credential file from disk, is not stopped. Filesystem isolation is the operator's.

Supersedes: D-071 §5 (`merge: owner`'s single deny rule is subsumed).

**B: `--allow-cmd gh` no longer reaches runner sessions** (stage 4, agent's choice). The flag still widens `allowed_tools` for other commands. A `gh` rule is dropped for every runner session but adopt's, with the "not passing" line. Reason: the only things a session used `gh` for are forge calls, which are tools now. Supersedes D-071 §5's "kept only when the operator passes `--allow-cmd gh`".

**C: `push` and `open-pr` are tools; a failed one is reported, and the state decides** (stage 1, agent's choice).
1. `push <ID>` pushes the branch `Engine.Ref` names, without force, and does nothing when the remote has its sha.
2. It never pushes the base's own branch. Inception's `HEAD:<base>` push is the runner's own call in `runner.Inception`, not this tool.
3. `open-pr <ID>` opens a pull request for a filing's or a decision judge's branch when none is open. With `forge: none` it does nothing.
4. They run after the sessions whose step said push: item (through `factory file` and the inbox), plan, revise-item, judge-spec, judge-questions, judge-owner, retro.
5. A failure joins the entry's `error` (D-047 §3) and marks nothing.
6. No push runs `before:` a session. A before push on build would push a refuted build's unpushed fix (D-024 §4). The next after push, or ship's `pr`, carries earlier commits, since it pushes the whole branch.
7. On this clone the engine reads a local branch that is strictly ahead, so a failed push does not loop a judge here.

**D: `factory adopt` keeps its credentials for now** (stage 4, agent's choice). Its pull request is in a repository the engine does not hold as its base, and moving it needs that repository's forge setup. The physical view names it as the one exception, and a later item moves it.

**E: The merge is a runner tool** (stage 3, agent's choice).
1. `merge <ID>` merges the pull request of the item's or the decision's own branch through a new `Merge` method on `tools.Forge` (`github`: `gh pr merge --merge`).
2. It merges only on the conditions `steps/merge.md` and D-071 §2 already set:
   - for a decision: `judged`, and an open, non-draft, mergeable pull request whose files are all under the decisions directory and whose checks are green;
   - for an item: `shipped` with no gate-behind detail, and a non-draft, mergeable pull request with `factory/gate` `success` at its head.
3. Otherwise it prints why and exits 0: a pull request it does not merge is not a tool failure.
4. Under `merge: owner` it does nothing.
5. `ship` and `merge` list it in `after:`.

Supersedes: D-071 §1 in part ("the merge is a session's"; the steps stay, and the merge moves to their after list), and `tools/forge.go`'s comment "Merging is not here".

**F: Review-thread replies are a file the session writes, and a `replies` tool posts them** (stage 2, agent's choice).
1. The file is `<items_dir>/<ID>/replies.json`, a list of `{"thread": "<id>", "body": "<reply>"}`, with the first line of each body `factory: fixed in <sha>` or `factory: no change: <reason>`.
2. The build session writes it and does not commit it. If it is committed, it is under `items_dir` and counts as no work.
3. `replies <ID>`, after build, posts each reply whose thread's last comment is not already that body, then deletes the file when it is untracked.
4. No file means nothing to post, and is no failure.

**G: A brief and a skill render one step body, told apart by `Ctx.Runner`** (stage 1, agent's choice).
1. `steps.Ctx.Runner` is true for `brief.Build` and `brief.Project`, the text a runner session and `factory brief` print. It is false for `make skills`.
2. A body says `{{if .Runner}}commit; the runner pushes after the session{{else}}…push…{{end}}`.
3. One body keeps the two from drifting (D-007 §2).

## Verification

- Every stage: `make check`, and `go test ./steps -update`, then `make skills` after any `steps/*.md` edit (CLAUDE.md).
- Stage 1: `go test -count=1 ./internal/runner ./cmd/factory ./internal/tools -run 'T-041|File|Retro|Inbox|Around|Spec'`. Then `bin/factory brief T-041 --step plan`, which shows "the runner pushes" and no `factory claim`. Then `grep -n "git push" skills/sf-plan/SKILL.md`, which still finds the push.
- Stage 2: `go test -count=1 ./cmd/factory -run 'T-041 AC-7|ReviewThreads'`.
- Stage 3: `go test -count=1 ./cmd/factory ./internal/runner -run 'T-041 AC-5|T-041 AC-6|MergeSelf|Ship'`. Then `bin/factory brief <a built item> --step ship`, which shows no `factory gate`/`factory pr` line.
- Stage 4: `go test -count=1 ./internal/runner ./cmd/factory -run 'T-041'`. Then, by hand, `bin/factory step <ready item>` with a real `claude` and `--allow-cmd gh`. In `.git/factory/sessions/*.json` the session's denied `git push` shows, and the branch reaches origin through the after tool. That run spends money: one sonnet `revise-item` or `judge-spec` at most.

## For the build session

- **Stage order matters**: stage 4 before 1 to 3 strands every step that still pushes in-session. Ship needs stage 3 before stage 4, because `factory gate` fetches, and the fetch fails without credentials on a private remote.
- **Every fake `claude` that pushes breaks in stage 4** (the list is under Facts). Make the fakes commit only in the stage that moves their step, and leave adopt's fakes pushing.
- `TestMergeSelfPermissions` (T-035 AC-2) and `TestMergeSelfShipBrief` assert behaviour this item reverses. Rewrite them under T-041's names, and keep the T-035 AC-2 name only where the skill still holds (the skill text). Don't delete a criterion's last test without a replacement that names it.
- **The item's claim that the forge interface "already has merge" is wrong** (`internal/tools/forge.go:27-34`). Stage 3 adds it.
- **AC-3 says a filing comes "from `factory step`"**: no such path exists (project steps, `internal/brief/brief.go:85`). Test `factory file` and the inbox, and say so in the evidence's Not checked line if the judge asks.
- `GIT_CONFIG_COUNT` must be merged with any value the operator's environment already sets: renumber theirs after ours, or git reads a broken set and fails every command.
- `credential.helper` set to an empty value resets the helper list only from the scope that sets it on. Check it with a helper set in `GIT_CONFIG_GLOBAL` in the test, not in the operator's real `~/.gitconfig`.
- Use `t.Setenv` for the four credential variables in AC-1. A test must never read or print the operator's real token.
- The `merge` tool name is also a step name (`steps/merge.md`), and `factory merge` is not a command today. Check `cmd/factory/main.go:56` `commands` and the registry's shadowing (`tools.New` with commands) so the tool is not hidden. If the name clashes, call the tool `merge-pr` (agent's choice) and record it in decision E.
- Stale docs to fix, each in the stage that makes it stale:
  - Stage 3: `docs/architecture/process-view.md:226`, the "a later item" sentence.
  - Stage 4: `docs/architecture/physical-view.md:65`, "Merging".
  - Stage 4: `docs/architecture/process-view.md:110`, "edits, commits, pushes".
  - Stage 4: `docs/gotchas.md:135-136`, file and retro need `--allow-cmd gh`.
  - Stage 4: `.claude/factory.yml:62-65`.
  - Stage 4: the logical view's "Steps, skills and briefs", for `Ctx.Runner` if it lists brief inputs.
- New gotchas to write:
  - A session's own `git fetch` may fail (decision A).
  - `replies.json` is not committed (decision F).
  - A ship that ends sent-back now leaves a draft pull request, since `pr` runs after every ship session (D-024 §4's "not pushed" no longer holds for ship).
- The spec verdict asks that AC-1's test cover `factory file` and `factory retro` sessions too. The stage 4 test does.

## Read first

- `docs/architecture/physical-view.md#trust-boundaries`
- `docs/architecture/process-view.md#one-step`
- `docs/architecture/process-view.md#filing`
- `docs/architecture/process-view.md#for-the-next-milestones`
- `docs/architecture/logical-view.md#steps-skills-and-briefs`
- `docs/architecture/development-view.md#test-layers`
- `docs/gotchas.md#running-sessions`
- `docs/gotchas.md#steps-and-skills`
- `docs/gotchas.md#writing-tests`
- `docs/decisions/D-047.md`
- `docs/decisions/D-071.md`
- `docs/decisions/D-024.md`
