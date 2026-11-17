## Not checked

- `factory claim` on an item the base closed, with a stale branch: `Engine.Ref` reading the base is tested (`TestStaleBranch`), but the claim tool's own output on such an item was not run through the binary; it now sees no claiming branch, as for any closed item.
- The extra `gh pr list` per stale candidate (a branch that missed the close of an item the base closed) is memoised per engine but not measured on a repository with many such branches (kaze-webapp); it runs only for those candidates.
- This repository's own `factory status --json` before and after the change (the item's evidence) is left to the ship: its reference moves with every merge.
