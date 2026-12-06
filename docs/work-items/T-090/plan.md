# T-090 plan: factory run paces itself on the person's queue as it does on its budgets, so with the adapter's limit of rows already waiting on a person it starts no item that would add a try and goes on with the items that add none

## Owner questions

None.

## Answers taken

- The limit holds back only the start of a **ready** item; in-flight items, proposed and judged decisions are picked as today (item Notes, agent's choice; recorded in the new decision below). D-054 §5 makes pacing the runner's, D-001 §3 keeps it out of the engine: `factory status`, `next`, `brief`, `step` stay unchanged.
- `try` and `needs-person` rows count together; `needs-owner` does not (item Notes; D-054 §1, §2: the owner judge answers `needs-owner`, a person answers the other two).
- "Adds to the queue" means the item's base file has at least one `AC-n [tried]` criterion (`items.Item.Tried()`, D-085/D-086 for the marker).
- With every pickable item held, the run ends (`no item needs a session`), it does not wait on the person (item Scope, agent's choice).
- The key is `person_queue` at the adapter's top level, an `int`, 0 or absent no limit, negative refused when the adapter loads (AC-1).
- Not an owner question: it changes which item a run starts, not scope, safety or privacy (D-005 as narrowed by D-054 §2). Every call below is the agent's.

## Facts

The item's claims checked against the code at `fa9938b`; line numbers have moved since it was filed but the code is as it says.

- `pick` is a pure function over the engine: the first in-flight row (`s.Branch != ""`, next an `sf-*` skill), then the first `Ready`, `Proposed` (with a next) or `Judged` (under `merge: self`) row, in `All(false)`'s order (`internal/runner/runner.go:905-924`). It reads nothing about a person's queue. Its callers: `Run` (`internal/runner/runner.go:719-728`), `nextPick` for the `--max` end line (`internal/runner/runner.go:854-867`, `endAtMax` at `:834-851`), and one test (`internal/runner/mergeself_test.go:242`, `pick(e, skip)`): a signature change edits that test.
- `Run` prints `no item needs a session` and breaks when `pick` names none (`internal/runner/runner.go:725-728`); the run's end lines go through `r.logf` (stderr), not the run log. The budget pacing sits between the pick and `r.Step` (`internal/runner/runner.go:729-771`), read from `budgetFor(e.Adapter, r.Environ)` (`internal/runner/pace.go:169-184`).
- A non-advanced or held step is skipped for the rest of the run (`skip[id] = true`, `internal/runner/runner.go:822-827`), so a run goes round several passes; a held item would be met on every pass, hence the once-per-run note (AC-2).
- `Engine.All(false)` returns decision rows first, then open items in the adapter's order, then `tryRows()`, with every `NeedsPerson` and `Try` row moved last by `personLast` (`internal/state/state.go:1924-1951`). Its rows are what `factory status` lists; status without `--all` always keeps `NeedsPerson` and `Try` rows (`cmd/factory/internal/cli/cli.go:486`). So counting `All(false)`'s rows that wait on a person is "as `factory status` shows them".
- `waitsOnPerson(s) = s.State == NeedsPerson || s.State == Try` exists, unexported (`internal/state/waiting.go:73-76`, T-089). The runner is another package: the build exports it (`state.WaitsOnPerson`) rather than copying the test.
- A `try` row is one per open `[tried]` criterion of an item **done on the base** (`internal/state/tried.go:51-90`): read from `e.BaseItems`, closed by a record at the base. A needs-person decision is a `proposed` decision whose owner verdict, at the base or on its `docs/D-NNN-judge` branch, is `person` (`internal/state/decisions.go:182-196`); an item reads `NeedsPerson` from an owner `person` verdict too (`internal/state/rounds.go:224`, `internal/state/state.go:2382`), and `decisionRows` lists needs-person decisions (`internal/state/decisions.go:231`).
- `items.TriedRe` and `Item.Tried()` (`internal/items/items.go:66-79`) name the `[tried]` criteria.
- The adapter's `Budget` field and type: `internal/adapter/adapter.go:92-95`, `:404-415`. Load-time refusals of numbers live in `Parse` before `defaults()` (`judge_rounds` negative refused with the field's name, `internal/adapter/adapter.go:515-517`); `JudgeRounds` is a `*int` only because its unset and 0 differ, which `person_queue`'s do not, so a plain `int` does.
- This repository's adapter sets `budget: {hourly_usd: 15, daily_usd: 120}` at `.claude/factory.yml:83`, and lists `.claude/factory.yml` in `checks:` (`.claude/factory.yml:12`): the branch's edit shows under the pull request's `## Checks changed`, which a decision the branch adds and that names the path explains (gotchas, `checks:` entry).
- Adapter-file tests of this repository live in `tools/process` (`tools/process/sweep_test.go:10-21`, `adapter.Load(filepath.Join(root, ".claude/factory.yml"))`).
- `tools/process/architecture_test.go` fails when an adapter field is missing from the logical view's adapter table (`docs/architecture/logical-view.md:167-199`, D-008 §4); `budget`'s row is at `:191`.
- Runner fixtures: `bugRepo` (`internal/runner/runner_test.go:43-57`) copies a fixture origin and clone; `newPaced` (`internal/runner/pace_test.go:51-95`) shows a runner over it with a fake `claude`, `Out` a builder, `Judges` narrowed. A needs-person decision on the base and a done `[tried]` item fixture are written in `cmd/factory/statustest/waiting_test.go:25-100` (`judgments/owner.md` `verdict: person`, a done item with `AC-2 [tried]`).
- Process view: the run's pick and its end lines are `docs/architecture/process-view.md:153`; the pacing bullets `:157-163`; "For the next milestones" `:233-262`, with the **Bounded** invariant (`:244`) and the extension row "A command that runs many sessions outside `factory run`, paced to the budgets" (`:252`). The scenario for the budgets is `docs/architecture/scenarios/T-032.md`.

## Stages

One stage: the field is inert without the pick, and the pick has nothing to read without the field. It fits one session.

### Stage 1: `person_queue` in the adapter, the runner's pick holds tried items at the limit, this repository sets 3

**Proves** AC-1, AC-2, AC-3; sets up AC-4 (`[tried]`, a person's after the merge; no test names it).

**Invariants kept** (process view, "For the next milestones"): *Stateless processes* (the count is read from a fresh engine every pass; the once-per-run note is a run-local set like `skip`, nothing a restart needs); *Optional* (`factory step <ID>` on a held item runs; the engine's state and next are unchanged); *The engine runs no repository command* and D-001 §3 (no check in `state`; the only `state` change is exporting `WaitsOnPerson`); *Bounded* (a held item adds no loop: it is passed over, and a pass with nothing else ends the run). **Extension point**: the runner's pacing before a session (process view `:157-163`, the slot `budget:` uses), at the pick rather than after it, since a held item is never started at all.

Files:

- `internal/adapter/adapter.go`: `PersonQueue int `yaml:"person_queue"`` beside `Budget`, its doc comment (T-090, the new decision); in `Parse`, before `defaults()`, refuse `< 0` with `"%s: person_queue is %d: it must be 0 (no limit) or more"`.
- `internal/adapter/adapter_test.go`: `TestPersonQueue` — "T-090 AC-1: person_queue: 3 reads a limit of 3; absent or 0 reads no limit; a negative value is refused naming person_queue". Reaches the system through `adapter.Parse` on YAML text, as `TestJudgeRounds` does.
- `internal/state/waiting.go`: export `WaitsOnPerson` (rename `waitsOnPerson`, update its callers in `waiting.go`).
- `internal/runner/runner.go`:
  - `pick(e, skip)` returns, beside the id, the ready items it passed over: with `e.Adapter.PersonQueue > 0`, count the rows of the same `All(false)` list for which `state.WaitsOnPerson`; when `count >= limit`, a `Ready` row whose `e.BaseItems[id].Tried()` is non-empty is passed over (appended to a `held` list) and the loop goes on in order. In-flight rows, `Proposed` and `Judged` decisions are not held. Suggested shape: `pick(e, skip) (id string, held []string, queue int, err error)`, or a small struct; the build chooses.
  - `Run`: after `pick`, for each held id not yet in a run-local `waitNoted` map print `r.logf("%s waits: %d rows wait on a person, limit %d", id, queue, limit)` and mark it; then `id == ""` ends as today with `no item needs a session`. Print the waits lines before that line (AC-3's order). No run-log entry (agent's choice below).
  - `nextPick`/`endAtMax`: apply the same hold (they call `pick`), so the `--max` line never names an item the next run would not start; they print no waits line.
  - `internal/runner/mergeself_test.go:242`: follow the new signature.
- `internal/runner/personqueue_test.go` (new): one fixture, built on `bugRepo`'s origin or as `waitRepo` does, with on the base: a decisions directory (`Decisions: "docs/decisions"`) holding `D-001.md` `proposed` and `judgments/D-001.md` `judge: owner`, `verdict: person`, `sha:` the decision's blob → one `needs-person` row; `T-3` `status: done` with `AC-1 [tried] …` and no record → one `try` row; `T-1` and `T-2` `pending`, same milestone and priority (so id order puts T-1 first), T-1 with an `AC-2 [tried]` criterion, T-2 with none. Adapter: `Forge: "none"`, `Merge: "self"`, `Judges: []string{"questions", "tests", "owner"}` (no spec judge, so a ready feature's next is `sf-plan`), `PersonQueue` per subtest. A fake `claude` appends its prompt's first line to a file and changes nothing (so each step does not advance and is skipped, and the run makes more than one pass). The test reads the fake's file and `Runner.Out`.
  - `TestRunPacesOnThePersonsQueue`:
    - "T-090 AC-2: with person_queue 2 and two rows waiting on a person, the run's first session is T-2's, T-1 gets none, and `T-1 waits: 2 rows wait on a person, limit 2` prints once" — first recorded prompt line names T-2, no line names T-1, `strings.Count(out, "T-1 waits:") == 1`, with at least two passes run (the fake's file has the T-2 line and the run then ends `no item needs a session`).
    - "T-090 AC-3: with person_queue 3, or unset, the run starts T-1's session first and prints no waits line" — two sub-cases over the same fixture.
    - "T-090 AC-3: with the limit reached and every ready item tried, the run prints the waits line, then no item needs a session, returns no error and starts no session" — the fixture with T-2 given a `[tried]` criterion too (or removed); `Run` returns `nil`, the fake's file does not exist, the waits lines precede `no item needs a session` in `Out`. `Run`'s `nil` is the command's exit 0 (`cmd/factory`'s `run` exits non-zero only on an error); no `cmd/factory` test is added (agent's choice: those packages cost about a minute each, D-105, and add nothing the runner test does not reach).
- `tools/process/personqueue_test.go` (new): "T-090 AC-1: this repository's adapter sets person_queue: 3", `adapter.Load` of `.claude/factory.yml`, as `sweep_test.go`.
- `.claude/factory.yml`: `person_queue: 3` beside `budget:`, with a comment naming T-090 and the decision.
- `docs/decisions/D-NNN.md` (`make next-id P=D` at build time): the decision below, `proposed`.
- Docs in the same commit (D-008): `docs/architecture/logical-view.md` adapter table, a `person_queue` row after `budget`; `docs/architecture/process-view.md` `:153` (the pick: a ready item with a `[tried]` criterion is passed over at the limit, the waits line, once per run) and the pacing bullets (`:157-163`, a third bullet "The person's queue"), the runtime table's `factory run` row (`:11`) if it names what the run waits for; a new scenario `docs/architecture/scenarios/T-090.md` (`# T-090: factory run holds back a tried item while the person's queue is at its limit`, Trigger, Path, Guarantees, Tests quoting the test names above, Not proved: AC-4); `docs/process.md` or `CLAUDE.md` only if they describe the run's pick (grep for "paces" / "budget"); the trap below into `docs/gotchas.md`.

Deliberately left alone: `internal/state` routing (`state.Of`, `nextStep`, `NextReady`), `factory status`/`next`/`brief`/`step`, the dashboard, the inbox (it files issues before the pick and is not a try), the budget waits, `Runner.pace` (study and walks add no try row).

## Decisions to record

### D-NNN — factory run holds back a ready item with a `[tried]` criterion while the person's queue is at the adapter's `person_queue`; it is pacing in the runner, not a gate

**status**: proposed. Accepted by: (the owner judge, under `merge: self`).

**Context**: Nothing bounds the rows that wait on a person. `factory run`'s pick (`runner.pick`) takes the first in-flight item, then the first proposed or judged decision or ready item, and never reads how many `try` or `needs-person` rows wait; an item with an `AC-n [tried]` criterion adds a `try` row once done, however many already wait. On 2026-12-06 four `try` rows waited, the oldest about 13 days. The runner already paces itself on money (`budget:`, T-032, D-054 §5); the person's time had no limit. T-090.

**Decision**:

1. The adapter takes `person_queue: <n>`, an integer at the top level beside `budget:` (not inside it: `budget`'s fields are dollars). Absent or 0 is no limit; a negative value is refused when the adapter loads, naming `person_queue`. Read from the base like every field (D-010). (agent's choice of name and place)
2. Before it starts a session, `factory run` counts the rows of `Engine.All(false)` that wait on a person (`state.WaitsOnPerson`: `try` and `needs-person` together, as `factory status` lists them; `needs-owner` is the owner judge's and does not count). At or over the limit, a **ready** item whose base file has at least one `AC-n [tried]` criterion is passed over and the pick goes on, in the adapter's order, to the next row it would take. (agent's choice)
3. Only the start of a ready item is held. An item in flight (claimed through shipped) goes on to ship: its money is spent, and holding it would leave a branch going stale against the base. Proposed and judged decisions are picked as today. So the queue can exceed the limit by the tried items already in flight when it was reached. (agent's choice)
4. An item "adds to the queue" only by a `[tried]` criterion. One that might later reach `needs-person` through a decision cannot be known at the pick and is not held. (agent's choice)
5. The run prints `<ID> waits: <count> rows wait on a person, limit <n>` once per run per held item, on stderr like its other end lines, and writes no run-log line: it waited for nothing, so `factory log`'s waited time is unchanged. (agent's choice)
6. With every pickable item held, the run ends with `no item needs a session`, after the waits lines, exit 0; it does not sleep on the person's queue, which drains on the person's time and not on a clock the runner reads. The `--max` end line (`endAtMax`) uses the same pick, so it never names a held item. (agent's choice)
7. This is not a gate (D-001 §3, D-005): the engine is unchanged. A held item stays `ready` with its next step; `factory status`, `next`, `brief` and `step` read and run it as before, and a person's `factory step <ID>` is not refused. Like the budgets, the limit changes which item the runner starts next, never whether a step may run.
8. This repository sets `person_queue: 3` in `.claude/factory.yml`, the cap Tejas Kumar's "AI Software Factories Were a Mistake" (tej.as, 2026-12-04) arrived at after 70 tickets waited on one person. The edit is to a `checks:` path, `.claude/factory.yml`, which this decision explains.

**Consequences**: a run with four tries waiting starts no tried item until the person accepts or rejects one; untried items, bugs and chores go on. An owner who wants the old behaviour removes the key or sets 0. `factory next` may name an item the run would hold, since `next` reads the engine only; the waits line says why the run passed it.

**Supersedes**: nothing. Extends D-054 §5's pacing to the person's time.

## Verification

- `go test -count=1 ./internal/adapter -run TestPersonQueue` — AC-1 (parse, absent, 0, negative refused naming `person_queue`).
- `go test -count=1 ./tools/process -run TestPersonQueue` — AC-1 on this repository's file (`person_queue: 3`).
- `go test -count=1 ./internal/runner -run 'TestRunPacesOnThePersonsQueue|TestMergeSelf|TestRunNamesTheMaxThatEndedIt'` — AC-2, AC-3, and that the existing pick and `--max` callers still route.
- `make test-fast`, then `make check` before pushing (the architecture and scenarios tests check the new adapter row, the scenario file and the quoted test names).
- Manual: `bin/factory status` lists the `try`/`needs-person` rows the count reads.
- AC-4 `[tried]`: after merge, with at least three `try` or `needs-person` rows in `factory status`, `factory run` starts no ready tried item, prints `<ID> waits: <n> rows wait on a person, limit 3`, and goes on with untried items.

## For the build session

- **Write into `docs/gotchas.md`** (Engine/runner section): "`factory next` and `factory status` may name a ready item `factory run` will not start: with `person_queue` reached, the run passes over a ready item with a `[tried]` criterion (T-090). The engine is unchanged by design; the run's `<ID> waits:` line says why. To start it anyway, `factory step <ID>`."
- `pick` is also called from `nextPick` (the `--max` end line, BUG-026) and from `internal/runner/mergeself_test.go:242`; change all three together, or the `--max` line names an item the next run would hold.
- Count from the **same** `All(false)` list `pick` already builds: a second `All` call re-derives every item and asks the forge again for each branch.
- `personLast` moves `NeedsPerson` decision rows to the end of `All`'s list, so a needs-person decision no longer comes first among decisions; counting must scan the whole list, not stop at the first non-decision.
- A held item's id must not go into `skip`: `skip` is "stuck this run"; once the person drains the queue mid-run (a try record merging), the next pass must be able to start it. Keep a separate `waitNoted` set for the once-per-run line.
- The fixture's `D-001` verdict pins the decision's blob **on the base** (`sha:` = `git hash-object docs/decisions/D-001.md`). Keep `owner` in `Judges` (D-055: a decision is a row only where `owner` runs, gotchas) and check in the test's setup that `factory status` reads D-001 `needs-person` and T-3 `try` before the run, so a fixture mistake fails loudly instead of as a wrong count. With the spec judge in `Judges`, a ready item's next is `sf-judge-spec`, not `sf-plan`: narrow `Judges` or match on the item id, not the step.
- `.claude/factory.yml` is in `checks:`: the decision must name `.claude/factory.yml` as a whole path, or the pull request's `## Checks changed` reads unexplained (gotchas, `checks:`).
- Write the decision before `factory gate`: one added after makes the gate record stale.
- `docs/architecture/process-view.md:163` says "Items waiting on a merge or the owner are never picked: those edges belong to people." Add the person's-queue hold next to it, so the sentence does not read as the only reason an item is passed over.

## Read first

- `docs/architecture/process-view.md#a-run`
- `docs/architecture/process-view.md#for-the-next-milestones`
- `docs/architecture/logical-view.md#the-adapter`
- `docs/architecture/scenarios/T-032.md`
- `docs/architecture/scenarios.md#adding-or-changing-a-scenario`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
