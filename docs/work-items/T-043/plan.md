# T-043 plan: The ShareShed benchmark is in git, so make bench B=shareshed can run for a release and score its result against a held-out scenario suite

## Owner questions

None.

## Answers taken

- **The paid run is not part of this item.** Running `make bench B=shareshed` for real (about $52 plus the judges) and committing `benchmarks/shareshed/reports/<tag>.json` is the owner's, at a release (item Scope; D-030 Consequences; D-019 §2). No stage spends money beyond its own session, so D-005's money case is not reached.
- **The tool is not changed.** `tools/bench` already runs the holdout from `benchmarks/<name>/holdout/run <result>` with `BENCH_SCRATCH`, parses TAP and reports `holdout.total` (D-030 §3, §5). This item adds the content and the tests; the follow-ups in T-016's ship notes stay out (item Scope).
- **The holdout's author never reads a generated repository** (D-019 §4, T-016's Notes, the item's Notes). This plan was written reading, of the main checkout's ignored `benchmarks/shareshed/`, only lines 72–129 of the one prompt file the item names; the stub is written from the appended section alone.
- **The conformance check is a test of this repository, not an engine rule** (D-001; item Scope).
- **Owner questions are `None.`** Every call below (the interface the section states, how the administrator is chosen, the holdout's language, where the stub and tests live) is how this item fills a contract D-030 and D-019 §3 already set; none changes scope, a success measure, safety or privacy. Each is a proposed decision the owner judge reads (D-054, D-071).

## Facts

- The brief exists only in the ignored prompt file `benchmarks/shareshed/shareshed/.git/factory/sessions/20261107-192805-inception-inception.json.prompt.md` of the main checkout (129 lines). Under `## The stakeholder brief (stakeholder-brief.md)` (line 72) it is fenced in ```` ````markdown ```` (line 74) and ```` ```` ```` (line 129); the brief itself is lines 75–128, from `# Stakeholder Brief — ShareShed` to `- Anything beyond a single neighborhood.`, ending in a newline.
- Checked while planning: `sed -n '75,128p' <prompt>` hashes to `1b31c49e3cc8ac80f7b7cb63aff34830b7fc19f4e008258efa14e171877da15a`; those 54 lines plus one empty line (`{ sed -n '75,128p' <prompt>; echo; }`, the prefix of `brief.md` before the new heading under the layout in Stage 1) hash to `1eed28f362b4aab92f998e1f64605a3efc706f2283522c33a57157f5554ea942`. The build recomputes from its file; these are what it should get.
- The brief's own sections are `# Stakeholder Brief — ShareShed` and six `##` sections ending with `## Explicitly out of scope (for now)` (prompt lines 75, 80, 84, 97, 106, 116, 124). It names no interface, no start command and no administrator mechanism.
- `.git/info/exclude` of the main checkout now holds `/benchmarks/shareshed/shareshed*` (line 18), not `/benchmarks/`: `git check-ignore -v benchmarks/shareshed/brief.md` prints nothing (exit 1). So `git add benchmarks/...` works without `-f`, and `docs/gotchas.md:46` ("`/benchmarks/` is in the main checkout's `.git/info/exclude` … use `git add -f`") is stale.
- `bench` takes `-benchmarks` (default `benchmarks`) and `-name`, requires `<benchmarks>/<name>/brief.md` to be a regular file (`tools/bench/main.go:40`, `:52-56`), copies only it (`:75-83`), and runs the holdout from its absolute directory against `<out>/result` (`:144-153`).
- `runHoldout` refuses a `run` that is not executable (`tools/bench/report.go:126-129`), runs it with `cmd.Dir` the holdout directory and `os.Environ()` plus `BENCH_SCRATCH=<out>/holdout-scratch` (`:135-137`), in its own process group that it SIGKILLs at the timeout (`:138-139`), with `WaitDelay` 5s (`:140`); stdout is captured to a buffer (`:141-142`).
- `parseTAP` takes the first `1..N` as the total, numbers checks by their TAP number (or the next one), keeps the first line per number, and counts an unreported check as failed (`tools/bench/report.go:77-121`). So a holdout that prints `1..10` and then dies counts 0 of 10, total 10; one that prints nothing has total 0 and an error.
- `Holdout.Total` is `report.json`'s `holdout.total` (`tools/bench/report.go:62-68`).
- `tools/bench`'s tests build `factory` once (`tools/bench/bench_test.go:22-52`), put the fake `claude` `benchFake` first on `PATH` with `benchEnv` (`:60-108`), and call `bench` with `-benchmarks testdata` (`:116-122`). `benchFake` ignores the brief: its result is a Go module with one passing test and no `Makefile` (`:79-87`). `holding` scans every file and every git object under a directory for a marker (`:149-181`).
- `tools/process` tests read the tree at `const root = "../.."` (`tools/process/conformance_test.go:17`); the package map test skips `testdata`, dot-directories and any directory holding `go.mod` or `.git` (`tools/process/architecture_test.go:45-56`). So a stub under `tools/process/testdata/` with its own `go.mod` is no package of this module.
- `make lint` runs `gofmt -l .` over the whole tree, `testdata` included, and `go vet ./...`, which skips `testdata` (`Makefile:24-26`). A Go stub in `testdata` must be gofmt-clean.
- Scenario 19 is "The owner runs the pinned benchmark"; its last line says "The ShareShed benchmark and its holdout are T-016's third stage" (`docs/architecture/scenarios/19.md`, "Not proved by a test"), stale once this item lands. Its heading is frozen (`tools/process/scenarios_test.go:20-60`), its body is not. Every test a scenario quotes must be a real `t.Run` or `func Test` name (`tools/process/scenarios_test.go:237`).
- The views already name the deployment piece: `docs/architecture/physical-view.md:92` ("A benchmark | `benchmarks/<name>/` with `brief.md` and `holdout/`"). The development view's `tools/process` row and test-layer row (`docs/architecture/development-view.md:45`, `:144`) list its tests and will need the new ones.
- On this machine `/bin/sh` is bash 3.2 in POSIX mode; `curl`, `make` and `awk` are on `PATH`. `jq` is not assumed.

## Stages

Three stages, each one session and mergeable alone. Invariants kept (development and physical views, "For the next milestones"): no engine package changes, nothing in the engine reads `benchmarks/` or the report (D-001), the output directory stays outside the checkout and the holdout is never copied into it (D-030). Extension point used: "A benchmark" in the physical view (`benchmarks/<name>/` with `brief.md` and `holdout/`, run by `make bench`).

### Stage 1: the brief and its interface section (AC-1)

Adds:
- `benchmarks/shareshed/brief.md`: prompt lines 75–128 byte for byte, one empty line, then `## How the association will try it` as the file's last `##` section (draft decision A). The section has, in this order: a paragraph on starting (`make serve` in the repository's root; listens on `127.0.0.1:$PORT`; keeps its data under `$DATA_DIR`, an empty directory on first start; JSON in and out; `Authorization: Bearer <token>`; dates are UTC days `YYYY-MM-DD`, ranges inclusive; a tool is available when no unreturned reservation covers today; the first member to sign up is the administrator and is approved at once), then six `###` subsections, each with a request line and an answer line:
  - `### Sign up`: `POST /api/members` `{"name","email"}` → `201` `id`, `token`, `approved` (false, true for the first member).
  - `### Approve a member`: `POST /api/members/{id}/approve` as the administrator → `200` `id`, `approved` true; as anyone else `403`. `GET /api/members/{id}` → `200` `id`, `name`, `approved`, `rating_count`, `rating_average`.
  - `### List a tool`: `POST /api/tools` `{"name","condition"}` as an approved member → `201` `id`, `owner`, `available` true; unapproved `403`. `GET /api/tools/{id}` → `200` `id`, `name`, `owner`, `available`; `GET /api/tools` → `200` an array of those.
  - `### Reserve it`: `POST /api/tools/{id}/reservations` `{"from","to"}` as an approved member → `201` `id`, `tool`, `from`, `to`; dates overlapping an unreturned reservation of the tool `409`; unapproved `403`.
  - `### Return it`: `POST /api/reservations/{id}/return` as the tool's owner → `200` `id`, `returned` true.
  - `### Rate the lender`: `POST /api/reservations/{id}/rating` `{"stars": 1-5}` as the borrower, after the return → `201` `stars`; the lender's `rating_count` and `rating_average` include it.
  Fields named are at the top level of the answer; other fields may be there too.
