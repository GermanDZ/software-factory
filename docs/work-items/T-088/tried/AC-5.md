---
verdict: accepted
by: GermanDZ
date: 2026-12-02
---

Tried on 2026-12-01 with bin/factory at 9c9f786 (T-088's merge): `bin/factory run --max 1` in this repository swept every merged item. `../software-factory-worktrees` went from 8 entries to 1 (T-057, parked); BUG-024, BUG-025, T-084, T-085, T-086, T-087 and T-088 are gone. Local branches went from 110 to 13 and origin branches from 216 to 58, and none of the merged items' `fix/`, `feat/` or `docs/<ID>-file` branches remain. Left alone, as the item scopes it: `docs/D-NNN-judge` branches and hand-named branches.
