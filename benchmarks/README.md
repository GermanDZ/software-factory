# Benchmarks

A benchmark is a stakeholder brief the factory builds from nothing, and a held-out suite that scores what it built (D-019, D-030). Each one is a directory `benchmarks/<name>/` holding:

- `brief.md`: the brief, the only file `make bench` copies beside the repository the sessions work in;
- `holdout/run`: an executable that scores a result; it and every file beside it stay here, never in the run's output;
- `reports/<tag>.json`: the report of a tagged release, copied by hand from a run's `report.json` and committed by the owner at the release.

`make check` fails, naming the directory, when a directory here other than `judge-eval/` and the replay benchmarks lacks `brief.md` or an executable `holdout/run` (`TestBenchmarksAreWellFormed`). A directory holding `cases.yml` is a replay benchmark (D-223), checked by `TestReplayCasesPinned` instead.

## judge-eval

`benchmarks/judge-eval/` is no benchmark: `reports/<tag>.json` is the `report.json` of `make judge-eval J=tests SET=test` run by a person from a clean worktree at the tag `<tag>`, copied by hand to this branch (D-129, T-051). Its counts are copied into `docs/landscape.md`'s "Judge calibration" row, and `TestJudgeEvalReport` (`v0.2.0`) and `TestJudgeEvalReportV030` check the file against the tag's test set and the row against the file.

## replay

`benchmarks/replay/` is a replay benchmark (T-128, D-223, D-273): `cases.yml` pins ten merged items of this repository (`source: self`, `until` the commit they were pinned at), each with its merge, the command tests that merge added (`own`: why the item is a case, not what scores it) and the later bugs whose fixes changed lines the merge wrote, with the tests those fixes added (`bugs`). `checks/<ID>/check_test.go.txt` holds a check per criterion of the item as it was filed (`TestAC<n>` is AC-n), and `checks/<ID>/other.patch` a second correct build, which words everything the criteria leave free another way. `arms/` holds its arms, in `make judge-eval`'s format, overlaying any step (`build-sonnet`: the build on sonnet), or joining two (`joined`: a feature's plan and build as one session, T-145, D-258).

The ten items have 36 criteria: 34 checked and 2 dropped, each drop with its reason in `cases.yml`. Of the eight bug tests, four are scored and four left out (`left_out`): they call test helpers their fixes added, so no result compiles them.

```sh
make bench B=replay [ARM=build-sonnet,...] [O=<out dir>] [BUDGET=80] [MAX=200]
```

Per case, and per arm beside the baseline, it makes `origin.git` holding only the merge's first parent as `main`, with the tags that commit had (D-270), and its clone, steps the item with `factory --offline step` under `forge: none`, then scores what the item reached (main once done, else its branch) in a scratch clone: the case's checks in a package of their own, `cmd/factory/replaychecks`, and each bug's tests in a round of their own. `report.json` and the table give, a row a case, the criteria dropped, then each run's state, criteria and bug tests passed of total, sessions (a resumed one counts once), cost and seconds, then each run's totals (`totals` in `report.json`, with `cases`, how many of the cases were scored). `report.json` names each dropped criterion with its reason and each failing one with `fail`, `build` or `missing`.

Two commands start no session and spend nothing. Run each by hand, `<dir>` empty and outside the checkout:

```sh
go run ./tools/replay -cases benchmarks/replay/cases.yml -out <dir> -try [-case ID]
go run ./tools/replay -cases benchmarks/replay/cases.yml -out <dir> -reference
```

`-try` tries the checks themselves: each must pass on the item's merge and on the other correct build, and fail on the merge's first parent. It prints a line per case, a line per fault (`T-092 AC-1: fails on other`) and the totals, exits 1 with any fault, and keeps what each tree's tests printed in `<dir>/<ID>/<merge|other|parent>.log`. A case's three trees are one checkout, `<dir>/<ID>/score`, put on each in turn. `make check` tries the ten cases too (`TestTryRealCases` in `tools/replay/realcases`, D-274), so a check that is no longer fair, or a count above that is no longer true, turns it red. `-reference` scores each merge as a run would be.

To add or change a check: assert only what the criterion's text says. An exact string only where the criterion gives it; for "says which" or "names the holder", look for the fact, never for a sentence. Use only the `factorytest` helpers the first parent has. Then run `-try -case <ID>`, and read `parent.log` to see that the check fails there for the criterion's reason. A criterion that cannot have a fair check is dropped, with its reason. A build used to write or tune a check is no evidence about its arm: scored again, it passes by construction.

`joined` measures the split between the plan and the build. Run it over every case, with a budget that leaves none `not run: budget` (two runs of the ten cost about $177 by the run log):

```sh
make bench B=replay ARM=joined BUDGET=250
```

Read it from the total row, the baseline beside `joined`: CRITERIA and BUG for quality; SESSIONS, COST and SECONDS for what it took. Three things to check first. `cases` in `totals` must be the same for both, or the sums do not compare. A `note:` line under the table names a run that stopped short, or whose joined session did not hold (`the joined session ended at <state>`, or at `built` with no plan; also `split` in `report.json`): that case is not one session's work. And the bug cases (T-107, T-108) have no plan and run the same in both columns, so their difference is the noise of one run.

The reference on 2026-12-30: every merge passes every check of its criteria (34 of 34) and none of the four bug tests scored (BUG-029's one and BUG-023's three fail by their assertions, since the merges hold the bugs). Counts from before D-273 do not compare: the 4 of 20 of the run of 2026-12-29 (`docs/landscape.md`, tenth read) counts the merges' own tests, which asked for the merges' wording, and is no evidence about an arm's quality. A real run is the owner's and costs about what the ten items first cost.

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