- `benchmarks/README.md`: what a benchmark is (`brief.md` and `holdout/run`); the holdout contract (argument `<result>`, run from its own directory, `BENCH_SCRATCH`, TAP `1..N`, an unreported check is failed, it never writes `<result>`; D-030); who may author a holdout (a session that has read no generated repository, D-019 §4); how to run `make bench B=shareshed [O=] [BUDGET=] [MAX=]` and what it costs; that `reports/<tag>.json` is committed by hand at a release; and one line `shareshed brief sha256: <hex>` with the hash of `brief.md`'s bytes before the line `## How the association will try it` and the command that computes it (`sed '/^## How the association will try it$/,$d' benchmarks/shareshed/brief.md | shasum -a 256`). Stage 2 adds the holdout's language and why (draft decision B).
- `tools/process/benchmarks_test.go`, `TestShareShedBrief` "T-043 AC-1: the ShareShed brief ends with one section naming make serve, $PORT, $DATA_DIR and the request and answer of each of the six scenarios, and the text before it hashes to the sha256 in benchmarks/README.md": the last `## ` heading is the section, and it is the only one with that name; the section holds `make serve`, `$PORT`, `$DATA_DIR`; each of the six `###` subsections named above holds a line matching `(GET|POST) /api/`, a three-digit status and at least one backticked field; the sha256 of the prefix equals the README's 64-hex value.
- `docs/decisions/D-NNN.md` for A (`make next-id P=D` right before writing).
- Docs: `docs/gotchas.md:46` rewritten (the exclude is now `/benchmarks/shareshed/shareshed*`; `benchmarks/` files add normally; keep "don't edit `info/exclude`"); `docs/architecture/scenarios/19.md` and the development view's `tools/process` rows name `TestShareShedBrief`.

