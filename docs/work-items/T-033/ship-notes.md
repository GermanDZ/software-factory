# T-033 ship notes

## Summary

`factory dashboard` (local, 127.0.0.1 only, stateless), the run log's start line, the steering routes (park, priority, overrule, new request, pause, resume) and `factory run`'s pause wait. The tests judge passed 6d23dd2 with no findings; no branch commit outside `docs/work-items` since its sha, so `/code-review` and the acceptance reviewer were not run again. Gate and smoke pass at the head.

Test plan run: `factory gate T-033` (`make check`, `make smoke`).

Gotchas: a steering branch must not carry the item's id as a whole segment (see gotchas.md).

## Not checked

- `factory dashboard` through the built binary: the tests drive `dashboard.Server` (`Handler`, and `Serve` on port 0) directly, not `cmd/factory`'s dispatch, `--port` or its signal handling; the command is a dozen lines of wiring, checked by build and review only.
- The plan's by-hand checks (open the page in a browser on this repository, compare with `factory status --all` and `factory log --raw`, and `curl` the LAN address to see it does not connect) were not run in this session; the 127.0.0.1-only listener is checked by the printed URL in `TestDashboardShowsWhatRuns`.
- Pull requests are opened through a fake `gh` that prints a URL; a real `gh pr create` against GitHub for a steering branch was not run, so the title and body as GitHub shows them are unchecked.
- The account burn reads `ccusage blocks --json` field names as D-058 has them; no real `ccusage` run was checked (not installed here, as for T-032).
- The page's "overrule any decision" form sets its action with a one-line `onsubmit` script; no test runs a browser, so only the per-row overrule form's route is tested.
- `factory file`, `retro` and `inception` write no start line, so the dashboard does not show them as running (D-064 §2, a known limit in the process view).
- The usage command runs on every page request (60 s timeout); a slow `ccusage` slows every load (process view, known limits).
