#!/bin/sh
# make product-data (T-082, D-147): the product's data after a walk (D-144):
# the staged clone's factory --json status --all, the origin's branches and
# last commits, and the clone's run log, each under a heading. Run it with the
# FACTORY_STAGE make stage filled.
set -eu

fail() { echo "product-data: $*" >&2; exit 2; }

[ -n "${FACTORY_STAGE:-}" ] || fail "FACTORY_STAGE is not set: name the directory make stage filled"
stage=$FACTORY_STAGE
[ -d "$stage/repo" ] && [ -d "$stage/origin.git" ] && [ -x "$stage/factory" ] ||
	fail "$stage holds no staged repo, origin.git and factory: run make stage first"

export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
i=0
while [ "$i" -lt "${GIT_CONFIG_COUNT:-0}" ]; do
	unset "GIT_CONFIG_KEY_$i" "GIT_CONFIG_VALUE_$i"
	i=$((i + 1))
done
unset GIT_CONFIG_COUNT GIT_CONFIG_PARAMETERS

echo "## factory --json status --all"
(cd "$stage/repo" && "$stage/factory" --offline --json status --all) || echo "factory status exited $?"
echo
echo "## Branches of origin"
git -C "$stage/origin.git" for-each-ref --format='%(refname) %(objectname:short) %(subject)' refs/heads
echo
echo "## Last commits of origin"
git -C "$stage/origin.git" log --all -n 20 --format='%h %ad %s' --date=iso-strict
echo
echo "## Run log"
common=$(git -C "$stage/repo" rev-parse --path-format=absolute --git-common-dir)
if [ -s "$common/factory/runs.jsonl" ]; then
	cat "$common/factory/runs.jsonl"
else
	echo "no run log"
fi
