---
judge: tests
verdict: pass
sha: 06a5335bbfeeea8d45e95f4dad5eda9d0c9be3dd
---

## Criteria

| AC | Test (file:line) | Result line |
|----|------------------|-------------|
| AC-1 | `internal/runner/tokens_test.go:64` (TestTheRunLogRecordsTokensAndBriefBytes) | `--- PASS: .../T-020_AC-1:_every_run_log_entry_... (1.91s)`; `ok internal/runner 2.073s`; on base: red (does not build: `Entry.Tokens`, `BriefBytes`, `runner.Tokens` absent, so the assertions on the log line read back with `ReadLog` have nothing to match) |
| AC-2 | `cmd/factory/brief_test.go:27` (TestBriefSizes) | `--- PASS: .../T-020_AC-2:_factory_brief_<ID>_--json_reports_... (0.50s)`; `ok cmd/factory 1.177s`; on base: red (does not build, package shares logtokens_test.go); the real binary on base prints no `bytes`, `parts` or `read_first`, so `got.Bytes == 0` and the tiling and file-size assertions fail too |
| AC-3 | `cmd/factory/logtokens_test.go:19` (TestLogTokens) | `--- PASS: .../T-020_AC-3:_factory_log_shows_tokens_... (0.06s)`; `ok cmd/factory 1.177s`; on base: red (does not build); the base binary's header has no `IN CACHED OUT`, so the line assertions fail |

Each test reaches the system: AC-1 runs `Runner.Step` with a fake `claude` over a temp repository and reads the appended run log file; the expected 100/10/1000 and 50/15/1600 are sums over two models and a difference across a resume that the code computes, not values handed to it. AC-2 and AC-3 run the built binary against a temp clone; AC-2 checks each part's bytes as a slice of the printed brief and the committed file's size against `os.Stat`; AC-3 checks a dash and `null` for lines in the pre-change format, and the totals sum only tokened entries. Manually, `bin/factory --json brief T-020 --step judge-tests` gives `bytes` 41896 equal to the parts' sum and sizes for the four `read_first` files, and `bin/factory log` on this clone shows `-` in IN CACHED OUT for every old entry.

Diff: D-026 is a new decision file (proposed); no decision edited. The logical, development and scenarios views name `Tokens`, `Part`, `File`, `FileSize`, the new fields and the three tests; gotchas.md gains the `modelUsage` trap. The item's status is `in-progress`, which claims nothing beyond the tests. BUG-009 is on its own branch (`docs/BUG-009-file`), as the plan asks.

## Findings

- no findings
