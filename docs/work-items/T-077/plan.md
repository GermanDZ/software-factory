# T-077 plan: An adapter can name a product directory of personas and journeys, each journey naming its personas and the expectations written before any walk, and `factory journeys` lists them with the walks a study would run

## Owner questions

None.

## Answers taken

- M4 is product feedback; personas, journeys, walks and studies are files under the one directory the adapter names as `product:`; `repeats` defaults to 2; `filings` defaults to 0 (observe), at most 5; personas and journeys are read from the base (D-140 §1, §4, §5.6, §5.8, §6).
- The engine adds no check and grades nothing: `factory status` never reads the product directory, and a malformed journey is a configuration error `factory journeys` reports, as a bad `verify:` path is for every command (D-001, D-140 §7, D-123 §2).
- What a branch or the checkout holds never chooses what the engine trusts; the base's copy is read (D-010). A repository that wants a branch's edits to `product.dir` reported lists it in `checks:` (D-117, D-140 §5.8).
- `factory journeys` is one of factory's own commands, so it shadows a tool of that name (D-012 §4, D-140 Consequences).
- The views change in the same commit as the code that makes them stale (D-008).
- No question reaches the owner: nothing here is irreversible, outside the repository, or a change of scope beyond D-140, which the owner accepted. Every other call below is marked "(agent's choice)".

## Facts

- The adapter names its repository paths as plain string fields with a `check<Field>` each, run from `Parse` after `defaults()`: `Review` and `Verify` at `internal/adapter/adapter.go:105`, `:112`; `checkVerify` refuses spaces around, `.`, absolute and `..` and cleans the path, naming the field, at `internal/adapter/adapter.go:197-212`; `Parse` calls the checks at `:421-436`.
- A field whose zero differs from unset is a pointer (`JudgeRounds *int`, `internal/adapter/adapter.go:68`; refused below 0 at `:418-420`, defaulted at `:495-498`). A nested, optional block is a pointer whose nil means off (`Inbox *Inbox`, `:84`, `:271-274`).
- `defaults()` is at `internal/adapter/adapter.go:479-511`; the views' extension point for "An adapter field" is `adapter.Adapter`, `defaults()`, the logical view's table, `examples/*.yml`, the inception step (`docs/architecture/logical-view.md:243`, `docs/architecture/development-view.md:224`).
- The verify path's unit test is the shape to copy: `internal/adapter/verify_test.go:8-32` (`TestVerify`, each refused entry checked for the field's name and the rule).
- `factory`'s own commands are the list `cli.Commands` at `cmd/factory/internal/cli/cli.go:97`, each with a line in `Usages` (`:468-484`); `help_test.go:93-110` runs `-h` on every entry of that list, so a new command without a `Usages` line fails it.
- `factory tools` is dispatched after the adapter is loaded and before the engine is built (`cmd/factory/internal/cli/cli.go:205-217`): the place for a command that needs the adapter and git, not item state. A global `--json` is parsed at `:105` and `tools` also takes its own `--json` (`:208-216`).
- The adapter comes from `loadAdapter` (`cmd/factory/internal/cli/cli.go:518-529`): `--config`, else `adapter.FromBase`, else the checkout. `a.Base` stays a short name until `state.New` resolves it with `adapter.ResolveBase` (`internal/state/state.go:217-223`, `internal/adapter/adapter.go:618`); a command that skips the engine must resolve it itself.
- Files are read at a ref through `gitcat.Reader`: `Tree(ref:dir)` lists a directory, `ok` false when it is missing (`internal/gitcat/gitcat.go:161-180`), `Read` gives a blob (`:84`). `items.LoadCat` is the pattern: tree, then each blob, a missing directory meaning none (`internal/items/items.go:142-177`).
- `items.Frontmatter(b, v)` decodes the YAML between the `---` lines and returns the body (`internal/items/items.go:188-208`); an item's criterion id is `^\s*(AC-\d+)\b` (`:43`), so `AC-1` never reads as `AC-10`.
- `items` imports only `gitcat`, and `adapter` imports no package of this module (`docs/architecture/development-view.md:71-109`, invariant at `:208`); a new `internal/product` importing `gitcat` and `items` keeps the graph one-way.
- The architecture test fails when an adapter field or an `adapter.Session` field is missing from the logical view (`tools/process/architecture_test.go:119-124`), and when a package is missing from the development view's package map.
- This repository's `checks:` are `Makefile`, `tools/process/`, `steps/judge-*.md`, `.claude/factory.yml` (`.claude/factory.yml`, line `checks:`): a change to any of them needs a decision the branch adds that names the path, or the tests judge finds it (D-117 §4, §6).
- The command tests' fixture is `cliRepo` (`cmd/factory/statustest/cli_test.go:32-50`): a clone with a bare origin, T-1 claimed on the pushed branch `feat/T-1-claimed`, extra files committed on the base; `cliRun` runs the real binary with `--repo`, `--config`, `--offline` and returns stdout, stderr and the exit code (`:54-70`); `rulesConfig(t, more)` writes `cliAdapter` plus `more` as a `--config` file (`cmd/factory/statustest/rules_test.go:103-108`).
- `examples/studiolo.factory.yml:23` and `steps/inception.md:76` carry the commented `verify:` line the new `product:` line sits beside; `examples/kaze.factory.yml` has none. Editing `steps/inception.md` needs `make skills` (CLAUDE.md).
- The `new` tool takes `item|plan|decision` only (`internal/tools/new.go:44-65`); a `Check` returning `""` runs without an item (`internal/tools/registry.go:216-230`), so templates for personas and journeys would fit there, but nothing needs them before T-078.
- The code matches the item's claims: the adapter names items, decisions, review rules and verify (`internal/adapter/adapter.go:26`, `:44`, `:105`, `:112`) and no product directory; nothing in the module reads personas or journeys (`grep -rn persona internal cmd` finds none).

