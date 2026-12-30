# T-151 ship notes

## Not checked

- Important: a real Kaneo. The bridge was written from Kaneo's source at 2.53.0 (`100a37d`) and tested against a fake made from the same reading; this machine has none and its network reaches none. AC-5's week is the first contact. A card's text coming back changed by Kaneo's editor would show there, as a write on every pass.
- Important: a second bridge on one machine is refused by a lock on the configuration file, as the plan's contract has it. An editor that saves by replacing the file leaves the lock on the old one, so a `--once` run beside the loop is then not refused, and the two could each make a card for a new item. `docs/bridge.md` says to stop the bridge first. A lock file of its own needs a directory the service may write.
- Important: a repository whose adapter does not run the owner judge has no decision rows in `/api/state`, as in `factory status` (`state.Engine.decisionRows`), so its proposed decisions have no card; taking `owner` out of `judges:` moves the open ones' cards to Done. Listing them is an engine change, which the item leaves out.
- Nit: Kaneo's 30 seconds without an answer has no test, for the time it takes; a dashboard's `timeout` and a dropped connection to Kaneo have one.
- Nit: the systemd units in `docs/bridge.md` were not run.
