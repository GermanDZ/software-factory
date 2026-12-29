# Benchmarks

A benchmark is a stakeholder brief the factory builds from nothing, and a held-out suite that scores what it built (D-019, D-030). Each one is a directory `benchmarks/<name>/` holding:

- `brief.md`: the brief, the only file `make bench` copies beside the repository the sessions work in;
- `holdout/run`: an executable that scores a result; it and every file beside it stay here, never in the run's output;
- `reports/<tag>.json`: the report of a tagged release, copied by hand from a run's `report.json` and committed by the owner at the release.

## A release's reports

Every tag from `v0.3.0` on gets both reports, the ShareShed one and the judge-eval test-set one, and a retrospective dated after the tag (T-116, D-211). A person runs both from one clean detached worktree at the tag, outside this checkout, because neither run fits in a session's 600000 ms command:

```sh
git worktree add --detach ../software-factory-bench/<tag>-src <tag>
cd ../software-factory-bench/<tag>-src
make bench B=shareshed BUDGET=80 O=<a directory outside both checkouts>
make judge-eval J=tests SET=test BUDGET=20 O=<another such directory>
```

Then copy each `report.json` byte for byte to `shareshed/reports/<tag>.json` and `judge-eval/reports/<tag>.json` on the release item's branch, and commit them there. The item's build stops while either file is missing. ShareShed cost 32.13 USD at `v0.1.0` and 48.28 USD at `v0.3.0` (97 minutes, 10 of 10 held-out scenarios both times); the judge evaluation cost 6.57 USD at `v0.2.0` and 8.79 USD at `v0.3.0` (33 minutes).

`make check` fails, naming the directory, when a directory here other than `judge-eval/` lacks `brief.md` or an executable `holdout/run` (`TestBenchmarksAreWellFormed`).

## judge-eval

`benchmarks/judge-eval/` is no benchmark: `reports/<tag>.json` is the `report.json` of `make judge-eval J=tests SET=test` run by a person from a clean worktree at the tag `<tag>`, copied by hand to this branch (D-129, T-051). Its counts are copied into `docs/landscape.md`'s "Judge calibration" row, and `TestJudgeEvalReport` (`v0.2.0`) and `TestJudgeEvalReportV030` check the file against the tag's test set and the row against the file.

## Running one

```sh
make bench B=shareshed [O=<out dir>] [BUDGET=80] [MAX=200]
```

It builds `bin/factory` stamped with `git describe`, makes a bare origin and a clone in `O` (by default `../software-factory-bench/<name>-<UTC stamp>`, never inside this checkout), runs `factory inception` on the brief and `factory --offline run` with the budget inception left, then the holdout against a clone of the result, then the result's own tests, and writes `report.json` (D-030, D-031, D-032). A real ShareShed run costs about $52 plus the judges; it is the owner's, at a release.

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
