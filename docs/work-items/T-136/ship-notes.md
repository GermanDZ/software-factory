# T-136 ship notes

## Summary

Fuzz targets for `items.Parse`, `adapter.Parse`, `Verdict.Findings`, `brief.ParseRules` and `brief.MatchGlob`, seeded from this repository's files; `make fuzz T=<duration>` runs them, and `make check` does not. The tests judge passed c4fc005 with no findings; no commit outside `docs/work-items` since, so `/code-review` and the acceptance reviewer did not run here. The base merge was a no-op.

Test plan: `make check`.

Gotchas: `make fuzz` needs `T`; a kept failing input lives under the package's `testdata/fuzz/<Target>/` and runs in `make test`.

Owed checks: None; no criterion is `[tried]`.

## Not checked

- Pre-existing: `adapter.Parse` accepts `items_dir` and `decisions` that are absolute or hold `..` (`cleanDir`, `internal/adapter/adapter.go`), unlike `review`, `verify` and the other paths it checks. `FuzzParse` asserts the property only for the fields Parse claims to check; refusing it reaches every adapter in use, past the parser alone, so it is left to a bug (D-226, Not taken).
- Nit: the targets ran under `make fuzz T=20s` once each, and `FuzzParseRules` for 60 s more, on this machine during the build; the one failure found was a wrong property (an indented heading), kept as `internal/brief/testdata/fuzz/FuzzParseRules/7efe159ebb500d13`. Longer runs are a person's or a retrospective's.
