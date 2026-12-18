# T-136 ship notes

## Not checked

- Pre-existing: `adapter.Parse` accepts `items_dir` and `decisions` that are absolute or hold `..` (`cleanDir`, `internal/adapter/adapter.go`), unlike `review`, `verify` and the other paths it checks. `FuzzParse` asserts the property only for the fields Parse claims to check; refusing it reaches every adapter in use, past the parser alone, so it is left to a bug (D-226, Not taken).
- Nit: the targets ran under `make fuzz T=20s` once each, and `FuzzParseRules` for 60 s more, on this machine during the build; the one failure found was a wrong property (an indented heading), kept as `internal/brief/testdata/fuzz/FuzzParseRules/7efe159ebb500d13`. Longer runs are a person's or a retrospective's.
