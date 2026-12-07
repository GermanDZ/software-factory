# BUG-031 ship notes

## Not checked

- Pre-existing: try rows sort ids as strings (`sort.Strings` in `internal/state/tried.go:121,201`, and the strays in `internal/outcome/studies.go:184`), so T-10 can list before T-2. Unpadded ids from next-id now make this more likely. It is outside this item's scope, which is the width next-id prints; worth filing as its own bug.
- Pre-existing: `next-id` wraps to 0 when a taken id holds the largest uint64 (`c.max+1`, `internal/tools/nextid.go`). Reaching it takes a deliberately absurd id; left as it is.
- Nit: the width also counts ids on unpushed local branches and in stale worktrees, so a clone that still holds a `T-007` from before this fix keeps padding. That is where next-id counts ids (D-018 §3, unchanged by this item), and D-176 §3 accepts widest-wins on mixed widths.
- Nit: D-176 amends D-018 §3 (written "Supersedes: nothing; amends", as D-018 does for D-012) and does not supersede it whole, since the rest of D-018 stands. The owner judge sees the wording.
