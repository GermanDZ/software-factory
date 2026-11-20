# T-049 ship notes

`factory log --outcomes` prints, under D-025's block (unchanged), a `MERGE ITEM VERIFIED` table of every first-parent commit of the base and one line per VERIFIED value with its merges and reworked ones; `--json` adds `merges` and `verified_totals`. `tools.GatePass` and `tools.VerifyPassed` are the readers `factory pr` and the report now share. D-125 (proposed) records the calls.

By hand on this repository (`bin/factory --offline log --outcomes`, 191 rows, about 7.5 s, the same as the base's binary): `bbde514` (T-047) reads `gate+tests+smoke`, `a25a5ab` and `5a51e48` read `- none`; the JSON's `verified_totals` equal the text lines (none 120/38, gate+tests+smoke 58/2, gate+tests 11/0, tests 2/0).

Ship: the tests judge passed at 8c0c6b3 (no findings); no commit of the branch's own outside `docs/work-items` since it, so `/code-review` and the acceptance reviewer did not run here. The base merge was already up to date. D-125 checked against the refs this clone holds (the fetch needs credentials): no other branch holds it.

Gotchas: `log --outcomes`' VERIFIED carries `tests`, `smoke` and `verify` over from earlier records (see gotchas.md).

## Not checked

- Important: the follow-up item the plan names, "a merge's VERIFIED counts only evidence the merge brought", is not filed: `factory file` starts a session and pushes a filing branch, and this build session holds no credentials. The ship or the owner files it.
- Important: `factory retro`'s prompt now holds one merge row per first-parent commit of the base (191 today) and grows with history (code review). Left as D-125 §6 says, since T-026 AC-2 requires the prompt to hold `log --outcomes`' output verbatim; trimming it to the summary lines is a later item, to file with the one above.
- Important: D-125's id was taken with `factory next-id D` offline (the fetch needs credentials); D-124 was the highest any ref here holds. Check before merging that no other branch has taken D-125.
- Nit: an item's earlier merges (filing, plan) count as reworked by fixes made on its own build branch before its build merge, since D-025 §4's rule is `<merge>..<base>` (code review). That is the rule AC-3 names; D-125's consequences say the filing merges overstate the `none` line's rework.
- Nit: `tests`, `smoke` and `verify` carry over to later commits naming an item, and `smoke` holds from a stale or foreign `gate.md` (code review). AC-1 says `tests` counts current or not and `smoke` comes from the `gate.md` that gate read. D-125's consequences, the logical view's Known limits and gotchas.md say this; the output does not.
- Nit: the `none` line's note names only no-item merges, not the filing merges that overstate it (code review); the note is AC-3's text.
