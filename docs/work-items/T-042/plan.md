# T-042 plan: An adapter can name bookkeeping paths, whose change on a branch is not the branch's work, so a done commit there neither makes the tests verdict stale nor moves an item to building

## Owner questions

None.

## Answers taken

- The engine adds no check and never grades (D-001): the list only narrows which paths count as the branch's work; whether `docs/progress.md` is right stays the repository's test, run by the gate. Nothing new refuses a branch or a pull request.
- The tests verdict's rule is D-041's (`OwnWorkUnchangedSince`): this item narrows its pathspec, never its shape. Both of its tests (the plain tree diff and the rebuilt clean merge) read "outside `items_dir` and the bookkeeping list".
- The gate record and the smoke result keep D-041 §4's rule (`OnlyItemsChangedSince`, bookkeeping paths included): the item's first draft decision, kept. The runner already reruns the gate after the ship session (T-041), so a bookkeeping commit made by `done` costs a command, not a session (Facts).
- The field is a list of exact repository-relative paths, a directory covering what is under it, no globs; named `bookkeeping`: the item's second and third draft decisions, kept, written as D-NNN below.
- Where the list applies, per place that reads "outside `items_dir`" today (agent's choice, D-NNN §3): it applies wherever the question is "is this the branch's work" (`hasWork`, so `building`, `filing` and the claim's preference among branches; `OwnWorkUnchangedSince` and `CleanMerge`'s conflict allowance, so the tests verdict; `sameSubject`, so a judge round; `factory pr`'s `unjudged` and `cleanMergeOf`, so the Not checked line). It does not apply where the question is "what did the gate test" or "what must reach the pull request" (`OnlyItemsChangedSince` for gate and smoke records; the head label `rev-list -1 … :(exclude)<items_dir>` in `pr` and `namesHead`, which must agree; `openPR`'s unpushed-code check with no tests judge; the brief's fix-commit hint).
- AC-5's refusals are made in `adapter.Parse`, as `judge_rounds`'s are (agent's choice), after `defaults()` so the default `items_dir` is the one compared. `.` and an empty entry are refused too (agent's choice): either would erase all work, and the list may only narrow it.

## Facts

- The tests verdict is current through `Engine.OwnWorkUnchangedSince` (`internal/state/state.go:1270`), called by `Engine.tested` at `internal/state/state.go:956` and by `factory pr`'s `testsSection` at `internal/tools/pr.go:394`. It first tries `OnlyItemsChangedSince` (`state.go:1271`), then rebuilds the merge with `CleanMerge` (`state.go:1286`) and compares with `git diff --quiet <tree> <ref> -- . ':(exclude)<items_dir>'` (`state.go:1290`).
- `OnlyItemsChangedSince` (`state.go:1245`, pathspec at `:1254`) is shared: the gate record (`internal/tools/pr.go:183`), the smoke result (`pr.go:273`), and the judge-round rule `sameSubject` (`internal/state/rounds.go:175`) use it. So the tests verdict cannot simply change it; it needs its own first test.
- `CleanMerge` (`state.go:1297`) allows conflicts only under `items_dir` (`state.go:1302-1307`); it is used by `OwnWorkUnchangedSince` and by `pr`'s `cleanMergeOf` (`pr.go:349`), both the tests verdict's rule. `conflicted` uses `mergeTree` directly, any path (`state.go:1369` and logical view's `conflicted` row), and is not touched.
- `hasWork` (`state.go:1520`, pathspec at `:1521`) is called at `state.go:812` (so `open && !work` → `filing`, `work` → `building`/`tested`, `state.go:813-826`) and by `preferWork` (`state.go:482-486`), D-020's "first with commits outside items_dir".
- `factory pr` labels the head with its last commit outside `items_dir` (`pr.go:58`), and the engine's `namesHead` reads the same label back (`state.go:1024`); the two must use one pathspec or a `verified` head never becomes `shipped`. Under AC-1 the done commit changes `docs/progress.md`, so the label is that commit either way; keeping both unchanged is safe.
- `unjudged` names the branch's own commits with pathspec `-- . ':(exclude)<items_dir>'` (`pr.go:311`); `cleanMergeOf` diffs with the same (`pr.go:353`). The stale text says "outside <items_dir>" (`pr.go:396`, `:401`, `:407`, `:409`).
- With no tests judge, `openPR` reads `built` when the local branch has code its remote lacks, pathspec at `state.go:1054`: a bookkeeping file must still be pushed, so it stays.
- Other "outside items_dir" pathspecs: `internal/brief/earlier.go:82` (a hint in the brief), `cmd/factory/internal/factorytest/review_threads.go:59` (a fixture). Neither decides work.
- The adapter is parsed in `adapter.Parse` (`internal/adapter/adapter.go:205`), which already refuses a negative `judge_rounds` with `"<name>: judge_rounds is %d: …"` (`adapter.go:210-212`) before `defaults()` (`adapter.go:213`, `items_dir` defaulted at `:257-258`). `Load` (`:196`, used by `--config`) and `FromBase` (`:322`, from origin) both go through `Parse`, so a refusal reaches `factory status` either way. `Defaults()` (`:218`) for adapters built in code does not validate.
- `tools/process/architecture_test.go:119` fails when an adapter field's yaml name is missing from the logical view; the adapter table is `docs/architecture/logical-view.md:158-182`; the extension point "An adapter field" (`logical-view.md` § Extension points in the model) lists `adapter.Adapter`, `defaults()`, the table, `examples/*.yml`, the inception step.
- The logical view's tests verdict paragraph (`logical-view.md:96`) and work paragraph (`:100`), the verdict extension point row, and design.md's judges paragraph (`docs/design.md:95`) state the rule "outside `items_dir`"; design.md's "No completion from bookkeeping" is at `docs/design.md:84`.
- Under the runner the ship session runs `done` before the runner's `pr` (`steps/ship.md:110`) and the runner runs `gate`, `evidence` and `pr` after the session (T-041, `internal/runner/ship_tools_test.go:80`), so AC-1's precondition (a gate record at the head after the done commit) is what a studiolo ship produces.
- The `pr` fixture takes extra adapter text: `factorytest.ShipPRRepo(t, extra)` (`cmd/factory/internal/factorytest/ship.go:48`, adapter written at `:66`); D-041's tests are in `cmd/factory/prtest/pr_test.go:258` (`TestPRAfterABaseMerge`) and the state's in `internal/state/state_test.go` (the D-041 block ending at `:745`, `TestWork` after it).
- This repository's adapter `.claude/factory.yml` names no `bookkeeping`; `examples/studiolo.factory.yml` exists and documents fields in comments (`judge_rounds` at `:72`).
- The item cites "D-206": that is studiolo's decision, not this repository's (`docs/decisions/` has no D-206); nothing here depends on it.

## Stages

### Stage 1: the field, its refusals, and the engine's reading of work (AC-2, AC-3, AC-4, AC-5)

Files:

- `internal/adapter/adapter.go`: `Bookkeeping []string \`yaml:"bookkeeping"\``; in `Parse`, after `defaults()`, each entry checked and refused with `"<name>: bookkeeping entry %q <rule>"` for: empty or `.` ("names the whole repository"), absolute ("is absolute"), a `..` segment ("holds .."), equal to or under `items_dir` ("lies under items_dir <dir>"). Entries are kept as `path.Clean`'d, trailing `/` dropped. A method `(*Adapter) WorkPathspec() []string` returning `{"--", ".", ":(exclude)<items_dir>", ":(exclude,literal)<entry>"…}`: one pathspec for "the branch's work", used by state and tools.
- `internal/state/state.go`: `hasWork` uses `WorkPathspec`; `OwnWorkUnchangedSince` gets its own first test (a `git diff --name-only <sha> <ref>` with `WorkPathspec`) instead of `OnlyItemsChangedSince`, and its final diff uses `WorkPathspec`; `CleanMerge` allows a conflict whose path is under `items_dir` or a bookkeeping entry. `OnlyItemsChangedSince` is unchanged.
- `internal/state/rounds.go`: `sameSubject` for tests compares with the tests-verdict tree rule (the new first test), so a re-judge after a bookkeeping commit is the same round.
- Tests: `internal/adapter/adapter_test.go` (each refusal, cleaning, `WorkPathspec` with and without entries: with none it is exactly today's `-- . :(exclude)<items_dir>`); a new `cmd/factory/prtest/bookkeeping_test.go` for AC-2, AC-3, AC-4, running the binary (`factory --json status` / `state`) on `ShipPRRepo`/`ClaimRepo` fixtures with `bookkeeping: [docs/progress.md]` in the extra adapter text (AC-4 without it); AC-5 in `cmd/factory/statustest/cli_test.go` style, `cliRun` with its own `--config` adapter per bad entry, asserting a non-zero exit and stderr naming the entry and the rule; AC-4's "this repository's own items" part as a `tools/process` test that parses `.claude/factory.yml` and finds no `bookkeeping`, beside the Verification diff.
- Docs in the same commit (D-008): logical view adapter table row `bookkeeping`, the work paragraph and the tests verdict paragraph and the verdict extension point row; design.md's judges paragraph (`:95`) and a clause under "No completion from bookkeeping" (`:84`); `docs/gotchas.md` the tests-verdict bullet under "The engine reads git, not your checkout"; the decision file.

How the tests reach the system: the binary on fixture repositories with a bare origin (prtest, statustest), as D-041's tests do; unit tests only for parsing and the pathspec.

Leaves alone: `OnlyItemsChangedSince`, gate and smoke records, `conflicted`, `openPR`'s no-judge check, `namesHead`, the brief.

Mergeable alone: no adapter on the base names `bookkeeping` until an adopting repository adds it; with stage 1 only, such a repository's `pr` would still name the bookkeeping commit as unjudged and draft, so stage 2 should follow before studiolo sets the field.

### Stage 2: `factory pr` reads the same work (AC-1)

Files:

- `internal/tools/pr.go`: `unjudged`'s pathspec (`:311`) and `cleanMergeOf`'s diff (`:353`) use `WorkPathspec`; the stale text (`:396`, `:401`) says "outside <items_dir> and the bookkeeping paths" only when the list is non-empty, so this repository's bodies stay byte-identical. The head label (`:58`) and the gate/smoke sections are unchanged.
- `examples/studiolo.factory.yml`: `bookkeeping: [docs/progress.md]` with a one-line comment.
- `steps/inception.md`'s adapter field list if it enumerates fields (check; `make skills` after any step edit).
- Development view's `factory pr` row (`development-view.md:124`): one clause.
- Test: in `cmd/factory/prtest/bookkeeping_test.go`, `ShipPRRepo(t, "bookkeeping: [docs/progress.md]\n")`, then one commit in the worktree writing `docs/progress.md` and the item's `status: done`, then `factory gate T-1`, then `factory --json state T-1` and `factory --json status` read `verified`, next `sf-ship`; then `factory --offline pr T-1` with the fake `gh` (`shipGH`): no `--draft`, the Tests judge section says "It covers the pushed head", and `shipNotCheckedJudge(body)` is empty and never names that commit.

How the test reaches the system: the binary's `gate`, `state`, `status` and `pr` on the fixture, with the fake forge, as `TestPRAfterABaseMerge` does.

Leaves alone: what `factory done` commits; studiolo's own adapter (its repository).

## Decisions to record

### D-NNN — An adapter's `bookkeeping` paths are not a branch's work: they do not make the tests verdict stale, do not make work, and are not named as unjudged; the gate record still sees them

(The build takes the id from `make next-id P=D`; D-109 is free at the time of planning, another branch may take it first.)

**status**: proposed

**Context**: a branch's work is its change outside `items_dir` (D-017 §1, D-028, D-041). Studiolo's done tool commits a generated `docs/progress.md` with `status: done`, so every studiolo ship made its tests verdict stale and cost a judge session and a ship round for nothing (BUG-026, studiolo PR #321, 2026-11-16; T-042).

**Decision**:

1. The adapter gains `bookkeeping`: a list of repository-relative paths, a directory covering what is under it, no globs (agent's choice). Its name is design.md's word (agent's choice). Unset or empty, everything reads as before.
2. `adapter.Parse` refuses an entry that is empty or `.`, absolute, holds a `..` segment, or is `items_dir` or under it, naming the entry and the rule (agent's choice for empty and `.`: they would erase all work). Entries reach git as `:(exclude,literal)<entry>`, so `*` or `:` in a path is never pathspec magic (agent's choice).
3. Where it applies (agent's choice): a question of "is this the branch's work" reads outside `items_dir` and the list: `hasWork` (`building`, `filing`, the claim's preferred branch, D-020), the tests verdict (`OwnWorkUnchangedSince` and `CleanMerge`'s allowed conflicts, so a conflict only in a bookkeeping path is not the branch's own), the judge-round subject (`sameSubject`), and `factory pr`'s unjudged commits and merges. A question of "what did the gate test" or "what must reach the pull request" keeps `items_dir` only: the gate record and the smoke result (D-041 §4), `pr`'s head label and `namesHead`, `openPR`'s unpushed-code check, the brief's hint.
4. The gate record keeps its rule (agent's choice, the item's): a bookkeeping file is what the repository's tests check, so its change is the gate's to see; the runner reruns the gate after the ship session (T-041), which costs a command, not a session.
5. design.md's "No completion from bookkeeping" holds: a bookkeeping path never makes an item `built` or `verified`; it only stops a bookkeeping change from undoing one.

**Consequences**: a studiolo ship no longer goes back to the tests judge for its done commit. A branch whose only change outside `items_dir` is a bookkeeping path reads `claimed`/`planned` (and, with an open pull request, `filing`), so a build that only regenerates the bookkeeping file is not work. A wrong bookkeeping file is caught by the gate, not the judge. The list is the adapter's, read from the base (D-010), so an unmerged branch cannot widen it.

**Supersedes**: nothing; it narrows D-017 §1's and D-041 §1's "outside `items_dir`" and D-028's work by the adapter's list.

## Verification

- `make test-fast`, then `go test -count=1 ./cmd/factory/prtest ./cmd/factory/statustest`, then `make check`.
- `go test -count=1 -run 'Bookkeeping' ./cmd/factory/prtest ./internal/adapter ./internal/state` shows each AC's test by name (`T-042 AC-n` in each subtest name).
- AC-4 by hand, on this repository: `git fetch && git worktree add /tmp/t042-base origin/main && (cd /tmp/t042-base && make build)`, then `/tmp/t042-base/bin/factory --repo . status --all --json > /tmp/base.json`, `make build && bin/factory status --all --json > /tmp/head.json`, and compare each item's `state` and `next` (`jq -S '[.[]|{id,state,next}]'`): identical except T-042's own row. Remove the worktree after.
- AC-5 by hand: `bin/factory --config /tmp/bad.yml status` with `bookkeeping: [/etc/x]`, `[../x]`, `[docs/work-items/x]` each exits non-zero naming the entry.
- `make check` covers the architecture conformance test (the new field in the logical view).

## For the build session

- `OnlyItemsChangedSince` is shared with the gate record, the smoke result and `sameSubject`: do not add the list there. `OwnWorkUnchangedSince` must get its own first test, or the gate record goes current across a bookkeeping change (breaking the kept rule).
- Pass entries as `:(exclude,literal)<entry>`: plain `:(exclude)` reads `*` and `?` as globs, and an entry starting with `:` as magic. `literal` still matches a directory's contents by prefix.
- Validate after `defaults()` in `Parse`, or an adapter that leaves `items_dir` unset compares against `""` and `docs/work-items/x` passes. Compare cleaned paths with a trailing `/` (`docs/work-items-old` is not under `docs/work-items`).
- `pr`'s head label (`pr.go:58`) and `namesHead` (`state.go:1024`) must keep one pathspec; change both or neither (this plan: neither).
- Keep this repository's `pr` body byte-identical with no list (the stale text's wording only changes when the list is non-empty): `shipped.md` and the body must not change across runs (D-024 §2).
- Adding the yaml field without its logical-view row fails `make check` (`tools/process/architecture_test.go:119`). If the development view's `internal/adapter` row lists its exports, add `WorkPathspec`.
- The command-test packages take about a minute each (D-105); run them by name, not through `make test-fast`.
- Write into `docs/gotchas.md` (under "The engine reads git, not your checkout", the tests verdict bullet): a `bookkeeping` path keeps the tests verdict current and is not work, but still makes the gate record stale, so a ship that commits it before `pr` needs the gate rerun (the runner does it).
- `ClaimRepo`'s fixture item has no plan and no spec verdict; AC-2's `claimed` may come with next `sf-judge-spec`. Assert the state, not the next, or write a spec verdict in the fixture.

## Read first

- `docs/architecture/logical-view.md#work-items`
- `docs/architecture/logical-view.md#the-adapter`
- `docs/architecture/logical-view.md#for-the-next-milestones`
- `docs/architecture/development-view.md#commands-and-the-code-behind-them`
- `docs/architecture/development-view.md#test-layers`
- `docs/decisions/D-041.md`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
