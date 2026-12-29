// Command churn reads go test -json on stdin and prints how many files each
// package's tests created under their TMPDIR, largest first, then the total
// (T-143, make test-churn, D-235). A package's count is the line
// "churn: <n> files" internal/testgit prints after its tests when
// FACTORY_TEST_CHURN is set; a package that prints none counts 0 and is not
// listed. It exits 1 naming the total and the bound when the total is above
// bound, and naming each package whose tests fail or do not build, or go
// test's exit when a last line `go-test-exit N` says it was not 0. It is a
// person's and a try's command, never a check (D-001, as make test-times,
// D-152).
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// baseline is the files make test created on origin/main (5c995e85) with
// only the counter added (T-143's stage 1), measured 2026-12-19 on the
// owner's Mac with make test-churn TEST_P=4 TEST_PARALLEL=8: the median of
// three runs, 255947, 255077 and 255783.
const baseline = 255783

// startT144 is what make test created at make test's defaults (TEST_P=2,
// TEST_PARALLEL=4), TMPDIR on the scratch volume, on origin/main 48e51b11
// after T-143, measured 2026-12-21 (one run): above D-236's 173,000, which
// was measured at TEST_P=4 TEST_PARALLEL=8. T-144 is measured against it.
const startT144 = 173053

// bound is the most files make test may create, recorded in D-247 with what
// stays and why (it supersedes D-236's 173,000). After T-144, three runs at
// make test's defaults, TMPDIR on the scratch volume, on 2026-12-21 created
// 138668, 138473 and 138639 files (median 138639); the bound is the highest
// rounded up to the next thousand, and one thousand more, since the counter
// catches more short-lived files on a loaded machine. Lower it in the commit
// that lowers the count; never raise it without a decision.
const bound = 140000

// packageBounds is the most files one package's tests may create, for the
// packages a criterion bounds on their own (T-144 AC-2, D-244):
// tools/process reads this tree from one copy per test process.
var packageBounds = map[string]int{
	"github.com/GermanDZ/software-factory/tools/process": 5000,
}

// event is the part of a go test -json event this tool reads.
type event struct {
	Action  string
	Package string
	Test    string
	Output  string
}

var churnLine = regexp.MustCompile(`^churn: (\d+) files\s*$`)

func main() {
	os.Exit(run(os.Stdin, os.Stdout, os.Stderr, bound))
}

func run(in io.Reader, stdout, stderr io.Writer, limit int) int {
	counts := map[string]int{}
	failed := map[string]bool{}
	goExit := 0
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	for sc.Scan() {
		if n, ok := strings.CutPrefix(sc.Text(), "go-test-exit "); ok {
			goExit, _ = strconv.Atoi(strings.TrimSpace(n))
			continue
		}
		var ev event
		if json.Unmarshal(sc.Bytes(), &ev) != nil {
			continue
		}
		if ev.Action == "build-output" {
			fmt.Fprint(stderr, ev.Output)
			continue
		}
		if ev.Package == "" || ev.Test != "" {
			continue
		}
		switch ev.Action {
		case "output":
			if m := churnLine.FindStringSubmatch(ev.Output); m != nil {
				n, _ := strconv.Atoi(m[1])
				counts[ev.Package] += n
			}
		case "fail":
			failed[ev.Package] = true
		}
	}
	if err := sc.Err(); err != nil {
		fmt.Fprintf(stderr, "churn: %v\n", err)
		return 1
	}
	names := make([]string, 0, len(counts))
	total := 0
	for p, n := range counts {
		names = append(names, p)
		total += n
	}
	sort.Slice(names, func(i, j int) bool {
		if counts[names[i]] != counts[names[j]] {
			return counts[names[i]] > counts[names[j]]
		}
		return names[i] < names[j]
	})
	for _, p := range names {
		if b, ok := packageBounds[p]; ok {
			fmt.Fprintf(stdout, "%8d  %s (bound %d)\n", counts[p], p, b)
			continue
		}
		fmt.Fprintf(stdout, "%8d  %s\n", counts[p], p)
	}
	fmt.Fprintf(stdout, "total %d files (bound %d; %d on origin/main before T-143, %d before T-144 at the defaults)\n", total, limit, baseline, startT144)
	code := 0
	var bad []string
	for p := range failed {
		bad = append(bad, p)
	}
	sort.Strings(bad)
	for _, p := range bad {
		fmt.Fprintf(stderr, "FAIL %s\n", p)
		code = 1
	}
	if goExit != 0 && len(bad) == 0 {
		fmt.Fprintf(stderr, "go test exited %d\n", goExit)
		code = 1
	}
	for _, p := range names {
		if b, ok := packageBounds[p]; ok && counts[p] > b {
			fmt.Fprintf(stderr, "churn: %s created %d files, above its bound of %d\n", p, counts[p], b)
			code = 1
		}
	}
	if total > limit {
		fmt.Fprintf(stderr, "churn: the suite created %d files, above the bound of %d\n", total, limit)
		code = 1
	}
	return code
}
