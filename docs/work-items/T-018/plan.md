# T-018 plan: A repository's smoke command runs against the built branch, and its result is part of the evidence the judge and the owner read

## Owner questions

None.

## Answers taken

- The smoke command is the repository's own, run by `gate` like `commands.gate`; the engine runs it and writes what it saw, and grades nothing (D-001, D-007 §1, D-019 §3 names T-018 with `smoke` as an adapter command).
- `commands` is a free map (`internal/adapter/adapter.go:36`), so `commands.smoke` needs no new adapter field and no `defaults()` entry (agent's choice; see the decision draft).
- The gate's exit code still comes from the gate command alone; a failing smoke is recorded, makes `pr` open a draft and adds a Not checked line, and changes neither the exit nor the `factory/gate` status (agent's choice, D-NNN §3, §4). AC-2's "does not stop the pull request from opening" holds: a draft is opened.
- The smoke runs after the gate command whatever the gate's result (AC-1 says "after the gate command" with no condition; agent's choice, D-NNN §2).
- The tests judge usually runs before any gate record exists (`steps/judge-tests.md:8` `from: [built]`; the gate runs in ship, `steps/ship.md:28`), so the judge runs `{{cmd "smoke"}}` itself and also reads gate.md's Smoke section when one is at the head (agent's choice, D-NNN §5).
- No timeout on the smoke command: a timeout is a fence the engine would set (D-001 §3). The repository's command bounds itself; the inception step says so. The engine only sets `exec.Cmd.WaitDelay` so a server left running cannot hold gate's output pipe open forever (agent's choice, D-NNN §6).
- No screenshots, browser tooling, preview deployments or holdout (item scope, T-016's notes).

## Facts

- `gate` runs only `commands.gate`, refusing when it is empty: `internal/tools/gate.go:66-69`.
- It runs the command with `/bin/sh -c` in the worktree with `childEnv` and output teed to stdout/stderr and a `lockedBuffer`: `internal/tools/gate.go:99-104`. `cmd.Run` with a non-`*os.File` writer waits for the pipe's EOF, so a backgrounded server that inherits stdout blocks it (Go's `os/exec`; `WaitDelay` exists, `go.mod:3` is go 1.26.7).
- `GateRecord` is flat YAML (`tool`, `command`, `sha`, `result`, `exit`, `tree`, `host`, `log`, `log_sha256`, `signed`): `internal/tools/gate.go:41-52`. The test helper reads it into `map[string]string` (`cmd/factory/ship_test.go:352-365`), so new fields must be flat scalars.
- gate.md and gate.log are committed in one `commitFiles` call: `internal/tools/gate.go:124-129`; the signed-amend rewrites gate.md only: `:134-148`.
- `gateFile` writes the frontmatter, `# Gate: <result>`, a sentence and the tail in a fence: `internal/tools/gate.go:158-179`; `gateTail = 30`: `:32`.
- gate exits 1 only for a red gate command: `internal/tools/gate.go:150-152`.
- `pr`'s Gate section copies gate.md's body from its first ``` to the end: `internal/tools/pr.go:172-174`. A Smoke section appended after the gate's fence would be swallowed into the Gate section.
- `pr` assembles the body as Evidence, Gate, Tests judge, Not checked: `internal/tools/pr.go:88`; Draft is `!gateOK || !testsOK || ev.NotPassing() > 0`: `:96`; Not checked's own lines are built at `:74-87`.
- A gate record counts only when `rec.Tool == "gate" && rec.Command == commands.gate`: `internal/tools/pr.go:177-181`; current by `OnlyItemsChangedSince(rec.SHA, head)`: `:168`.
- `{{cmd "name"}}` renders the adapter's command, or "the `name` command (the adapter names none: say so in your report)": `internal/brief/brief.go:424-429`.
- The judge "uses Bash only to read and to run tests" and commits only the verdict: `steps/judge-tests.md:21-24`, `:112-114`. Its rubric copy is checked word for word against `agents/sf-ac-reviewer.md` by `TestTheTestsJudgeCarriesTheReviewersRubric` (`steps/steps_test.go:122`): new text must not alter the copied questions.
- Ship step 1 runs the gate and step 6 `pr`: `steps/ship.md:28-31`, `:61`.
- Inception's adapter block lists `commands: gate, fast, test`: `steps/inception.md:49-66`; T-001 creates "the app that starts and serves one page, the gate command, and one test that reaches the running server": `steps/inception.md:69-72`. `Runner.Inception` renders it with `Cmd` returning the name in backticks: `internal/runner/runner.go:332-346`.
- This repository's adapter has no `smoke`: `.claude/factory.yml` `commands:`; the Makefile has `build`, `test`, `check` (`Makefile:15,18,28`) and no `smoke` target.
- The adapter is read from `origin/main` (`docs/gotchas.md`, "The adapter is read from origin's default branch first"): a `commands.smoke` added on this branch is not seen by `factory gate T-018` until it merges.
- The logical view says `commands` are "never run by the engine": `docs/architecture/logical-view.md:158`, already stale for `gate`; scenario 17 describes gate and pr: `docs/architecture/scenarios.md:403-427`; the planned row for T-018: `scenarios.md:479`; command rows: `docs/architecture/development-view.md:98,100`; test layer row: `:131`; process.md §5: `docs/process.md:45-47`.
- `examples/kaze.factory.yml` and `examples/studiolo.factory.yml` are the example adapters.

Invariants kept (development-view "For the next milestones", scenario 17's Guarantees): the engine reads no tool output as state (gate.md changes no route); the record's commit touches only `items_dir`, so a current tests verdict stays current; tools report and never grade; `pr` never refuses for a red result. Extension point used: "A deterministic tool" (`internal/tools`, the built-in `gate` and `pr`), and the adapter's existing `commands` map, not a new field.

## Stages

### Stage 1: gate runs the smoke command and records it (AC-1)

Changes:
- `internal/tools/gate.go`: after the gate command (pass or fail), when `strings.TrimSpace(commands.smoke)` is non-empty, run it the same way (`/bin/sh -c`, `cmd.Dir = wt`, `childEnv`, tee to stdout/stderr and its own `lockedBuffer`), with `cmd.WaitDelay` set (e.g. 10s) on both commands so a child left holding the pipe cannot hang the gate. `GateRecord` gains flat fields `smoke_command`, `smoke_sha` (the same head as `sha`), `smoke_result` (`pass`, `fail`, or `none` when no smoke command is declared), `smoke_exit`, `smoke_log` (`smoke.log`, empty when none) and `smoke_log_sha256`. `smoke.log` holds the full output and is committed with gate.md and gate.log in the one `commitFiles` call; the commit message stays `chore(<ID>): gate <result> at <sha7>`, plus `, smoke <result>`. A start failure that is not an `ExitError` (sh missing) is an error, as for the gate.
- `gateFile`: after the gate's fenced tail, a `## Smoke` heading with either "No smoke command is declared (commands.smoke)." or "`<cmd>` at <sha>: <result> (exit N). The full output is smoke.log, sha256 …. The last N lines of it:" and its own fence (longer than any backtick run in its tail). The gate's tail must end before `## Smoke` (see `## For the build session`).
- The stdout line becomes `gate: <result> at <sha7> (<cmd>); smoke: <result>[ (<cmd>)], recorded in …; not pushed`. Exit stays the gate command's.
- Docs in the same commit: `development-view.md:98` and `:131`, `scenarios.md` scenario 17 step 1 and its tests, `logical-view.md:158` (`commands` row: `gate` and `smoke` run by `factory gate`; others never run by the engine), the decision file, gotchas below.

Tests (`cmd/factory/ship_test.go`, `TestGate`, the real binary against `shipRepo`'s temp repository with `commands.smoke` in its adapter):
- `T-018 AC-1: with commands.smoke set, factory gate runs it in the worktree after the gate and records the command, the sha, pass or fail and the last lines`: the gate writes a marker file and the smoke checks it exists and prints `pwd` and 40 numbered lines (proves "after" and "in the worktree"); a second case with smoke `exit 3` records `smoke_result: fail`, `smoke_exit: 3`, and the gate still exits 0. Asserts `smoke_sha` equals `sha` equals the merged head, gate.md's Smoke section holds lines 11–40 and not line 10, `sha256(smoke.log)` equals `smoke_log_sha256`, and the record's commit touches exactly gate.md, gate.log, smoke.log.
- `T-018 AC-1: with no smoke command declared, the gate record says so`: `shipRepo` without `smoke`: `smoke_result: none`, no smoke.log in the commit, gate.md contains "No smoke command is declared".
- `a smoke command that leaves a child holding its output does not hang the gate`: smoke `sleep 60 & echo started` finishes well under 60s (a `time.Since` bound), output recorded.
- Existing `TestShipRecordsRefuseSymlinks` gains a smoke.log symlink case only if cheap; `commitFiles` already checks every path.

Leaves alone: `pr`, the steps, the adapter of this repository, `factory/gate`.

### Stage 2: the pull request and the tests judge read the smoke result (AC-2)

Changes:
- `internal/tools/pr.go`: `gateRead` stops the Gate text at gate.md's `## Smoke` heading. A new `smokeSection(env, wt, head)` reads the same record: text, ok, Not checked line. ok when `smoke_result` is `pass` with `smoke_command` equal to the adapter's `commands.smoke` and the record current (`OnlyItemsChangedSince`); with the adapter declaring none and the record `none`, the text says "No smoke command is declared (commands.smoke)." and ok is true, with the Not checked line "The running application: no smoke command is declared". A record older than this item (no `smoke_*` fields) reads as "the gate record has no smoke result". The body becomes Evidence, Gate, **Smoke**, Tests judge, Not checked; Draft also when `!smokeOK`. The pull request opens in every case; `factory/gate` is unchanged.
- `steps/ship.md` step 1: "It also runs {{cmd "smoke"}} after the gate and records it in gate.md's Smoke section; a failing smoke is fixed, or listed under Not checked with the reason; it does not stop {{tool "pr"}}." Step 6's sentence on drafts names the smoke.
- `steps/judge-tests.md`: after the evidence paragraph, "Run the smoke command, {{cmd "smoke"}}, from the worktree, and, when `{{.Items}}/{{.ID}}/gate.md` is at the head, read its Smoke section. Put its result line in the verdict as a `smoke` row of the Criteria table. A failing smoke is a finding unless the plan or the item says why it fails." Add a judgment bullet: "The smoke command's result line is in the verdict, or the verdict says none is declared." Do not touch the copied rubric. `go test ./steps -update` regenerates both skills.
- Docs: `development-view.md:100`, scenario 17 step 3 and Guarantees, `docs/process.md` §5 (the body carries the smoke result; a failing smoke is a draft), the planned-scenarios row for T-018 removed from `scenarios.md:479` once stages 1–2 are in.

Tests:
- `cmd/factory/ship_test.go` `TestPR` `T-018 AC-2: factory pr carries the smoke result beside the evidence table, and a failing smoke still opens the pull request`: fake `gh`; a passing smoke → body has `## Smoke` after `## Evidence` and before `## Tests judge`, with the command and its tail, not a draft from it; a failing smoke → `pr create` still called, `--draft`, Not checked names the smoke; the Gate section does not contain the smoke tail. Also forge `none`: shipped.md holds the same Smoke section.
- `TestPR` `with no smoke command declared, the pull request says so under Smoke and Not checked`.
- `steps/steps_test.go` `TestTheTestsJudgeRunsTheSmokeCommand`: the rendered judge-tests step contains the rendered smoke command and `gate.md`; `TestTheTestsJudgeCarriesTheReviewersRubric` still passes.

Leaves alone: `gate`, `Engine.Of` and every state (the smoke result is never read as state), `factory/gate`.

### Stage 3: inception writes one, and this repository has one (AC-3)

Changes:
- `steps/inception.md`: the adapter block gains `smoke: <for a project that serves requests or renders pages: start the application, make at least one request a user would make, check the answer, stop what it started; exit non-zero on a wrong answer and bound its own wait>`, and step 5's T-001 creates it. A judgment bullet: "A project that serves requests or renders pages has a smoke command that starts it and makes a request a user would make." `make skills`.
- This repository: `Makefile` target `smoke` running `tools/smoke/smoke.sh` (agent's choice of place): builds `bin/factory` into a temp dir, makes a bare origin and a clone in `mktemp -d` with a minimal `.claude/factory.yml` and one item `T-1`, pushes, then runs `factory status --all`, `factory next` and `factory brief T-1` and checks each output names `T-1` and the expected state/step; removes the temp dir on exit (`trap`). `.claude/factory.yml` gains `smoke: make smoke`. It is read from `origin/main`, so the T-018 gate itself still records "none declared" (expected, write it in ship-notes).
- Docs: `development-view.md` Tooling (the smoke target), `physical-view.md:53` if the gate row lists what runs, `examples/*.factory.yml` left alone (each repository writes its own; note under Known limits).

Tests:
- `steps/steps_test.go` `TestTheInceptionStepAsksForASmokeCommand` with a `t.Run("T-018 AC-3: the rendered inception step tells the session to write a smoke command for a project that serves requests or renders pages, one that starts the application and makes at least one request a user would make", …)`: renders `inception` with the `Ctx` `Runner.Inception` uses (`internal/runner/runner.go:343`) and checks `smoke:`, "serves requests or renders pages", "start the application" and "request a user would make" in the adapter block, and that `skills/sf-inception/SKILL.md` carries the same.
- `make smoke` exits 0 on a clean checkout (checked by the gate once the adapter merges; by hand in this stage).

Leaves alone: the engine code.

## Decisions to record

### D-NNN — A repository's smoke command runs in `factory gate` after the gate command, and its result is evidence, not a gate

(Take the id with `factory next-id D` in the build; D-033 was free on 2026-11-11.)

**Context**: nothing starts the application between the build and the merge (T-018, landscape.md). D-019 adds a `smoke` command to the adapter's `commands` for T-018. D-001 forbids the engine checks of its own; D-022 makes the gate record checkable from the branch.

**Decision**:
1. `commands.smoke` is an entry of the adapter's existing `commands` map, not a new field (agent's choice). It is the repository's command, written and owned by it.
2. `factory gate <ID>` runs it with `/bin/sh -c` in the item's worktree after the gate command, whatever the gate's result, and records `smoke_command`, `smoke_sha`, `smoke_result` (`pass`, `fail`, `none` when none is declared), `smoke_exit`, `smoke_log` and `smoke_log_sha256` in gate.md, with its last 30 lines under `## Smoke`, and the full output as `smoke.log` in the record's one commit (agent's choice).
3. The gate's exit and the `factory/gate` status come from the gate command alone; a failing smoke does not make the gate red (agent's choice).
4. `factory pr` carries a Smoke section between Gate and Tests judge; a failing, stale, foreign or missing smoke result makes the pull request a draft with a Not checked line, and never stops it opening. No smoke declared reads as declared-none under Smoke and Not checked, not as a draft (agent's choice).
5. The tests judge runs the smoke command itself, since it usually judges before a gate record exists, and puts its result line in the verdict; a failing smoke is a finding unless the plan or item explains it (agent's choice).
6. The engine sets no timeout on the smoke command (D-001); it sets `WaitDelay` on the gate's and the smoke's process so a child left holding the output pipe does not hang the gate after the shell exits (agent's choice).
7. Inception writes a smoke command for a project that serves requests or renders pages; this repository's is `make smoke`, the built binary against a temporary repository.

**Consequences**: every gate record from now on has `smoke_*` fields; a record from before reads in `pr` as having no smoke result. A smoke a build session can edit is weaker than a holdout it cannot see (T-016); whether adopting repositories need one waits for kaze-webapp and studiolo.

**Supersedes**: nothing.

## Verification

- Stage 1: `go test -count=1 ./cmd/factory -run 'TestGate'`; by hand in a scratch clone with `commands.smoke: echo hi` and with none, `factory gate T-1`, then `git show HEAD --stat` (three files) and `cat docs/work-items/T-1/gate.md`.
- Stage 2: `go test -count=1 ./cmd/factory -run 'TestPR' ./steps`; `bin/factory brief T-018 --step judge-tests` shows the smoke command or "the adapter names none".
- Stage 3: `go test -count=1 ./steps -run Inception`; `make smoke` exits 0, and exits non-zero after breaking `factory status` output on purpose (revert after).
- Every stage: `make check`; `factory evidence T-018` rows pass; `factory state T-018`.

## For the build session

- **pr's Gate section takes gate.md from its first fence to the end** (`internal/tools/pr.go:172-174`). Appending `## Smoke` to gate.md without cutting the Gate text at that heading puts the smoke tail into the Gate section. Stage 1 alone leaves pr showing both under Gate; that is acceptable until stage 2, but say so in stage 1's notes.
- **A smoke that starts a server in the background hangs `cmd.Run`** while the server holds the stdout/stderr pipe (the writers are not `*os.File`). Set `cmd.WaitDelay`; write the trap into `gotchas.md` and tell inception's smoke to stop what it starts (`trap 'kill $pid' EXIT`).
- **`shipGateRecord` reads gate.md as `map[string]string`** (`cmd/factory/ship_test.go:352`): keep new fields flat scalars, or the existing tests fail to unmarshal.
- **The adapter is read from `origin/main`**: this branch's `smoke: make smoke` is not used by `factory gate T-018`; its record will say no smoke command is declared. Put that in ship-notes, not as a failure.
- **The signed-amend path rewrites gate.md only** (`gate.go:134-148`); smoke.log must be in the first commit and must not change on the amend.
- **The judge must not change tracked files**: a smoke that writes into the worktree (a build output not ignored) would leave the judge's tree dirty and `gate`/`pr` refusing (`dirtyTracked`). This repository's `make smoke` builds into a temp dir, not `bin/`.
- **Stale doc**: `docs/architecture/logical-view.md:158` says commands are "never run by the engine", already untrue for `gate`; fix it with stage 1.
- **The rubric test** (`steps/steps_test.go:122`) compares the judge step to `agents/sf-ac-reviewer.md` word for word: add the smoke paragraph outside the numbered questions and the diff checks.
- Remove T-018's row from the planned scenarios (`scenarios.md:479`) when the last stage lands, and write scenario 17's new steps and tests.

## Read first

- `docs/architecture/scenarios.md#17-the-ship-steps-known-parts-run-as-tools`
- `docs/architecture/development-view.md#commands-and-the-code-behind-them`
- `docs/architecture/development-view.md#for-the-next-milestones`
- `docs/architecture/logical-view.md#the-adapter`
- `docs/process.md#5-ship-and-merge`
- `docs/gotchas.md#writing-tests`
- `docs/gotchas.md#steps-and-skills`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
