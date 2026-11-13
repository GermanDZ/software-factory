# BUG-012 ship notes

## Not checked

- Every non-null `api_error_status` stops the run, a transient 500 or 529, or an item's own 400 (prompt too long), included; only 401, 403 and 429 truly hold for every item on the account. Left as the item's criteria and D-049 §1 state it (the field, not its value); narrowing it to account-wide statuses is a later item's, with a decision.
- A refused session is logged with the ordinary `stuck` outcome (AC-3 asks for it), so `factory log` still counts it as a step whose first attempt failed, once instead of four times; a distinct outcome that the report leaves out is out of this item's scope ("changing what counts as advanced", the outcomes), for T-026 or a later item.
- A real `claude -p` refused by the API was not run here; the fakes print the shape of the saved sessions under `.git/factory/sessions/20261113-1051*` (`is_error: true`, `subtype: success`, `api_error_status` 403 or 429, exit 1).
