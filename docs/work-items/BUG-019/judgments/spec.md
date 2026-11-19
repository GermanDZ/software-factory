---
judge: spec
verdict: pass
sha: 812a1e89b5660ec4d490098274ff3782d2b90c31
---

| Point | Holds | Where |
|---|---|---|
| 1 testable from outside | yes | |
| 2 one session's worth | yes | |
| 3 scope in and out | yes | |
| 4 no open call | yes | |
| 5 within the vision | yes | |

The earlier verdict's two findings are fixed. AC-1 and AC-4 now cover `merge: self` with `forge: none`, whose merge is the fast-forward in `mergeRule` (`internal/brief/brief.go:588`); AC-3 is narrowed to `merge: owner`; and a draft decision in the Notes records why one rule serves both adapters. AC-4 and the Notes no longer promise a draft: the pull request stays open and unmerged, with the reason under `## Not checked`, and the Notes give the cost (D-071 §4 re-ships it once per run).

Every criterion reads from `factory brief <ID>` under a given adapter, or from `go test ./steps`. `steps/ship.md` already branches on `{{.Forge}}` and can branch on `{{.MergeBy}}` (`internal/brief/brief.go:575`), so the step text alone can carry AC-1 and AC-4 without touching `mergeRule` or the engine. That fits the Scope's "Not changed" and D-001. The strings AC-2 removes are the frontmatter judgment line, which is rendered under "What good looks like", and step 5. Saying that an open `[tried]` criterion ships open agrees with D-085 and with the vision's "waits after the merge, not before it". The Notes' owner question (an engine detail on the `ready` row) carries a recommendation and is out of scope, so no build session has to reopen it.
