package tools

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// The Mutants column (T-120): the repository's commands.mutants writes
// patches, each a mutant of the lines the branch changed, and each
// criterion's test lines run against every patch in a detached scratch
// worktree of the head. Killed over tried is a report: it never changes
// the exit, NotPassing or the draft rule (D-001).

// fillMutants sets Mutants on every row of ev, whose rows' naming files
// are files (same order), from the item's worktree wt at its HEAD sha,
// when the adapter sets commands.mutants. Like fillBase, it never returns
// an error: what keeps it from running is the column's word, the reason
// on stderr.
//
// The command runs once in wt, locked, {base} the merge base, {max}
// mutants_max and {out} an empty directory. The first mutants_max patches by
// name are applied one at a time in a scratch worktree of the head, reset
// between them, where each runnable row's test lines first run unmutated. A
// mutant is killed when a line fails and its commands.test_build line passes;
// one that does not apply or does not build is not tried. The column never
// changes the exit, NotPassing or pr's draft rule (D-001).
func fillMutants(env Env, wt, sha string, ev *Evidence, files [][]string) {
	a := env.Engine.Adapter
	command := strings.TrimSpace(a.Commands["mutants"])
	if command == "" {
		return
	}
	ev.Mutants = true
	say := func(format string, args ...any) {
		fmt.Fprintf(env.Stderr, "factory: evidence: mutants: "+format+"\n", args...)
	}
	// A row the head could not run, or failed, keeps a word.
	runnable := false
	for i, r := range ev.Rows {
		switch r.Result {
		case "pass":
			runnable = true
		case "fail":
			ev.Rows[i].Mutants = "not run (fails on the head)"
		default:
			ev.Rows[i].Mutants = r.Result
		}
	}
	set := func(word string) {
		for i := range ev.Rows {
			if ev.Rows[i].Mutants == "" {
				ev.Rows[i].Mutants = word
			}
		}
	}
	if !runnable {
		return
	}
	// Without test_build a red may be a mutant that does not build, which
	// is never counted (AC-4).
	build := strings.TrimSpace(a.Commands["test_build"])
	if build == "" {
		set("not run (no commands.test_build)")
		return
	}
	mb, err := mergeBase(env, wt, sha)
	if err != nil {
		say("%v", err)
		set("not run (no merge base)")
		return
	}
	out, err := os.MkdirTemp("", "factory-mutants-")
	if err != nil {
		say("%v", err)
		set("not run (no scratch tree)")
		return
	}
	defer os.RemoveAll(out)
	limit := a.MutantsLimit()
	if !safe.MatchString(mb) || !safe.MatchString(out) {
		say("%s or %s is outside the safe set", mb, out)
		set("not run (unsafe path)")
		return
	}
	// The command and the tests are the branch's code: locked (BUG-033).
	vars, done, err := lockedEnv(env)
	defer done()
	if err != nil {
		say("%v", err)
		set("not run (no environment)")
		return
	}
	sh := func(dir, line string) bool {
		cmd := exec.Command("/bin/sh", "-c", line)
		cmd.Dir = dir
		cmd.Env = vars
		cmd.Stdout, cmd.Stderr = env.Stderr, env.Stderr
		return cmd.Run() == nil
	}
	line := strings.NewReplacer("{base}", mb, "{max}", strconv.Itoa(limit), "{out}", out).Replace(command)
	if !sh(wt, line) {
		say("%s exited non-zero", line)
		set("not run (mutants command failed)")
		return
	}
	entries, err := os.ReadDir(out) // sorted by name
	if err != nil {
		say("%v", err)
		set("not run (mutants command failed)")
		return
	}
	var patches []string
	for _, e := range entries {
		if e.Type().IsRegular() {
			patches = append(patches, e.Name())
		}
	}
	if len(patches) > limit {
		say("the command wrote %d mutants; the first %d by name are tried (mutants_max)", len(patches), limit)
		patches = patches[:limit]
	}
	dir, cleanup, err := scratchAt(env, "factory-mutant-", sha)
	defer cleanup()
	if err != nil {
		say("%v", err)
		set("not run (no scratch tree)")
		return
	}
	// A row whose lines do not pass in the unmutated scratch tree (an
	// ignored file, the path, a flaky test) would read every mutant as
	// killed: it is not counted.
	clean := map[string]bool{}
	for i := range ev.Rows {
		if ev.Rows[i].Mutants != "" {
			continue
		}
		for _, f := range files[i] {
			if l, ok := expandTest(ev.Command, f); ok {
				if _, done := clean[l]; !done {
					clean[l] = sh(dir, l)
				}
				if !clean[l] {
					ev.Rows[i].Mutants = "not run (fails in the scratch tree)"
				}
			}
		}
	}
	resetScratch(env, dir)
	killed, tried := make([]int, len(ev.Rows)), make([]int, len(ev.Rows))
	for _, p := range patches {
		abs := filepath.Join(out, p)
		if o, err := git(dir, "apply", "--check", abs); err != nil {
			say("%s does not apply, not tried: %v: %s", p, err, strings.TrimSpace(string(o)))
			continue
		}
		if o, err := git(dir, "apply", abs); err != nil {
			say("%s does not apply, not tried: %v: %s", p, err, strings.TrimSpace(string(o)))
			resetScratch(env, dir)
			continue
		}
		ev.MutantsRan++
		ran, built := map[string]bool{}, map[string]bool{}
		run := func(m map[string]bool, l string) bool {
			if ok, done := m[l]; done {
				return ok
			}
			m[l] = sh(dir, l)
			return m[l]
		}
		for i := range ev.Rows {
			if ev.Rows[i].Mutants != "" {
				continue
			}
			failed, noBuild := false, false
			for _, f := range files[i] {
				l, ok := expandTest(ev.Command, f)
				if !ok || run(ran, l) {
					continue
				}
				if b, ok := expandTest(build, f); ok && run(built, b) {
					failed = true
				} else {
					noBuild = true
				}
			}
			if noBuild {
				continue // does not build: not tried (AC-4)
			}
			tried[i]++
			if failed {
				killed[i]++
			}
		}
		resetScratch(env, dir)
	}
	ev.MutantsBase = mb
	for i := range ev.Rows {
		if ev.Rows[i].Mutants == "" {
			ev.Rows[i].Mutants = fmt.Sprintf("%d/%d", killed[i], tried[i])
		}
	}
}

// resetScratch puts the scratch worktree dir back at its commit: the
// mutant's changes and any file it or a test made, ignored files apart.
func resetScratch(env Env, dir string) {
	for _, args := range [][]string{{"reset", "-q", "--hard"}, {"clean", "-fdq"}} {
		if o, err := git(dir, args...); err != nil {
			fmt.Fprintf(env.Stderr, "factory: evidence: mutants: git %s: %v: %s\n", strings.Join(args, " "), err, o)
		}
	}
}
