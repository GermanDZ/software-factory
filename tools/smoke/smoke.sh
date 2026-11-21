#!/bin/sh
# make smoke (T-018, D-033 §7): builds the factory into a temporary
# directory and runs it the way a user would, against a temporary
# repository: a bare origin and a clone whose origin/main holds an adapter
# and one item, T-1. It checks that status, next and brief name T-1 and
# the state and step the engine derives for it (the spec judge,
# a default judge since T-008), and removes everything it
# made. It writes nothing into this checkout.
set -eu
here=$(cd "$(dirname "$0")/../.." && pwd)
tmp=$(mktemp -d "${TMPDIR:-/tmp}/factory-smoke.XXXXXX")
trap 'rm -rf "$tmp"' EXIT
trap 'exit 1' INT TERM

(cd "$here" && go build -buildvcs=false -o "$tmp/factory" ./cmd/factory)

export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
# A runner session's push lock reaches git as GIT_CONFIG_COUNT and its
# KEY_n/VALUE_n pairs (or GIT_CONFIG_PARAMETERS); the smoke's own clone
# must push to its own origin, so drop them.
i=0
while [ "$i" -lt "${GIT_CONFIG_COUNT:-0}" ]; do
	unset "GIT_CONFIG_KEY_$i" "GIT_CONFIG_VALUE_$i"
	i=$((i + 1))
done
unset GIT_CONFIG_COUNT GIT_CONFIG_PARAMETERS
export GIT_AUTHOR_NAME=smoke GIT_AUTHOR_EMAIL=smoke@example.com
export GIT_COMMITTER_NAME=smoke GIT_COMMITTER_EMAIL=smoke@example.com


git init -q --bare -b main "$tmp/origin.git"
git clone -q "$tmp/origin.git" "$tmp/w"
cd "$tmp/w"
git checkout -q -B main
mkdir -p .claude docs/work-items
printf 'items_dir: docs/work-items\nbase: origin/main\ntest_globs: ["*_test.go"]\n' > .claude/factory.yml
cat > docs/work-items/T-1.md <<'ITEM'
---
id: T-1
title: "A smoke item"
status: pending
kind: feature
priority: high
acceptance: ["AC-1 it is planned"]
---

# T-1
ITEM
git add -A
git -c commit.gpgsign=false commit -qm "smoke: one item"
git push -q origin main

fail() { echo "smoke: $1" >&2; printf '%s\n' "$2" >&2; exit 1; }
expect() { # name, output, words...
	name=$1 out=$2; shift 2
	for w in "$@"; do
		case $out in *"$w"*) ;; *) fail "factory $name does not say $w" "$out" ;; esac
	done
	echo "smoke: factory $name names $*"
}

out=$("$tmp/factory" --offline status --all) || fail "factory status --all exited $?" "$out"
expect "status --all" "$out" T-1 ready sf-judge-spec
out=$("$tmp/factory" --offline next) || fail "factory next exited $?" "$out"
[ "$out" = T-1 ] || fail "factory next is not T-1" "$out"
echo "smoke: factory next is T-1"
out=$("$tmp/factory" --offline brief T-1) || fail "factory brief T-1 exited $?" "$out"
expect "brief T-1" "$out" "sf-judge-spec T-1" "A smoke item"
echo "smoke: pass"
