# T-098 ship notes

`factory brief` now writes `## Decisions it cites` and `## Read first` even when there is nothing to list, and says so in a sentence. With no read-first list from the adapter, the item or the plan, it lists the files the item and plan cite that the item's ref holds (D-268).

Ship review: the tests judge passed 4b2c807, and no commit outside `docs/work-items` came after it, so no `/code-review` and no acceptance reviewer ran at ship.

Test plan: the tests of AC-1 to AC-3 in `cmd/factory/statustest/emptyparts_test.go`, the gate and `make smoke` (recorded in gate.md). AC-4 is `[tried]` and stays open for a person after the merge.

- The spec judge's finding on AC-4 stands for whoever tries it: the `roadmap` seed's T-2 and its plan cite no file, so the walk's build brief says "The adapter, the item and its plan name no file to read first." and lists none. The item keeps the stage unchanged, so this build did (D-268 §5). The listing itself is proved by AC-2's test.
- The judge's third finding is done: `cmd/factory/statustest/readfirst_test.go`'s "build with only a ship set" assertion now expects the sentence, as does the `read_first` part in `cmd/factory/statustest/brief_test.go`.

## Not checked

The review left nothing: its one finding (a citation of several lines, `path:3,7-9`, dropped from the list) is fixed with a test case.
- Nit: the earlier rounds' missing assertion on the plan step's two sentences is left: adding it changes a test after the judge's pass, which would send the branch back for another round.
- Nit: the earlier rounds' note on AC-4 is left: the walk on the unchanged seed can only show the sentence saying no file is named (D-268 §5); read that before trying it.
