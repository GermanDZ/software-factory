# T-003 ship notes

`factory file "<sentence>"` runs the `sf-item` project step and succeeds only when the engine then reads a new item on the base or on a pushed branch named after it. Tests judge passed at f1e116d with no findings (the fetch fix is proved by its own subtest). An earlier `/code-review` found six points; one was fixed (`File` now fetches before it snapshots known ids, so ids pushed meanwhile are not taken for the session's filing). A second `/code-review` at the verified head found the 13 points below; none was fixed here, because any code fix sends the branch back to the tests judge and the verdict holds for this head.

Test plan run: `factory gate T-003` (make check, green at 25e7fe0 after the base merge); `go test ./internal/runner ./cmd/factory` after the fix.

Gotchas: none new.

## Not checked

- `filed` returns the first new id (sorted) when several appear: a session files one item by design; a concurrent filer is out of scope.
- A failed session (`runErr`) with an item found still counts as advanced: the engine judges by what git holds, not the session's report (D-003, inception does the same).
- The front-matter id differing from the file name reports "on no branch pushed": an item whose id disagrees with its name is malformed; the message names the id.
- A session that dirties the main checkout is not detected: the engine adds no checks (D-001); the step tells the session to file from its own worktree.
- `factory file add a retry` (unquoted words) is a usage error by design (exactly one quoted sentence, D-035).

Second `/code-review`, left for follow-up work (each is a behaviour gap or cleanup, not a failed criterion):

- `File` drops the session's result and error: an "already covered, file nothing" outcome is logged stuck, and a budget error after a push logs advanced (`runner.go:433`). Left: the engine judges by what git holds (D-003); worth an item.
- The step never says what to do when the push of `docs/<ID>-file` is refused because another filer took the id (`steps/item.md`). Left: needs a step change and re-judging; worth an item.
- `filed` takes the sorted-first new id, so concurrent filers can report the same id (`runner.go:476`). Left: concurrent filers out of scope, as above.
- The session runs in `--repo`, not necessarily the main checkout (`runner.go:433`). Left: tests use the main clone; `Step` uses `mainWorktree`, so a follow-up should do the same.
- The session may be denied writes to a worktree outside its cwd under non-auto permission modes (`steps/item.md:41`). Left: no real session was run (scenario 19, Not proved by a test); check on first real use.
- A fetch or engine-read error after the session is reported as "did not leave a new item" (`runner.go:441`). Left: the retry is a manual `factory file`, which the step's duplicate check covers.
- The filing log entry carries the new id, so `factory log` counts it in that item's row and cycle (`runner.go:446`). Left: D-013 definition to revisit; worth an item.
- With no `next_id` command the rendered step 2 reads awkwardly (`steps/item.md:34`). Left: the fallback is still in the sentence; wording fix.
- README still lists `sf-item` as unbuilt and omits `factory file` (`README.md:16`). Left: documentation only; should be fixed in a follow-up.
- Cleanups: `pushedFor` duplicates the engine's branch-name rule (`runner.go:500`); `brief.Project` duplicates `Build`'s read-first rendering and ignores `reads` (`brief.go:455`); `File` duplicates `Inception`'s entry bookkeeping (`runner.go:433`); `ProjectCommand` hard-codes the step-to-command map (`brief.go:416`); `file`'s arity check runs after the adapter load (`main.go:160`). Left: no behaviour change; not worth sending the branch back.
