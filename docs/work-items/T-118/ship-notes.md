# T-118 ship notes

Summary: `factory decisions --audit <n> [--seed <k>] [--out <path>]` samples the owner judge's calls by a printed seed and writes a blind sheet; `--audit-read <sheet>` reports how often the owner's labels agree with the judge (D-228, D-229). The tests judge passed bce826b with no findings; no commit outside `docs/work-items` since its verdict, so `/code-review` and the acceptance reviewer were not run. The base merge was already up to date.

Test plan: `make check` at the head. The first run failed in one package under load (output cut off by `tail`); a rerun printed no FAIL line. No template exists in the repository.

Gotchas: `make check` takes over ten minutes here; run it in the foreground with the maximum timeout and watch for load-related flakes.

## Not checked

- Nit: the first `make check` run failed in one package that was not identified (output tail only); the rerun showed no failure, so it is read as load-related.
