## Summary

An item's file can be `<ID>.md` or `<ID>-<slug>.md`. The engine, the brief, the steps' text, the runner, `outcome`, the dashboard and the tools find it by its id at each ref (`items.IDOf`, `Engine.ItemFiles`, `ItemFile`, `ItemPath`, `items.FileIn`). Two files for one id read `unready`, naming both. A rename on a branch keeps the item. The adapter's `item_file` (`{id}` or `{id}-{slug}`) picks the name `factory new item` writes. Decision D-208 (proposed).

## Not checked

- Nit: the brief of an item whose id has two files at its ref prints an empty item under a heading naming a path that holds no file; the item reads `unready`, its note naming both files, so the revise session finds them there.
- Nit: the plan's by-hand checks on a scratch clone (`make stage`) were not run; the command tests in `cmd/factory/{statustest,prtest,claimtest}/itemfile_test.go` run the same commands on fixture repositories.
- Nit: reads that walk a path's history (stale branch, done date, `SpecCurrent`, build-stop rounds, `log --outcomes`' done commit) start at a rename, by design (D-208 §6).
