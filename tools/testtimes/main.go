// Command testtimes reads go test -json on stdin and prints each package's
// elapsed seconds, slowest first, then the wall clock from -start (unix
// seconds, the pipeline's start; else its own) to the end of its input
// (T-085, make test-times, D-152). It exits 1, naming each package, when a
// package's tests fail or do not build, when a last line `go-test-exit N`
// says go test exited N, and when it read no package at all. A failed
// test's output and a build's errors go to stderr. It is a person's and a
// try's command, never a check (D-001).
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

// event is the part of a go test -json event this tool reads.
type event struct {
	Action  string
	Package string
	Test    string
	Elapsed float64
	Output  string
}

// pkg is one package's final result.
type pkg struct {
	name    string
	action  string
	elapsed float64
}

func main() {
	start := flag.Int64("start", 0, "the run's start in unix seconds (default: now)")
	flag.Parse()
	t0 := time.Now()
	if *start > 0 {
		t0 = time.Unix(*start, 0)
	}
	os.Exit(run(os.Stdin, os.Stdout, os.Stderr, t0))
}

func run(in io.Reader, stdout, stderr io.Writer, start time.Time) int {
	final := map[string]pkg{}
	// output holds each test's output lines until it ends, printed when it
	// fails, or when its package fails with it unfinished.
	output := map[[2]string][]string{}
	flush := func(key [2]string) {
		for _, l := range output[key] {
			fmt.Fprint(stderr, l)
		}
		delete(output, key)
	}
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
		// A compiler's errors (Go 1.24 on) are build-output events with an
		// ImportPath and no Package.
		if ev.Action == "build-output" {
			fmt.Fprint(stderr, ev.Output)
			continue
		}
		if ev.Package == "" {
			continue
		}
		key := [2]string{ev.Package, ev.Test}
		switch ev.Action {
		case "output":
			output[key] = append(output[key], ev.Output)
		case "pass", "skip":
			delete(output, key)
		case "fail":
			if ev.Test == "" {
				// Tests that never ended (a timeout, a crash) hold the cause.
				var open [][2]string
				for k := range output {
					if k[0] == ev.Package && k[1] != "" {
						open = append(open, k)
					}
				}
				sort.Slice(open, func(i, j int) bool { return open[i][1] < open[j][1] })
				for _, k := range open {
					flush(k)
				}
			}
			flush(key)
		}
		if ev.Test == "" && (ev.Action == "pass" || ev.Action == "fail" || ev.Action == "skip") {
			final[ev.Package] = pkg{ev.Package, ev.Action, ev.Elapsed}
		}
	}
	wall := time.Since(start).Seconds()
	if err := sc.Err(); err != nil {
		fmt.Fprintf(stderr, "testtimes: %v\n", err)
		return 1
	}
	if len(final) == 0 {
		fmt.Fprintln(stdout, "testtimes: no packages")
		return 1
	}
	pkgs := make([]pkg, 0, len(final))
	for _, p := range final {
		pkgs = append(pkgs, p)
	}
	sort.Slice(pkgs, func(i, j int) bool {
		if pkgs[i].elapsed != pkgs[j].elapsed {
			return pkgs[i].elapsed > pkgs[j].elapsed
		}
		return pkgs[i].name < pkgs[j].name
	})
	failed := 0
	for _, p := range pkgs {
		fmt.Fprintf(stdout, "%.1fs  %s\n", p.elapsed, p.name)
		if p.action == "fail" {
			failed++
		}
	}
	fmt.Fprintf(stdout, "wall %.1fs\n", wall)
	if failed == 0 && goExit == 0 {
		return 0
	}
	for _, p := range pkgs {
		if p.action == "fail" {
			fmt.Fprintf(stdout, "FAIL %s\n", p.name)
		}
	}
	if goExit != 0 {
		fmt.Fprintf(stdout, "go test exited %d\n", goExit)
	}
	return 1
}
