# T-010 ship notes

The tests verdict (pass, f234a54, no findings) holds for this head: no commit of the branch's own outside `docs/work-items` since its sha, so `/code-review` and the acceptance reviewer did not run here (the build ran `/code-review` before the judge). The gate passes at 0997b89 after merging origin/main, smoke passes.

Test plan: `factory gate T-010` (`make check`, then `make smoke`), `factory evidence T-010`.

Earlier in this ship: merging origin/main brought the spec judge (T-008); two of this branch's tests then ran it instead of the build, and 0eea256 made their adapters list `judges: [questions, tests]`. The judge has since read that commit.

Gotchas: `cmd/factory`'s tests take 3 to 10 minutes on a loaded machine and go's default timeout is 10 minutes; the gate has failed on that (a panic at 602s, not an assertion).

## Not checked

- Nothing left over: the verdict had no findings and `/code-review` had no commits to read.
