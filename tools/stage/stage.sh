#!/bin/sh
# make stage (T-082, D-147): the product a study walks (D-144). It builds the
# factory from the tree it runs in into $FACTORY_STAGE, and seeds there a bare
# origin and a clone from the seed $FACTORY_SEED names; it prints how to run
# the binary in the clone. It copies the plugin into $FACTORY_STAGE/plugin, and
# $FACTORY_STAGE/factory loads that copy (T-094, D-261). The stage holds no
# source, test, step or docs of this repository: a walker meets the factory as
# an adopter does. The seeds are listed in docs/process.md's "## Seeds"; unset
# or empty is roadmap.
set -eu

# The seeds this script knows; process.md's ## Seeds lists the same.
seeds="roadmap"

fail() { echo "stage: $*" >&2; exit 2; }

[ -n "${FACTORY_STAGE:-}" ] || fail "FACTORY_STAGE is not set: name an empty directory"
seed=${FACTORY_SEED:-roadmap}
case " $seeds " in
*" $seed "*) ;;
*) fail "unknown seed \"$seed\"; known seeds: $(echo $seeds | sed 's/ /, /g')" ;;
esac
if [ -e "$FACTORY_STAGE" ]; then
	[ -d "$FACTORY_STAGE" ] || fail "FACTORY_STAGE $FACTORY_STAGE is not a directory"
	[ -z "$(ls -A "$FACTORY_STAGE")" ] || fail "FACTORY_STAGE $FACTORY_STAGE is not empty"
