## Not checked

- Nit: `factory decisions` parses `--since` after the adapter and engine are loaded, so a bad date is refused only after the fetch and engine build; with a failing fetch the engine's error shows first. Left so: every engine command parses its flags after `newEngine` (`study`, `log`), and the usage is printed once the engine builds.
- Nit: a call's printed date is its commit's day in the committer's own offset, and `--since` compares that day, while the order uses the instant; two calls minutes apart in different zones can print different days. Left so on purpose: D-168 §3 and D-169 §2 choose the commit's own day so a time zone never moves a call across the line.
- Nit: `Engine.lastWrites` (and `lastWrite` on a judge branch) take the first commit `git log` shows per path, in git's default order; skewed committer dates after a rebase could date a verdict by an older write. Left so: it is the order `lastWrite` already uses for T-089's ages, and nothing routes on the date (D-168).
- The `**Accepted by**: owner judge, <date>` fallback (D-168 §2) is reached only when git names no commit for the verdict (a shallow clone); no test builds a shallow clone.
