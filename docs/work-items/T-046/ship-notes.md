# T-046 ship notes

## Not checked

- Important: internal/runner/runner.go: a split's filing push that fails on the attempt where the owner judge's step advances is not retried, since no attempt follows; by D-047 §3 the state decides and the failure stays in the attempt's error, and the local `docs/<NEW>-file` still claims the id for the operator to push (D-121 §2 says so). Making a failed filing push hold the step back would change D-047 §3 for every after tool; left for a retrospective to weigh against how often it happens.
- Nit: internal/runner/runner.go: when two clones take the same new id and the other's branch wins `Engine.Ref`, the session's local filing branch is skipped without a note; an id clash `factory next-id` already tries to prevent, not this item's.
- Pre-existing: steps/retro.md: `factory retro` runs nested `factory file` from a locked session, so its filings cannot push (`runner.Retro` pushes only `docs/retro-<date>`); named in docs/gotchas.md. Not filed from this session: filing needs a push, and this session holds no credentials; to file with `factory file`.
