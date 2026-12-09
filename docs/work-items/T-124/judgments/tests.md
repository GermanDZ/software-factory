---
judge: tests
verdict: pass
sha: 60024e8ad43d7f462b4522347e94ee2ab0b86ea0
step_hash: 3a0a46bb10a8
release: v0.3.1-0.20261209132903-0fa239a69517
model: opus
effort: medium
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/runner/transcript_test.go:89` `TestTranscriptIsKept` "T-124 AC-1: the kept file holds every event the session printed, its two tool calls among them, and the run log line names it"; `:128` "T-124 AC-1: a session that ends before its result event still has its stream kept and named" | `ok  github.com/GermanDZ/software-factory/internal/runner 1.131s` (`--- PASS: TestTranscriptIsKept`); On base: red (does not build). The assertions would fail on the base too: its runner passes `--output-format json`, so the fake prints only the result line, the kept `.json` file differs from the stream, and the line names no transcript. The test runs `Runner.Step` with a fake `claude`, reads the real kept file through the name on the real run log line, and compares it byte for byte with the fake's stream; the fake prints the stream only when both `--output-format stream-json` and `--verbose` are on its command line. |
| AC-2 | `internal/runner/transcript_test.go:162` "T-124 AC-2: the run log line's cost, turns and tokens are the final result's" | `ok  github.com/GermanDZ/software-factory/internal/runner 1.131s`; On base: red (does not build). The criterion says "as today": the base already logged cost, turns and tokens from the result, and the test proves they still come from the stream's last `type: result` event (s-stream, 0.75, 5, tokens 11/22/33/44) through `Step` and the run log. `TestResultJSONReadsTheLastResultEvent` covers no result, an empty output, a cut stream and a single `json` object. |
| AC-3 | `internal/runner/transcript_test.go:278` "T-124 AC-3: factory run removes kept session files older than the default 30 days when it starts, and says how many"; `:287` "T-124 AC-3: session.keep_days sets the age"; `:296` "T-124 AC-3: a run with nothing to prune says nothing of it" | `ok  github.com/GermanDZ/software-factory/internal/runner 1.131s` (`--- PASS: TestRunPrunesKeptSessions`); On base: red (does not build). The base has no pruning, so files dated past the limit would stay and no `pruned 3 …` line would print. The test runs `Runner.Run` on real files dated with `os.Chtimes` on either side of the limit. `TestKeepDaysParses` proves `adapter.Parse` reads `keep_days` and defaults it to 30. |
| smoke | `make smoke` | `smoke: pass` |

Also run: `go test -count=1 ./internal/... ./tools/process/...` all `ok`; `./cmd/factory/sessiontest/` `ok 25.404s`; `./tools/bench/` `ok 21.389s`. The installed `claude --help` lists `--output-format … "stream-json"` and `--verbose`.

## Earlier findings

No earlier tests verdict on this branch. These lines are from `ship-notes.md`'s `## Not checked`, written in 60024e8. No commit since has changed the files they name:

| Finding (round's sha) | Now |
|-----------------------|-----|
| Pruning runs once on `factory run`'s first pass, after the max and budget checks; `step`, `file`, `walk`, `study`, `retro` never prune (60024e8) | left |
| Kept results written before T-124 stay 0644 until pruned (60024e8) | left |
| Transcripts are not redacted (60024e8) | left |
| `tools/judgeeval` still runs `--output-format json` and keeps no transcript (60024e8) | left |

## Review rules

| Rule | Holds |
|------|-------|
| R-4 | held: the new code in `internal/runner` prints through `r.logf` and adds no `os.Stdout`, `os.Getenv` or `exec.Command` |
| R-5 | held in part: `session.keep_days` is in the logical view's `session` paragraph (`docs/architecture/logical-view.md:202`) with its default `adapter.DefaultKeepDays`, but it has no commented line in `examples/*.yml` or `steps/inception.md`'s `session:` block (see the Nit below; `session.timeout` from T-110 is missing there too) |

Docs: the logical, process and physical views, scenario 3, the new scenario `T-124.md` and `docs/gotchas.md` describe the stream, the `transcript` field and the pruning. No decision file is edited. The item's `status` is `in-progress`.

## Findings

- Nit: steps/inception.md:66: R-5 asks for a commented line for a new adapter field in `examples/*.yml` and in the inception step's adapter, but neither names `session.keep_days`, so a new repository's adapter does not show the limit it can set; add `# keep_days: 30   # factory run removes kept session files older than this when it starts` under `session:` in `steps/inception.md` and the examples, then `make skills`.
