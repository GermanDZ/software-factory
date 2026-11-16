# T-043 ship notes

Summary: the ShareShed brief with its interface section, the ten-check holdout, its committed stub and the conformance tests are in git. The gate passed at the merged head; the tests judge's verdict (pass, no findings) holds for the code, and no commit outside `docs/work-items` came after it, so `/code-review` was not run again.

Test plan: `factory gate T-043` (`make check` and `make smoke`, both pass); `factory evidence T-043` (AC-1 to AC-5 pass, each red on the base).

Gotchas: the holdout's tests start real servers on free ports; run them one after another.

## Not checked

- A real `make bench B=shareshed` run (about $52 plus the judges): the owner's, at a release, with `benchmarks/shareshed/reports/<tag>.json` committed then (item Scope).
- A result whose `make serve` daemonizes (returns at once, the server in the background): the brief's section now says `make serve` runs in the foreground, and the holdout reads an exited `make` as a server that did not start; such a server is not stopped by the holdout. Not tested, since a test of it would leave a server running.
- The AC-5 leak check looks for each holdout file's whole content, the way T-016's marker test does; a partial copy (one function of `holdout/run`) would not be found. `bench` copies only `brief.md`, so no partial copy can come from the tool; a session copying lines by hand is outside what a byte scan can catch (D-030 Consequences).
- A run that crosses UTC midnight between check 4's reservation and its availability read can still read the next day; `today` is now taken just before check 4, so the window is seconds, not the server's start-up.
- `stop()` re-reads the server's descendants on every pass, but a process that detaches from its parent (double fork) before the snapshot escapes it, as it escapes `tools/bench`'s group kill only if it also changes its process group.
- The holdout's `tools/bench` timeout (`-holdout-timeout`) is not tested, as T-016 left it.