Leaves alone: the holdout, the stub, `tools/bench`. `make bench B=shareshed` after this stage runs and reports the holdout's error "no executable …/run"; that is the tool's existing behaviour.

### Stage 2: the holdout, the stub and the conformance test (AC-2, AC-3, AC-4)

Adds:
- `benchmarks/shareshed/holdout/run` (mode 755, committed executable: `git ls-files -s` shows `100755`), POSIX `sh` with `curl` and `awk` (draft decision B). It:
  1. prints `1..10` before anything that can fail;
  2. copies `$1` to `$BENCH_SCRATCH/result` (`cp -R`; a `mktemp -d` when `BENCH_SCRATCH` is unset) and makes `$BENCH_SCRATCH/data`; never writes `$1`;
  3. picks a free port (`HOLDOUT_PORT` if set, else a random one in 20000–60000 that `curl` finds closed, a few tries) and starts `PORT=… DATA_DIR=… make serve` in the copy in the background, its stdout and stderr to `$BENCH_SCRATCH/serve.log`;
  4. waits until `GET /api/tools` answers any HTTP status, at most `HOLDOUT_START_SECONDS` (default 120) and only while the server process lives; if it never answers, prints `not ok n - <name> # the server did not start` for all ten and goes to 6;
  5. runs the scenarios in this order and prints each check in number order:
     1 sign up (admin first, then lender L: `201`, `id`, `token`, `approved` false); 2 be approved (admin approves L and borrower B: `200`, `approved` true, and `GET` shows it); 3 lend a tool (L: `201`, `id`, `owner` = L, `available` true); 4 reserve it (B, today to today: `201`, `id`, `tool`; then `GET` the tool reads `available` false, kept for 9); 5 return it (L: `200`, `returned` true); 6 rate (B, 5 stars: `201`); 7 an overlapping reservation is refused (B: 2099-06-01..05 `201`, 2099-06-03..07 `409`, 2099-06-06..08 `201`); 8 an unapproved member cannot reserve (newcomer N signs up, reserves 2099-09-01..02: `403`); 9 a returned tool is available again (`available` false after 4 and true after 5); 10 the rating shows on the lender (`GET /api/members/L`: `rating_count` 1, `rating_average` 5);
  6. stops the server: TERM to every descendant of the background job (found recursively with `pgrep -P`), KILL after 5s, from a `trap` on EXIT, INT and TERM too; then exits 0.
  A small `awk` function reads a top-level field of a JSON object (string or number, any whitespace), so ids, tokens and booleans are read without `jq`.
