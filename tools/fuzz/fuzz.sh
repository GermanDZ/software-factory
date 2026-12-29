#!/bin/sh
# make fuzz T=<duration> (T-136, D-226): every fuzz target go test -list
# '^Fuzz' finds under ./..., fuzzed for T, one after another. A target that
# fails prints the path of its failing input, which go test keeps under the
# package's testdata/fuzz/<Target>/ and runs from then on; the run goes on to
# the next target and exits 1 at the end. A person's and a retrospective's
# command: make check does not run it, the seeds run in make test.
# FUZZ_PARALLEL, when set, is go test's -parallel, the fuzzing workers
# (GOMAXPROCS otherwise); T may be a count, as 1000x, as -fuzztime reads it.
T=$1
GO=${GO:-go}
if [ -z "$T" ]; then
	echo "usage: make fuzz T=<duration>, as make fuzz T=30s" >&2
	exit 2
fi
list=$($GO test -list '^Fuzz' ./...) || { printf '%s\n' "$list" >&2; exit 1; }
# go test -list prints a package's targets, then its "ok <package>" line.
targets=$(printf '%s\n' "$list" | awk '/^Fuzz/ { n[++c] = $1; next } /^ok/ { for (i = 1; i <= c; i++) print $2, n[i] } { c = 0 }')
if [ -z "$targets" ]; then
	echo "fuzz: no fuzz target under ./..." >&2
	exit 1
fi
log=$(mktemp) || exit 1
trap 'rm -f "$log"' EXIT
failed=0
while read -r pkg name; do
	echo "fuzz: $name in $pkg for $T"
	if $GO test -run '^$' -fuzz "^$name\$" -fuzztime "$T" ${FUZZ_PARALLEL:+-parallel "$FUZZ_PARALLEL"} "$pkg" >"$log" 2>&1; then
		cat "$log"
		continue
	fi
	cat "$log"
	failed=1
	input=$(sed -n 's/.*Failing input written to \(.*\)$/\1/p' "$log" | head -n 1)
	if [ -n "$input" ]; then
		echo "fuzz: $name in $pkg failed: $($GO list -f '{{.Dir}}' "$pkg")/$input"
	else
		echo "fuzz: $name in $pkg failed with no input written"
	fi
done <<LIST
$targets
LIST
exit $failed
