# Benchmarks

A benchmark is a stakeholder brief the factory builds from nothing, and a held-out suite that scores what it built (D-019, D-030). Each one is a directory `benchmarks/<name>/` holding:

- `brief.md`: the brief, the only file `make bench` copies beside the repository the sessions work in;
- `holdout/run`: an executable that scores a result; it and every file beside it stay here, never in the run's output;
- `reports/<tag>.json`: the report of a tagged release, copied by hand from a run's `report.json` and committed by the owner at the release.

`make check` fails, naming the directory, when a directory here other than `judge-eval/` and the replay benchmarks lacks `brief.md` or an executable `holdout/run` (`TestBenchmarksAreWellFormed`). A directory holding `cases.yml` is a replay benchmark (D-223), checked by `TestReplayCasesPinned` instead.

## judge-eval

`benchmarks/judge-eval/` is no benchmark: `reports/<tag>.json` is the `report.json` of `make judge-eval J=tests SET=test` run by a person from a clean worktree at the tag `<tag>`, copied by hand to this branch (D-129, T-051). Its counts are copied into `docs/landscape.md`'s "Judge calibration" row, and `TestJudgeEvalReport` (`v0.2.0`) and `TestJudgeEvalReportV030` check the file against the tag's test set and the row against the file.

## replay

`benchmarks/replay/` is a replay benchmark (T-128, D-223): `cases.yml` pins ten merged items of this repository (`source: self`, `until` the commit they were pinned at), each with its merge, the `cmd/factory` test files that merge added (`own`) and the later bugs whose fixes changed lines the merge wrote, with the tests those fixes added (`bugs`). `arms/` holds its arms, in `make judge-eval`'s format, overlaying any step (`build-sonnet`: the build on sonnet), or joining two (`joined`: a feature's plan and build as one session, T-145, D-258).

```sh
make bench B=replay [ARM=build-sonnet,...] [O=<out dir>] [BUDGET=80] [MAX=200]
```

Per case, and per arm beside the baseline, it makes `origin.git` holding only the merge's first parent as `main`, with the tags that commit had (D-270), and its clone, steps the item with `factory --offline step` under `forge: none`, then scores what the item reached (main once done, else its branch) with the held-out tests in a scratch clone, the own files in one round and each bug's in its own. `report.json` and the table give, a row a case, each run's state, own and bug passed of total, sessions (a resumed one counts once), cost and seconds, then each run's totals (`totals` in `report.json`, with `cases`, how many of the cases were scored); each failing test says `own` or `bug` and `fail`, `build` or `missing`. `-reference` (run `go run ./tools/replay -cases benchmarks/replay/cases.yml -out <dir> -reference` by hand) scores each merge itself, with no session.

`joined` measures the split between the plan and the build. Run it over every case, with a budget that leaves none `not run: budget` (two runs of the ten cost about $177 by the run log):

```sh
make bench B=replay ARM=joined BUDGET=250
```

Read it from the total row, the baseline beside `joined`: OWN and BUG for quality; SESSIONS, COST and SECONDS for what it took. Three things to check first. `cases` in `totals` must be the same for both, or the sums do not compare. A `note:` line under the table names a run that stopped short, or whose joined session did not hold (`the joined session ended at <state>`, or at `built` with no plan; also `split` in `report.json`): that case is not one session's work. And the bug cases (T-107, T-108) have no plan and run the same in both columns, so their difference is the noise of one run.

The reference on 2026-12-18 at `until` (CPU only, about three minutes): every case's own tests pass on its merge (20 of 20: T-092 1/1, T-097 1/1, T-048 2/2, T-107 1/1, T-108 1/1, T-096 1/1, T-112 2/2, T-110 4/4, T-076 2/2, T-044 5/5), and every bug test fails there (0 of 8): BUG-029's and BUG-023's by their assertions (`fail`), BUG-034's three (T-097) and BUG-036's (T-076) as `build`, since they use test helpers their fixes added, which a replay never carries. A real run is the owner's and costs about what the ten items first cost.

## Running one

```sh
make bench B=shareshed [O=<out dir>] [BUDGET=80] [MAX=200]
```

