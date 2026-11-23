## Not checked

- Important: a failed `gh` during an online `factory run` sends a done branch whose pull request the owner closed to `sf-ship` (code review). AC-1 asks for exactly that read on a failed lookup; the risk and why it is taken are in D-137's consequences. No test drives a ship through a closed pull request after a failed lookup.
- Nit: a failed lookup gives two notes, the lookup's own "pull request lookup failed: <err>" and "done on its branch, not yet in <base>: pull request lookup failed" (code review). Kept: the first is every item's, the second says why this one is not done.
- Nit: offline, a branch whose pull request was closed unmerged and never deleted reads verified, next `sf-ship`, in `make roadmap` until someone deletes it (code review). D-137 §2 records it; online reads still say done.
