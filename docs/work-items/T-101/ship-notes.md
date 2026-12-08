# T-101 ship notes

## Not checked

- Nit: with `--config <file>` the declare line still names `.claude/factory.yml` on the base, not the file read; AC-1 asks for the adapter's path `.claude/factory.yml`, and `journeysCmd` does not know whether `--config` was given. Left as is.
- Nit: the model, effort and cap `journeys` names come from the local `origin/main`, while `factory study-design` fetches first; an override merged but not fetched reads stale. `--fetch` makes them current. Left as is: every read-only command reads the last fetch (D-010).
