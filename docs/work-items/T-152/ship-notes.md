## Not checked

- Important: `TestAcceptanceT143Source` is red, and the gate with it: `cmd/factory-bridge/steer_acceptance_test.go:976`, this item's acceptance test, starts `git clone` itself. The build may not edit that file; D-286 proposes the one-line change.
- Nit: the bridge was not run against a real Kaneo, nor the listing of closed issues against the real GitHub. The routes and the events' `oldPriority`, `newPriority`, `oldStatus` and `newStatus` are from Kaneo's source at `100a37d`, as the plan gives them. The owner's first `--once` is the first contact.
- Nit: a priority a listed person sets on a card in the same minutes the repository is changed to that same value is never answered, since the card then shows no difference. If the repository changes that priority again before the bridge writes the card, the old edit is asked for once, as a pull request the owner can close. Telling it apart needs every card's history on every pass.
- Nit: a session started from the board in the few seconds between the dashboard's SIGTERM and the session's own start is not ended by that signal; the dashboard then waits for it, until the service manager kills both.
- Nit: a filing with no inbox is not held by the pause or the budgets, as one from the dashboard's page is not (D-285).
