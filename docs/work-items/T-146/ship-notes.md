# T-146 ship notes

The run log's line for a session now holds `model_id`, the exact model the session said it started on, beside the alias in `model`; `make judge-eval`'s `report.json` gives it per case (D-250).

At ship, `origin/main` was already merged and `make check` passed. No new review ran: the tests judge passed the branch at 4aad2be with no findings, and no commit since changes anything outside `docs/work-items`.

## Test plan

- `make check`: lint, every test, `internal/runner` and `internal/state` under `-race`, and the build.

Gotchas: a fake `claude` that prints an `init` line must give its result line `"type":"result"` (in `docs/gotchas.md`).

## Not checked

- Nit: no real session's line with `model_id` has been read; the tests use a fake `claude`. After the merge and a rebuilt binary, `bin/factory log --raw` shows it on the next session's line.
- Nit: no real `make judge-eval` ran, since it spends money and is a person's to start.