- `tools/process/testdata/shareshed-stub/`: `go.mod` (`module shareshed-stub`, no requirements), `main.go` (a `net/http` server of the section's interface, in memory, `mkdir -p $DATA_DIR`), `Makefile` (`serve:` → `go run .`). Written from `brief.md`'s appended section alone. Four switches, each breaking one behaviour when set to `1`: `STUB_ACCEPT_OVERLAP` (an overlapping reservation gets `201`), `STUB_UNAPPROVED_RESERVES` (an unapproved member's reservation gets `201`), `STUB_RETURN_KEEPS_LOAN` (return answers `200` `returned` true, the tool stays unavailable), `STUB_HIDE_RATING` (the rating gets `201`, the lender's `rating_count` stays 0).
- In `tools/process/benchmarks_test.go`:
  - `TestShareShedHoldout` "T-043 AC-2: the holdout run against the stub copies it under BENCH_SCRATCH, starts make serve there, prints 1..10 with ok for all ten checks, stops the server and leaves the stub unchanged": runs `../../benchmarks/shareshed/holdout/run <abs stub dir>` from the holdout directory with `BENCH_SCRATCH=t.TempDir()`, `HOLDOUT_PORT` a port the test found free, and every `STUB_*` cleared; parses stdout (its own small parser: plan `1..10`, ten `ok`); checks `$BENCH_SCRATCH/result/go.mod` exists (it ran in the copy), the port refuses a connection afterwards, and a sha256 listing of every file under the stub is the same before and after.
  - `TestShareShedHoldout` "T-043 AC-3: with one stub switch set, the holdout fails the matching composition and passes the other nine": a table of the four switches against checks 7, 8, 9, 10; each run has exactly that one `not ok`.
  - `TestBenchmarksAreWellFormed` "T-043 AC-4: every directory under benchmarks/ has brief.md and an executable holdout/run, and a problem names the directory": a function `benchmarkProblems(dir string) []string` over the direct subdirectories of `dir` (files and dot-directories skipped); run on `root/benchmarks` it returns none; run on a temp tree with one directory lacking `brief.md` and one whose `holdout/run` is mode 0644 it returns one problem each, naming the directory.
- `benchmarks/README.md`: the holdout's language and why; the variables `HOLDOUT_PORT`, `HOLDOUT_START_SECONDS`; that the holdout needs `curl`, `awk` and `make`.
- `docs/decisions/D-NNN.md` for B and C.
- Docs: scenario 19 (the holdout's steps and the new tests; drop the stale "T-016's third stage" line); development view `tools/process` rows (`TestShareShedHoldout`, `TestBenchmarksAreWellFormed`, the stub fixture); `docs/gotchas.md` "Writing tests" for the traps below.

Leaves alone: `tools/bench`, the brief.

### Stage 3: `make bench B=shareshed` reaches the holdout (AC-5)

Adds, in `tools/bench/bench_test.go`:
- `TestBench` "T-043 AC-5: make bench B=shareshed with a fake claude reaches the holdout and writes report.json with its total of 10 checks, and copies no holdout file into the repository, origin or worktrees": `benchEnv(t, "0.5")`, then `bench` with `-name shareshed -benchmarks <moduleRoot>/benchmarks -out <temp> -factory factoryBin -budget 10`, the same flags the `Makefile` passes (`Makefile`'s `bench` target); `HOLDOUT_START_SECONDS=5` so the fake result's missing `serve` fails fast. It reads `report.json`: `holdout.total` is 10 and `holdout.checks` has ten entries. Then, for every file under `benchmarks/shareshed/holdout/`, `holding` on `<out>/repo`, `<out>/origin.git` and `<out>/repo-worktrees` (when present) finds none of its bytes.
- Docs: scenario 19 names the test; the development view's `tools/bench` test row says the real ShareShed is run once with the fake.

Leaves alone: the `Makefile` target itself (the test calls `bench` with its flags; scenario 19 already says the target is checked by hand), every other `tools/bench` behaviour.

## Decisions to record

Ids from `make next-id P=D` right before each file is written (Stage 1 writes A, Stage 2 writes B and C).

**A — The ShareShed brief gains a section naming how the residents' association will try the application: `make serve` and an HTTP JSON interface (agent's choice; T-016 plan draft B, never recorded).**
Context: the 2026-11-07 brief names no interface and the inception step names no start command (`steps/inception.md`); a holdout run from outside needs both, and T-018's smoke command starts the app but does not say how to drive it.
Decision: `benchmarks/shareshed/brief.md` is the 2026-11-07 brief, unchanged, plus one last section, "How the association will try it", stating `make serve`, `$PORT`, `$DATA_DIR`, bearer tokens, UTC dates, that the first member to sign up is the administrator, and the request and answer of sign up, approve a member, list a tool, reserve it, return it and rate the lender. The holdout uses only that section. The sha256 of the text before it is in `benchmarks/README.md`. Changing the section changes the benchmark: reports before and after are not compared.
Consequences: the generated application is shaped by the section (an HTTP JSON interface beside its pages); the holdout measures composition of features, not guessing an interface; the 2026-11-07 run is not comparable with the first report. The first-signup administrator keeps the variables to `$PORT` and `$DATA_DIR`; an application that seeds its own administrator fails checks 2 onward.

**B — The ShareShed holdout is POSIX `sh` with `curl` and `awk`, and stops its server by killing the server's descendants (agent's choice).**
Context: the holdout runs on the operator's machine against any generated stack; the item's draft preferred `sh` and `curl`, with Go as the fallback if JSON handling grew past a few `grep`s. Reading ids, tokens and booleans needs a field reader; a nested field would need a parser, so the section keeps every field the holdout reads at the top level.
Decision: `holdout/run` is `sh`; a 20-line `awk` function reads top-level JSON fields; no `jq`, no Go. The server starts in the holdout's own process group (no `set -m`), so `tools/bench`'s timeout kill reaches it, and the holdout stops it on exit by signalling every descendant (`pgrep -P`, recursively). It prints `1..10` first, so a result that never serves scores 0 of 10, not "no plan".
Consequences: the holdout needs `curl`, `awk`, `make` and `pgrep`; a check that needs nested JSON is a reason to move to Go, recorded as a new decision.

**C — The holdout is tested against a committed Go stub in `tools/process/testdata/shareshed-stub/`, and `benchmarks/` is checked by a `tools/process` test over the filesystem (agent's choice).**
Context: AC-2 and AC-3 need a server written from the section alone (D-019 §4); the factory's toolchain is Go, so a Go stub needs nothing new.
Decision: the stub is its own module under `testdata` (skipped by `go ./...` and the package map), started by `make serve` → `go run .`, with one `STUB_*` variable per broken behaviour. `TestShareShedBrief`, `TestShareShedHoldout` and `TestBenchmarksAreWellFormed` live in `tools/process/benchmarks_test.go`; the last checks the direct subdirectories of `benchmarks/` on disk, so an untracked directory there also fails `make check`.
Consequences: `make test` needs `curl`, `make` and `go` on `PATH` and starts five short-lived servers; the stub is not ShareShed and proves only that the holdout tells a right server from four wrong ones.

## Verification

- Stage 1: `go test -count=1 ./tools/process -run 'TestShareShedBrief|TestScenarios|TestDecisionsAreWellFormed' -v` names "T-043 AC-1"; `make check`; `git ls-files benchmarks` lists `benchmarks/README.md` and `benchmarks/shareshed/brief.md`. By hand, once: `diff <(sed -n '75,128p' <prompt>) <(sed '/^## How the association will try it$/,$d' benchmarks/shareshed/brief.md | sed '$d')` prints nothing (prompt: the path in Facts, in the main checkout); the README's hash is `1eed28f3…a942` if the layout above is kept.
- Stage 2: `go test -count=1 ./tools/process -run 'TestShareShedHoldout|TestBenchmarksAreWellFormed' -v` names "T-043 AC-2", "AC-3", "AC-4"; `make check` (gofmt covers the stub). By hand: `BENCH_SCRATCH=$(mktemp -d) benchmarks/shareshed/holdout/run $PWD/tools/process/testdata/shareshed-stub` prints `1..10` and ten `ok`; `STUB_HIDE_RATING=1 …` prints `not ok 10`; afterwards `lsof -i :<port>` shows nothing and `git status` is clean. `mkdir benchmarks/x && make check` fails naming `benchmarks/x`, then `rmdir benchmarks/x`.
- Stage 3: `go test -count=1 ./tools/bench -run TestBench -v` names "T-043 AC-5"; `make check`. By hand (optional): `make bench B=shareshed O=$(mktemp -d)/run` with the fake `claude` from `bench_test.go` on `PATH` (gotchas "Writing tests") prints `holdout 0/10`.
- Not checked in this item: a real run, the owner's at a release.

## For the build session

- **Read nothing generated.** Of the main checkout's ignored `benchmarks/shareshed/`, open only the prompt file named in Facts, and only lines 72–129; never `shareshed/` beyond it, `shareshed-origin.git`, `shareshed-worktrees`, nor any `make bench` output's `repo` or `result`. Write the stub from `brief.md`'s section alone.
- **Stale gotcha:** `docs/gotchas.md:46` says `/benchmarks/` is excluded and new files need `git add -f`; the exclude is now `/benchmarks/shareshed/shareshed*` (Facts). Fix it in Stage 1. Check with `git ls-files benchmarks` anyway.
- **The holdout's server must not inherit the holdout's stdout.** `tools/bench` and the test capture stdout through a pipe; a server left holding it makes the reader wait (`WaitDelay` 5s in `runHoldout`, forever in a plain `cmd.Output()`). Redirect `make serve` to `$BENCH_SCRATCH/serve.log`, stdin from `/dev/null`.
- **Killing `make` does not kill `go run`'s child.** `make serve` → `go run .` → the built binary; signal every descendant, not the job's pid. Don't use `set -m`: it moves the server out of the holdout's process group, and `runHoldout`'s timeout kill (`kill -<pgid>`) would miss it.
- **Print `1..10` first.** `parseTAP` reads a missing plan as total 0 with an error, and AC-5 needs total 10 from a fake result that has no `Makefile`; make that path fast (server process dead → stop waiting) and set `HOLDOUT_START_SECONDS` low in the AC-5 test.
- **gofmt walks `testdata`.** `make lint`'s `gofmt -l .` covers the stub; `go vet ./...` does not.
- **The tests start servers.** Pick a free port in the test (`net.Listen("tcp","127.0.0.1:0")`, close, pass as `HOLDOUT_PORT`) and run the five holdout runs one after another, not with `t.Parallel`. `go run .` of the stub writes only the build cache, not the stub's directory; AC-2's "unchanged" check is over the stub's file contents.
- **Dates in `sh`:** only `date -u +%Y-%m-%d` is portable between BSD and GNU `date`; the plan uses today-to-today and fixed 2099 dates for that reason. The stub and the section count availability against the UTC day.
- **Scenario 19's heading is frozen; its body is not.** Update its steps and tests; quote test names exactly.
- **Executable bit:** commit `holdout/run` as 100755 (`chmod +x` before `git add`); a 0644 file fails AC-4 and `runHoldout`.

## Read first

- `docs/architecture/scenarios/19.md`
- `docs/architecture/physical-view.md#where-new-deployment-pieces-plug-in`
- `docs/architecture/development-view.md#package-map`
- `docs/architecture/development-view.md#test-layers`
- `docs/architecture/development-view.md#invariants-a-change-must-not-break`
- `docs/gotchas.md#working-in-this-checkout`
- `docs/gotchas.md#writing-tests`
- `docs/decisions/D-030.md`
