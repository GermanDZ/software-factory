## Not checked

- Nit: `adapter.Parse` is strict for historical and foreign adapters too: `outcome.ObservedRows` skips a past merge whose adapter held a bad judge, forge or merge (as `judges: [test]`), and `tools/bench`'s `ownTests` stops on one. Left: a lenient parse is a second path for a rare case; a past adapter that held the very defect this item fixes counted wrongly before.
- Nit: the unknown-key note names the key and its line, not the file it was read from; after the adapter's hop to another base the line is in that base's file. Left: `adapter.ReadAt` already names the ref in the brief's adapter note, and the key alone finds it.
- Nit: `factory adopt` and `inception` check the adapter their session wrote with their own parse and print no unknown-key note. Left: out of the item's scope (`factory status`); D-193 §2 and the logical view say which commands print it.
- Pre-existing: `items_dir` is cleaned but not checked: an absolute path or one holding `..` is accepted and lists no items, where other path fields are refused. Left: not this item's defect; it wants its own item.
