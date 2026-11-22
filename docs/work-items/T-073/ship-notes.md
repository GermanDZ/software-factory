# T-073 ship notes

Summary: the branch adds `tools/smoke/smoke_test.go`, which runs the real `smoke.sh` with the `GIT_CONFIG_COUNT`/`KEY_n`/`VALUE_n` and `GIT_CONFIG_PARAMETERS` variables set to a push-refusing `remote.origin.pushurl` (AC-1, AC-2). The tests judge passed e50ed42 (round 1), eea1a97 (round 2, which saw 3b5811e's restructuring into literal `t.Run`s) and 79a42a0 (round 3, which saw 79a42a0's removal of the stray `development-view.md-e` the merge 9153f8e had committed); its Nits about this summary's wording are fixed here. The item read `verified`, and the branch has no commit outside `docs/work-items` since 79a42a0 (the verdict's sha), so `/code-review` and the acceptance reviewer did not run. origin/main (fetched earlier) was merged; one conflict, in `docs/architecture/development-view.md`, resolved by keeping both rows (origin's `tools/judgeeval/evalcase` and this branch's `tools/smoke`). `make check` is green after the merge.

Test plan: `make check`.

Gotchas: none.

## Not checked

- Nit: origin/main could not be fetched in this session (no forge credentials), so the merge was against the last fetched tip; the runner's `gate` merges the current one.
- Gotchas: a done item's criteria must be named in a literal `t.Run("T-073 AC-n ...")` line (tools/process conformance); a loop over `t.Run(c.name, ...)` fails the gate. The test was restructured into two literal `t.Run`s after the first gate failed; no behaviour change.
