# T-076 ship notes

## Not checked

- Nit: internal/state/stop.go: a stop rewritten at the last stop's item sha after an owner `person` keeps the `person` (a rerun is not a new stop), so a build run by hand on a `needs-person` item that rewrites its stop ends at `needs-person`, which the build's `back` reads as sent back. This is the judges' `rounds` rule (D-078 §4) applied unchanged; a build is never routed to a `needs-person` item, so it is left as is.
