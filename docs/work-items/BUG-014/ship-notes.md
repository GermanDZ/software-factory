# BUG-014 ship notes

## Not checked

- `--h` is not a help request for `file`, `inception`, `state` or `retro`, though Go's flag package reads it as one for the commands parsed with a `FlagSet`: the item says only an argument that is exactly `-h`, `-help` or `--help` asks for help, and `factory file --h` still files `--h` as an idea. Widening it is a call for the owner or a later item, not this fix.
- The top-level usage line (`usages["factory"]`) is still kept by hand beside the per-command lines, and it leaves out `dashboard` and words `inception` differently: the item rules out rewriting the usage texts.
- Help for the tools (`factory claim --help`, `gate`, `new`, …) still goes to the tool, whose usage the registry prints on a wrong count: out of the item's scope (D-012).
- `factory step --help T-1` (help before the id) is a usage error, exit 1, not help: `step` and `brief` take the id before their flags.
