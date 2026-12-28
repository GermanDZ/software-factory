#!/bin/sh
# This repository's gate (commands.gate, T-111, D-254): make check, then exit
# 3, the adapter's gate_owner_exit, when the check passed and the branch
# changes a path under the adapter's checks: against its merge-base with the
# base; factory pr then opens a draft the owner merges. 0 when it changes
# none, 1 when the check failed or the list could not be read.
#
# The adapter runs origin/main's copy of this file, never the branch's, and
# the list is origin/main's too, so a branch cannot switch the hand-off off in
# the change that needs it. The changed paths are read before make check, the
# first code of the branch to run. Not a make target: make exits 2 whatever
# its recipe exits.
set -u
base=origin/main

fail() { echo "gate: $1" >&2; exit 1; }

# checks: is one line, a flow list of plain or quoted paths and globs. Any
# other form is refused, so an edit of it cannot empty the list unseen.
adapter="$(git show "$base:.claude/factory.yml")" || fail "$base's adapter could not be read"
list="$(printf '%s\n' "$adapter" | sed -n 's/^checks: *\[\(.*\)\] *$/\1/p' | tr -d "\"'" | sed 's/ *, */,/g')"
case $list in
'' | *[!A-Za-z0-9_./*?,-]*) fail "$base's checks: is not a one-line list of paths this script can read" ;;
esac

# Each entry as the engine reads it: :(glob)<entry>, no trailing slash.
set -f
set --
IFS=,
for entry in $list; do set -- "$@" ":(glob)${entry%/}"; done
unset IFS
changed="$(git diff --no-renames --ignore-submodules=none --name-only "$base...HEAD" -- "$@")" || fail "the branch could not be compared with $base"

# -f: a bare make reads a GNUmakefile, which no checks: entry names, first.
make -f Makefile check || fail "make check failed"

[ -n "$changed" ] || exit 0
echo "gate: make check passed; the owner merges this one, since the branch changes paths under checks: against its merge-base:"
printf '%s\n' "$changed" | sed 's/^/  /'
exit 3
