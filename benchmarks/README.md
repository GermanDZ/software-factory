# Benchmarks

A benchmark is a stakeholder brief the factory builds from nothing, and a held-out suite that scores what it built (D-019, D-030). Each one is a directory `benchmarks/<name>/` holding:

- `brief.md`: the brief, the only file `make bench` copies beside the repository the sessions work in;
- `holdout/run`: an executable that scores a result; it and every file beside it stay here, never in the run's output;
- `reports/<tag>.json`: the report of a tagged release, copied by hand from a run's `report.json` and committed by the owner at the release.

`make check` fails, naming the directory, when a directory here lacks `brief.md` or an executable `holdout/run` (`TestBenchmarksAreWellFormed`).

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