fi
here=$(cd "$(dirname "$0")/../.." && pwd -P)
# The stage keeps the source away by distance (D-144): never inside the tree
# this script runs from. Resolve the nearest directory that exists.
case $FACTORY_STAGE in /*) want=$FACTORY_STAGE ;; *) want=$(pwd -P)/$FACTORY_STAGE ;; esac
up=$want
while [ ! -d "$up" ]; do up=$(dirname "$up"); done
real=$(cd "$up" && pwd -P)${want#"$up"}
case $real/ in "$here"/*) fail "FACTORY_STAGE $FACTORY_STAGE is inside $here: name a directory outside the source" ;; esac
mkdir -p "$FACTORY_STAGE"
stage=$(cd "$FACTORY_STAGE" && pwd)
# A stage that fails partway is emptied, so it can be run again.
trap 'code=$?; if [ "$code" -ne 0 ]; then find "$stage" -mindepth 1 -maxdepth 1 -exec rm -rf {} +; fi' EXIT
trap 'exit 1' INT TERM

# The plugin, as the marketplace entry installs it: a command that starts a
# session needs it, and the walk cannot set FACTORY_PLUGIN_DIR for the walker.
plugin=$stage/plugin
mkdir "$plugin"
cp -R "$here/.claude-plugin" "$here/skills" "$here/agents" "$plugin/"

# The stage runs in an export with no .git (D-144 §1): no VCS stamp.
(cd "$here" && "${GO:-go}" build -buildvcs=false -trimpath -o "$plugin/bin/factory" ./cmd/factory)

# What the walker runs: the binary with FACTORY_PLUGIN_DIR set, whatever the
# walker's shell holds. The path is single-quoted, its own quotes escaped.
quoted=$(printf '%s\n' "$plugin" | sed "s/'/'\\\\''/g")
cat > "$stage/factory" <<SH
#!/bin/sh
FACTORY_PLUGIN_DIR='$quoted'
export FACTORY_PLUGIN_DIR
exec "\$FACTORY_PLUGIN_DIR/bin/factory" "\$@"
SH
chmod +x "$stage/factory"

export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
# A runner session's push lock reaches git as GIT_CONFIG_COUNT and its
# KEY_n/VALUE_n pairs (or GIT_CONFIG_PARAMETERS); the seed pushes to its own
# origin, so drop them, as make smoke does.
i=0
while [ "$i" -lt "${GIT_CONFIG_COUNT:-0}" ]; do
	unset "GIT_CONFIG_KEY_$i" "GIT_CONFIG_VALUE_$i"
	i=$((i + 1))
done
unset GIT_CONFIG_COUNT GIT_CONFIG_PARAMETERS
export GIT_AUTHOR_NAME=stage GIT_AUTHOR_EMAIL=stage@example.com
export GIT_COMMITTER_NAME=stage GIT_COMMITTER_EMAIL=stage@example.com

origin=$stage/origin.git
repo=$stage/repo
git init -q --bare -b main "$origin"
git -c advice.detachedHead=false clone -q "$origin" "$repo" 2>&1 | grep -v "cloned an empty repository" >&2 || true
[ -d "$repo/.git" ] || fail "git clone $origin failed"
cd "$repo"
git checkout -q -B main
git config user.name walker
git config user.email walker@example.com
git config commit.gpgsign false

# item ID STATUS TITLE CRITERION...: writes docs/work-items/ID.md.
item() {
	id=$1 status=$2 title=$3
	shift 3
	{
		printf -- '---\nid: %s\ntitle: "%s"\nstatus: %s\nkind: feature\npriority: medium\nacceptance:\n' "$id" "$title" "$status"
		for c in "$@"; do printf '  - "%s"\n' "$c"; done
		printf -- '---\n\n# %s: %s\n\n## Why\n\nThe greeter is the product; %s is one step of it.\n' "$id" "$title" "$id"
	} > "docs/work-items/$id.md"
}

# plan ID QUESTIONS: writes docs/work-items/ID/plan.md.
plan() {
	mkdir -p "docs/work-items/$1"
	printf '# %s plan\n\n## Owner questions\n\n%s\n\n## Stages\n\n### Stage 1\n\nThe whole item, test-first.\n' "$1" "$2" > "docs/work-items/$1/plan.md"
}

commit() { git add -A && git commit -qm "$1"; }

# branch ID SLUG: a branch from main claiming ID, status in-progress.
branch() {
	git checkout -q -b "feat/$1-$2" main
	sed "s/^status: pending\$/status: in-progress/" "docs/work-items/$1.md" > "docs/work-items/$1.md.new"
	mv "docs/work-items/$1.md.new" "docs/work-items/$1.md"
	commit "docs($1): claim"
}

seed_roadmap() {
	mkdir -p .claude docs/work-items docs/decisions bin tests
	cat > .claude/factory.yml <<'YML'
# A small product on the factory: a greeter, built item by item.
items_dir: docs/work-items
base: origin/main
test_globs: ["tests/*_test.sh"]
decisions: docs/decisions
forge: none
merge: self
commands:
  gate: sh tests/run.sh
  test: sh tests/run.sh
# Each session attempt of factory run, step and file is capped at $1 (D-262).
session: {max_budget_usd: 1}
YML
	cat > README.md <<'MD'
# greeter

A command that greets people. Its work is tracked with the software
factory: items under docs/work-items, decisions under docs/decisions.
MD
	printf '#!/bin/sh\necho "hello, ${1:-world}"\n' > bin/greet
	chmod +x bin/greet
	printf '#!/bin/sh\nset -e\nfor t in tests/*_test.sh; do sh "$t"; done\necho ok\n' > tests/run.sh
	printf '#!/bin/sh\n# T-6 AC-1: greet with no name greets the world\n[ "$(sh bin/greet)" = "hello, world" ]\n' > tests/greet_test.sh
	item T-1 pending "greet prints the time of day" \
		"AC-1 greet --time prints good morning before noon and good afternoon after it"
	item T-2 pending "greet reads a name from GREET_NAME" \
		"AC-1 with GREET_NAME set and no argument, greet greets that name"
	item T-3 pending "greet can shout" \
		"AC-1 greet --shout prints the greeting in capitals"
	item T-4 pending "greet greets several names" \
		"AC-1 greet ann bob prints one line per name"
	item T-5 pending "greet speaks Spanish" \
		"AC-1 greet --lang es prints hola"
	item T-6 done "greet greets the world" \
		"AC-1 greet with no name prints hello, world"
	cat > docs/decisions/D-1.md <<'MD'
# D-1 — The greeting is printed on stdout with a newline, and nothing else

**Date**: 2026-11-20

**status**: proposed

**Accepted by**: nobody yet.

**Context**: scripts read the greeting; anything else on stdout would break them.

**Decision**: greet prints one line per greeting on stdout; errors go to stderr.

**Supersedes**: nothing.
MD
	commit "greeter: the first items"
	git push -q origin main

	# T-2 planned: claimed, a plan with no open question.
	branch T-2 greet-name
	plan T-2 None.
	commit "docs(T-2): plan"

	# T-3 building: planned, with work and no test naming its criterion.
	branch T-3 greet-shout
	plan T-3 None.
	commit "docs(T-3): plan"
	printf '#!/bin/sh\ncase $1 in --shout) shift; echo "HELLO, ${1:-WORLD}" ;; *) echo "hello, ${1:-world}" ;; esac\n' > bin/greet
	commit "feat(T-3): greet --shout, first cut"

	# T-4 built: planned, with work and a test naming every criterion.
	branch T-4 greet-many
	plan T-4 None.
	commit "docs(T-4): plan"
	printf '#!/bin/sh\n[ $# -gt 0 ] || set -- world\nfor n; do echo "hello, $n"; done\n' > bin/greet
	printf '#!/bin/sh\n# T-4 AC-1: greet ann bob prints one line per name\n[ "$(sh bin/greet ann bob | wc -l | tr -d " ")" = 2 ]\n' > tests/many_test.sh
	commit "feat(T-4): greet several names"

	# T-5 needs-owner: a plan with an open question the questions judge
	# kept for the owner, its verdict current for the plan's blob.
	branch T-5 greet-spanish
	plan T-5 "- Which Spanish: hola for everyone, or buenos días by the clock? It changes what users in Spain and Argentina see, which only the owner decides."
	commit "docs(T-5): plan"
	mkdir -p docs/work-items/T-5/judgments
	printf -- '---\njudge: questions\nverdict: owner\nsha: %s\n---\n\nThe question reaches users the vision names; it is the owner'"'"'s.\n' \
		"$(git hash-object docs/work-items/T-5/plan.md)" > docs/work-items/T-5/judgments/questions.md
	commit "docs(T-5): questions judged"

	git checkout -q main
	git push -q origin feat/T-2-greet-name feat/T-3-greet-shout feat/T-4-greet-many feat/T-5-greet-spanish
	for b in T-2-greet-name T-3-greet-shout T-4-greet-many T-5-greet-spanish; do
		git branch -q -D "feat/$b"
	done
	git fetch -q origin
}

"seed_$seed"

cat <<EOF
The factory is staged in $stage (seed $seed):
  $stage/factory   the factory, built from this release
  $stage/plugin    the plugin the staged factory loads in every session it
                   starts; there is nothing to install or set
  $stage/repo      a repository on the factory (forge: none), cloned from
                   $stage/origin.git, with items waiting, in flight and done
Run it in the clone:
  cd "$stage/repo" && ../factory --help
EOF