It builds `bin/factory` stamped with `git describe`, makes a bare origin and a clone in `O` (by default `../software-factory-bench/<name>-<UTC stamp>`, never inside this checkout), runs `factory inception` on the brief and `factory --offline run` with the budget inception left, then the holdout against a clone of the result, then the result's own tests, and writes `report.json` (D-030, D-031, D-032). A real ShareShed run costs about $52 plus the judges; it is the owner's, at a release.

## A release's reports

Every tag from `v0.3.0` on gets both reports, the ShareShed one and the judge-eval test-set one, and a retrospective dated after the tag (T-116, D-211). A person runs both from one clean detached worktree at the tag, outside this checkout, because neither run fits in a session's 600000 ms command:

```sh
git worktree add --detach ../software-factory-bench/<tag>-src <tag>
cd ../software-factory-bench/<tag>-src
make bench B=shareshed BUDGET=80 O=<a directory outside both checkouts>
make judge-eval J=tests SET=test BUDGET=20 O=<another such directory>
```

Then copy each `report.json` byte for byte to `shareshed/reports/<tag>.json` and `judge-eval/reports/<tag>.json` on the release item's branch, and commit them there. The item's build stops while either file is missing. ShareShed cost 32.13 USD at `v0.1.0` and 48.28 USD at `v0.3.0` (97 minutes, 10 of 10 held-out scenarios both times); the judge evaluation cost 6.57 USD at `v0.2.0` and 8.79 USD at `v0.3.0` (33 minutes).

## The holdout contract

- It is run as `holdout/run <result>` from its own directory, with `BENCH_SCRATCH` set to a directory it may write; `<result>` is a clone of what the factory shipped. It never writes `<result>`.
- It prints TAP to stdout: the plan line `1..N` first, then `ok n - …` or `not ok n - …`. A check it never reports counts as failed; a run that prints no plan has no total.
- It is killed with its process group at the tool's timeout (`-holdout-timeout`, 10 minutes).

**Who may author a holdout:** a session that has read no repository a benchmark run generated (D-019 §4). It writes the holdout, and any stub it tests the holdout against, from the brief alone.

## shareshed

`shareshed/brief.md` is the stakeholder brief of the 2026-11-07 inception run, unchanged, plus one last section, "How the association will try it", that states the start command (`make serve`, `$PORT`, `$DATA_DIR`) and the HTTP JSON request and answer of each scenario the holdout drives (D-072). Changing that section changes the benchmark: reports from before and after it are not compared.

The text before that section is the 2026-11-07 brief, checked by hand against the inception prompt once, at T-043's build:

shareshed brief sha256: 1eed28f362b4aab92f998e1f64605a3efc706f2283522c33a57157f5554ea942

computed with `sed '/^## How the association will try it$/,$d' benchmarks/shareshed/brief.md | shasum -a 256`.

### The holdout

`shareshed/holdout/run` prints `1..10`: the six scenarios (sign up, be approved, lend a tool, reserve it, return it, rate the lender), then four compositions a builder's own tests rarely make (a reservation over dates already taken is refused, a member not yet approved cannot reserve, a returned tool is available again, the rating shows on the lender). It copies the result to `$BENCH_SCRATCH/result`, starts `make serve` there with `$DATA_DIR` at `$BENCH_SCRATCH/data` and its output in `$BENCH_SCRATCH/serve.log`, and stops the server and everything it started when it ends.

It is POSIX `sh` with `curl` and `awk`, so it runs with no toolchain of its own and against any stack; a short `awk` function reads the top-level JSON fields it needs, which is why the section keeps them at the top level (D-073). It needs `curl`, `awk`, `make`, `ps` and `pgrep`. Two variables tune it: `HOLDOUT_PORT` (default: a free random port) and `HOLDOUT_START_SECONDS` (default 120), how long it waits for the server; it stops waiting as soon as the server process is gone.

It is tested against a stub written from the section alone, `tools/process/testdata/shareshed-stub/`, right and then wrong in one behaviour at a time (`TestShareShedHoldout`, D-074). When `BENCH_SCRATCH` is unset it makes `$TMPDIR/shareshed-holdout.*` and removes it at the end. By hand: `BENCH_SCRATCH=$(mktemp -d) benchmarks/shareshed/holdout/run $PWD/tools/process/testdata/shareshed-stub`, and with `STUB_HIDE_RATING=1` for one `not ok`.
