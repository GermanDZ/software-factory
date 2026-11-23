# BUG-022 ship notes

Summary: the item was `verified` at 5aa00e9 (tests judge round 2 passed; round 1's decision and `-z` findings were fixed). No commit outside `docs/work-items` since the verdict, so `/code-review` and the acceptance reviewer did not run. `origin/main` was already merged (fetch has no credentials here). `make check` is green.

Test plan: `make check`.

Gotchas: `git fetch` fails in the ship session, so the base merge is only as current as the last fetch.

## Not checked

- Nit: `.gitignore`'s `*-e` ignores any new path ending in `-e`, not only sed backups, so a legitimately named new file would be left unstaged without warning. Kept broad as the item's notes chose (sed names the backup after any file it edits); AC-1's `git ls-files -ci --exclude-standard` test keeps it from hiding a file already tracked, and a new one is added with `git add -f`.
