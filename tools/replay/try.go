package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/GermanDZ/software-factory/internal/environ"
	"github.com/GermanDZ/software-factory/tools/replay/replaycase"
)

// try runs each case's checks on three trees: the item's merge, the other
// correct build and the merge's first parent. A check is fair when it passes
// on the first two and does not on the last; each other outcome is a fault,
// printed with its case, criterion and tree. What go test printed is kept in
// <out>/<case>/<tree>.log. A case's trees are one checkout put on each in
// turn: at one path go builds only what differs between them, and make check
// tries the ten real cases (D-274).
func (r *run) try() (faults int, err error) {
	checked, dropped := 0, 0
	for _, c := range r.cases {
		acs, err := c.Checked()
		if err != nil {
			return faults, err
		}
		checked, dropped = checked+len(acs), dropped+len(c.Dropped)
		fmt.Fprintf(r.stdout, "%s: %d checked, %d dropped\n", c.Item, len(acs), len(c.Dropped))
		if len(acs) == 0 {
			continue
		}
		fault := func(ac, what, tree string) {
			faults++
			fmt.Fprintf(r.stdout, "%s %s: %s on %s\n", c.Item, ac, what, tree)
		}
		dir := filepath.Join(r.out, c.Item)
		sd, err := r.tree(r.src, c.Merge, dir)
		if err != nil {
			return faults, fmt.Errorf("%s: %w", c.Item, err)
		}
		for _, tree := range []string{"merge", "other", "parent"} {
			r.logf("%s: trying its checks on %s", c.Item, tree)
			causes, err := r.tryOn(c, tree, sd, filepath.Join(dir, tree+".log"))
			if err != nil {
				return faults, fmt.Errorf("%s: %s: %w", c.Item, tree, err)
			}
			uncompiled := false
			for _, ac := range acs {
				switch cause := causes[ac]; {
				case tree == "parent" && cause == "":
					fault(ac, "passes", tree)
				case tree == "parent" && cause == "missing":
					// It ended its process before a result: it showed nothing.
					fmt.Fprintf(r.stdout, "note: %s %s: gives no result on parent, so nothing shows it fails there\n", c.Item, ac)
				case tree == "parent":
					uncompiled = uncompiled || cause == "build"
				case cause == "build":
					fault(ac, "does not compile", tree)
				case cause == noPatch:
					fault(ac, "not tried, the patch does not apply,", tree)
				case cause != "":
					fault(ac, "fails", tree)
				}
			}
			if uncompiled {
				fmt.Fprintf(r.stdout, "note: %s: the checks do not compile on parent, so they use something the merge added\n", c.Item)
			}
		}
	}
	fmt.Fprintf(r.stdout, "total: %d checked, %d dropped, %d faults\n", checked, dropped, faults)
	return faults, nil
}

// noPatch is the cause of every criterion of a case whose other build's
// patch does not apply.
const noPatch = "patch"

// tryOn puts the case's checkout sd on one of its trees, runs the checks
// there, writes what they printed to log and gives, by criterion, why each
// that did not pass did not.
func (r *run) tryOn(c replaycase.Case, tree, sd, log string) (map[string]string, error) {
	rev := c.Merge
	if tree == "parent" || tree == "other" && c.Other.Onto == "parent" {
		rev += "^1"
	}
	// -x too: what the last tree left ignored must not reach this one.
	for _, args := range [][]string{{"checkout", "-q", "-f", "--detach", rev}, {"clean", "-ffdqx"}} {
		if out, err := environ.Command(r.environ(), "git", append([]string{"-C", sd}, args...)...).CombinedOutput(); err != nil {
			return nil, fmt.Errorf("git %s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}
	causes := map[string]string{}
	printed := ""
	if tree == "other" {
		cmd := environ.Command(r.environ(), "git", "-C", sd, "apply", "--whitespace=nowarn", "-")
		cmd.Stdin = strings.NewReader(c.Patch)
		if out, err := cmd.CombinedOutput(); err != nil {
			printed = fmt.Sprintf("git apply: %v\n%s", err, out)
			r.logf("%s: %s", c.Item, printed)
			acs, err := c.Checked()
			if err != nil {
				return nil, err
			}
			for _, ac := range acs {
				causes[ac] = noPatch
			}
		}
	}
	if len(causes) == 0 {
		var s Score
		var err error
		if printed, err = r.scoreChecks(&s, c, sd); err != nil {
			return nil, err
		}
		for _, f := range s.Failing {
			causes[f.Criterion] = f.Cause
		}
	}
	return causes, os.WriteFile(log, []byte(printed), 0o644)
}
