// Command testtimes reads go test -json on stdin and prints each package's
// elapsed seconds, slowest first, then the wall clock from its start to the
// end of its input (T-085, make test-times). It exits 1, naming each package,
// when a package's tests fail, and when it read no package at all. It is a
// person's and a try's command, never a check (D-001).
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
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
	os.Exit(run(os.Stdin, os.Stdout, os.Stderr, time.Now()))
}

func run(in io.Reader, stdout, stderr io.Writer, start time.Time) int {
	final := map[string]pkg{}
	// output holds each test's output lines until it ends, printed when it fails.
	output := map[[2]string][]string{}
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	for sc.Scan() {
		var ev event
		if json.Unmarshal(sc.Bytes(), &ev) != nil || ev.Package == "" {
			continue
		}
		key := [2]string{ev.Package, ev.Test}
		switch ev.Action {
		case "output":
			output[key] = append(output[key], ev.Output)
		case "pass", "skip":
			delete(output, key)
		case "fail":
			for _, l := range output[key] {
				fmt.Fprint(stderr, l)
			}
			delete(output, key)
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
	if failed == 0 {
		return 0
	}
	for _, p := range pkgs {
		if p.action == "fail" {
			fmt.Fprintf(stdout, "FAIL %s\n", p.name)
		}
	}
	return 1
}
