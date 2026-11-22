# T-073 ship notes

Summary: the branch adds `tools/smoke/smoke_test.go`, which runs the real `smoke.sh` with the `GIT_CONFIG_COUNT`/`KEY_n`/`VALUE_n` and `GIT_CONFIG_PARAMETERS` variables set to a push-refusing `remote.origin.pushurl` (AC-1, AC-2). The tests judge passed e50ed42 with no findings. No commit outside `docs/work-items` since that verdict, so `/code-review` and the acceptance reviewer did not run. Merging origin/main was a no-op (the fetch failed here, no credentials, so origin/main is the last fetched tip). `make check` is green.

Test plan: `make check`.

Gotchas: none.

## Not checked

- Nit: origin/main could not be fetched in this session (no forge credentials), so the merge was against the last fetched tip; the runner's `gate` merges the current one.
- Gotchas: a done item's criteria must be named in a literal `t.Run("T-073 AC-n ...")` line (tools/process conformance); a loop over `t.Run(c.name, ...)` fails the gate. The test was restructured into two literal `t.Run`s after the first gate failed; no behaviour change.