## Stages

Invariants kept (from the views' "For the next milestones"): dependencies point one way, `adapter` and `items` import no new package; the read-only commands have no side effect (`journeys` writes nothing); a state is derived from git and the engine stores nothing (no state, row or route reads the product directory); every package and adapter field is in the views. Extension points used: "An adapter field", "A CLI command", "A package".

### Stage 1: the adapter's `product:` (AC-4)

Adds to `internal/adapter/adapter.go`: a field `Product *Product \`yaml:"product"\`` and a type `Product { Dir string \`yaml:"dir"\`; Repeats *int \`yaml:"repeats"\`; Filings *int \`yaml:"filings"\` }`, with `DefaultRepeats = 2`, `MaxFilings = 5`; `defaults()` fills `Repeats` (2) and `Filings` (0) when `Product` is non-nil; `checkProduct(name)` runs from `Parse` after the others and refuses, naming `product.dir`, `product.repeats` or `product.filings`:

- `dir` empty (agent's choice: a declared product must name its directory), with spaces around it, `.` after cleaning, absolute, or holding `..`; it keeps `dir` cleaned, as `checkVerify` does;
- `repeats` below 1;
- `filings` below 0 or above 5.

A bare `product:` (YAML null) is nil, off, as for `inbox:` (agent's choice). No accessors: the command reads `*a.Product.Repeats` after `Parse`; an adapter built in code goes through `Defaults()`, which fills them too.

Tests:
- `internal/adapter/product_test.go` `TestProduct`: unset is nil; `product: {dir: ./docs/product/}` reads `docs/product`, repeats 2, filings 0; stated repeats and filings kept; each refused value names `product` and the rule (`T-077 AC-4` in the subtest names).
- `cmd/factory/statustest/product_test.go` `TestProductAdapter` "T-077 AC-4: …": `cliRun(dir, cfg, "status")` with `rulesConfig(t, "product: {dir: …}\n")` for `/abs`, `.`, `docs/../..`, `repeats: 0`, `filings: -1`, `filings: 6`: exit non-zero, stderr names `product`. This reaches the system as the binary on a fixture clone.

Docs in the same commit: the logical view's adapter table gains a `product` row (`dir`, `repeats`, `filings`, their defaults and refusals, read from the base, T-077, D-140, the new decision); the development view's "The adapter on its own" test row names `product_test.go`; `examples/studiolo.factory.yml` and `examples/kaze.factory.yml` gain a commented `# product: {dir: docs/product}` line; `steps/inception.md` gains one beside its `verify:` line, then `make skills`.

Leaves alone: `.claude/factory.yml` (this repository names no `product:` until T-078 writes its first personas, agent's choice); `tools/process/` (the architecture test already fails on a missing top-level field; adding `adapter.Product{}` to its loop would touch a `checks:` path, so it is not done here).

### Stage 2: `internal/product` and `factory journeys`, listing (AC-1, AC-2, AC-5, AC-6)

Adds `internal/product/product.go`:

- `Persona { ID, Name string; Path string }`, `Expectation { ID, Kind, Text string }`, `Journey { ID, Title string; Personas []string; Seed string; Expectations []Expectation; Path string }` (raw `expectations` read as `[]string` and parsed), `Product { Personas map[string]Persona; Journeys []Journey }`.
- `Load(cat *gitcat.Reader, ref, dir string) (Product, error)`: the trees `ref:dir/personas` and `ref:dir/journeys` (a missing one is empty), each `.md` blob whose name does not start with `_` (so a `_TEMPLATE.md` is skipped, agent's choice), frontmatter by `items.Frontmatter`. Journeys sorted by their number (`J-2` before `J-10`, agent's choice).
- `ExpectationRe = ^E-(\d+) \[(outcome|experience)\] (\S.*)$` (agent's choice: one space each, text required), mirroring `items.ACRe`.
- `(j Journey) Walks(repeats int) int` = `len(j.Personas) * repeats`.

Adds to `cmd/factory/internal/cli/cli.go`: `"journeys"` in `Commands` and `Usages` (`usage: factory journeys [--json]`); dispatched beside `tools`, after `loadAdapter` and before `newEngine`, with its own `--json` and the global one. With `a.Product == nil` it prints `no product directory is declared: the adapter has no product:` and returns nil (exit 0). Otherwise `adapter.ResolveBase(repo, a.Base)`, a `gitcat.New(repo)` closed on return, `product.Load(cat, full, a.Product.Dir)`. Text (agent's choice):

```
JOURNEY  PERSONAS     EXPECTATIONS  WALKS  TITLE
J-01     owner        2             2      …
total: 2 walks (1 journeys × their personas × 2 repeats)
```

`--json` (agent's choice of shape): `{"base": "origin/main", "dir": …, "repeats": 2, "personas": [{"id","name"}], "journeys": [{"id","title","personas","seed","expectations": [{"id","kind","text"}],"walks"}], "walks": N}`; with no `product:`, `{"declared": false, "journeys": [], "walks": 0}`. A product directory missing at the base prints the header, no rows and `total: 0 walks` (agent's choice).

Tests in `cmd/factory/statustest/journeys_test.go` (`TestJourneys`), each a `t.Run` named `T-077 AC-n: …`, on `cliRepo` with `docs/product/personas/owner.md` and `docs/product/journeys/J-01.md` (personas `[owner]`, two expectations, a seed) committed on the base, through `cliRun`:
- AC-1: the J-01 row holds `owner`, `2` expectations and `2` walks; the last line names 2 walks; a second fixture variant with `repeats: 3` and two personas reads 6, so the product is personas × repeats, not a constant.
- AC-2: `--json` decodes; J-01's id, title, personas, seed and both expectations' id, kind and text match the file.
- AC-5: the claim branch edits J-01 (a third expectation) and pushes; the checkout edits it uncommitted; output equals the base-only output.
- AC-6: with `cliAdapter` alone, `journeys` exits 0 and prints the not-declared line; `status --all` with a config holding `product: {dir: docs/product}` and with the key removed print the same stdout on one fixture.

Adds `internal/product/product_test.go` for `Load` on a `gitfixture` repository (sort order, `_` files skipped, missing directories) where it is cheaper than the binary; criteria are named in the command tests.

Docs in the same commit: development view's package map row for `internal/product`, the dependency graph (`CLI --> PRODUCT`, `PRODUCT --> CAT`, `PRODUCT --> ITEMS`), the sentence under it, the commands table row `factory journeys [--json]`, a test-layer row; logical view: a short "Personas and journeys" section after "The adapter" (the formats, read from the base, no state); `docs/architecture/scenarios/T-077.md` quoting the AC-1, AC-2, AC-5, AC-6 tests; `CLAUDE.md`'s commands line gains `bin/factory journeys`; the decision file (below).

Leaves alone: `factory status` and `state` (no rows for journeys, item's Out); `internal/tools/new.go` (no `new persona|journey`, agent's choice, see the decision).

### Stage 3: the faults `factory journeys` refuses (AC-3)

`product.Load` collects every fault, each `<path>: <fault>`, sorted by path, and returns them joined as one error (agent's choice: all at once, so one fix round sees them all); the command exits 1 and prints them on stderr, as any command error. The faults:

- a persona whose `id` is not its file name less `.md`;
- a journey whose `id` is not its file name less `.md`, or not `J-<n>` (agent's choice);
- a journey that names a persona with no file under `personas/`;
- a journey with no `personas` (agent's choice: it has no walk);
- a journey with no `expectations`;
- an expectation line not matching `ExpectationRe` (`E-n [outcome] …` or `E-n [experience] …`), quoting the line;
- an expectation id repeated in its journey, compared as the whole `E-n` string, so `E-1` and `E-10` are distinct;
- a file whose frontmatter does not parse (agent's choice; it names the file and git's or yaml's message).

Tests: `TestJourneys` subtests `T-077 AC-3: …`, one fixture per fault through `cliRun`, each asserting a non-zero exit and stderr naming the file and a word of the fault; one fixture with `E-1` and `E-10` exits 0. Scenario `T-077.md` gains the AC-3 test.

Leaves alone: anything a walk or a study reads (T-079, T-080); `seed` is not checked against anything (the stage command that understands it is T-079's).

## Decisions to record

One file, `docs/decisions/D-NNN.md` (the build takes the id from `make next-id P=D`), written in stage 1 and finished in stage 2 (decisions are edited freely until accepted):

> # D-NNN — A product directory holds personas and journeys in fixed formats, read from the base; the adapter's `product:` names it with `repeats` and `filings`, and `factory journeys` lists the journeys and the walks a study would run
>
> **Date**: 2026-11-2x
>
> **status**: proposed
>
> **Origin**: T-077's item and plan, under D-005 and D-140 §4, §5; every point is the agent's choice.
>
> **Context**: D-140 makes product feedback M4 and puts personas, journeys and studies under one directory the adapter names. T-078 writes them, T-079 walks them, T-080 studies them; each needs the same formats, and the owner should see a study's cost (its walks) before starting one.
>
> **Decision**:
>
> 1. `product:` in the adapter is `{dir, repeats, filings}`. `dir` is repository-relative and required when `product:` is set; `adapter.Parse` refuses it empty, with spaces around it, `.`, absolute or holding `..`, naming `product.dir`, and keeps it cleaned. `repeats` defaults to 2 and must be 1 or more; `filings` defaults to 0 (observe, D-140 §6) and must be 0 to 5 (D-050 §4's cap). `filings` is validated here though T-080 is what reads it. A bare `product:` is off.
> 2. A persona is `<dir>/personas/<slug>.md`: frontmatter `id` (the slug, the file name) and `name`, then prose: who they are, what they want from the product, what they know and do not, the words they use, how long they keep trying.
> 3. A journey is `<dir>/journeys/J-<n>.md`: frontmatter `id` (the file name), `title`, `personas` (slugs, at least one, each with a file), `seed` (a name the repository's stage command understands, T-079) and `expectations`, at least one, each `"E-n [outcome] …"` or `"E-n [experience] …"`; its body is the task in the persona's words, never the clicks or commands. An expectation's id is unique in its journey and compared whole, so `E-1` never counts for `E-10`, as for `AC-n`. Files whose name starts with `_` are skipped, so a template can sit beside them.
> 4. Personas and journeys are read at the base (`gitcat` at the resolved `Adapter.Base`), never the branch or the checkout (D-010, D-123 §1). Listing `product.dir` in `checks:` to have a branch's edits reported is the repository's choice (D-117, D-140 §5.8).
> 5. `factory journeys [--json]` prints one row per journey (id, personas, expectation count, walks = personas × `repeats`, title) and a last line with the total, or, with `--json`, each journey's id, title, personas, seed, expectations (id, kind, text) and walks. With no `product:` it says none is declared and exits 0. A malformed file is a configuration error: it prints every fault, each naming the file, and exits 1. It is no check on work and gates nothing (D-001): `factory status`, the states and the runner never read the directory.
> 6. No `factory new persona|journey` template yet: T-078's step carries the formats; a template can join the `new` tool when a person writes them by hand.
> 7. This repository's adapter names no `product:` until T-078 merges its first personas and journeys.
>
> **Consequences**: T-078, T-079 and T-080 read one format through `internal/product`. A repository that edits a journey on a branch sees nothing change in `factory journeys` until it merges. `factory journeys` shadows a tool of that name (D-012 §4).
>
> **Supersedes**: nothing.

## Verification

- Stage 1: `go test -count=1 ./internal/adapter -run TestProduct`; `go test -count=1 ./cmd/factory/statustest -run TestProductAdapter`; `make skills` after editing `steps/inception.md`, then `git diff --stat skills/` shows only `skills/inception/SKILL.md`.
- Stage 2: `go test -count=1 ./internal/product ./cmd/factory/statustest -run 'TestJourneys|TestProduct'`; `go test -count=1 ./cmd/factory -run TestHelp` (the new command's `-h`); by hand on a scratch clone: `bin/factory --config <tmp>/factory.yml journeys` and `--json` with one persona and one journey on `origin/main`, then edit the journey uncommitted and see the same output.
- Stage 3: `go test -count=1 ./cmd/factory/statustest -run TestJourneys`; by hand, one bad journey prints its path and fault and `echo $?` reads 1.
- Every stage: `make test-fast` while working, `make check` before the last commit (the architecture and scenarios tests in `tools/process` read the views and `scenarios/T-077.md`).

## For the build session

- `help_test.go` runs `-h` on every entry of `cli.Commands`: add `journeys` to `Usages` in the same edit, and to the `factory` usage line.
- `a.Base` is a short name when `journeys` runs before the engine: resolve it with `adapter.ResolveBase` before reading through `gitcat`, or a tag named `origin/main` could choose what is read (D-010 §5).
- Do not edit `.claude/factory.yml` or `tools/process/`: both are this repository's `checks:`, and a change there needs the decision to name the path or the tests judge fails the branch (D-117). The architecture test already reads top-level adapter fields, so `product` must be in the logical view's table; `dir`, `repeats` and `filings` are not checked by name.
- `defaults()` runs before the `check*` functions: fill `Repeats` only when nil, so `repeats: 0` stays 0 and is refused, not replaced by 2.
- yaml.v3 decodes `product:` with no value to a nil pointer and `product: {}` to an empty struct: the first is off, the second is refused for its missing `dir`.
- A fixture's `cliAdapter` has `forge: none` and `judges: [questions, tests]`; AC-6's comparison uses `status --all` so ready items are listed too, and the two configs must differ only by the `product:` line.
- `cliRepo` commits extra files on the base before the claim branch; AC-5's branch edit must be pushed (`git push origin feat/T-1-claimed`) and the checkout edit left uncommitted on `main`.
- The new scenario is `docs/architecture/scenarios/T-077.md`; every test it quotes must exist by that exact `t.Run` name (`TestScenariosQuoteRealTests`).
- `make skills` regenerates `skills/inception/SKILL.md` from `steps/inception.md`; never edit the skill.
- Move the traps above that outlive this item (the nil-versus-`{}` reading of `product:`, journeys read at the base) into `docs/gotchas.md` under "The engine reads git, not your checkout".

## Read first

- `docs/architecture/logical-view.md#the-adapter`
- `docs/architecture/logical-view.md#for-the-next-milestones`
- `docs/architecture/development-view.md#package-map`
- `docs/architecture/development-view.md#commands-and-the-code-behind-them`
- `docs/architecture/development-view.md#for-the-next-milestones`
- `docs/architecture/scenarios/T-048.md`
- `docs/decisions/D-140.md`
- `docs/gotchas.md#the-engine-reads-git-not-your-checkout`
