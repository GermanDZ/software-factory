package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// root is the repository's root, two levels up.
var root, _ = filepath.Abs("../..")

// fixture copies testdata/mod into a temp directory and returns it.
func fixture(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "mod")
	if err := os.CopyFS(dir, os.DirFS("testdata/mod")); err != nil {
		t.Fatal(err)
	}
	return dir
}

// testTimes runs make test-times from this repository's Makefile in dir.
func testTimes(t *testing.T, dir string) (string, string, error) {
	t.Helper()
	cmd := exec.Command("make", "-s", "-f", filepath.Join(root, "Makefile"), "test-times")
	cmd.Dir = dir
	var out, errb strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	return out.String(), errb.String(), err
}

func TestTestTimes(t *testing.T) {
	t.Parallel()
	t.Run("T-085 AC-1: make test-times prints each package's elapsed seconds slowest first, then the wall clock", func(t *testing.T) {
		out, errOut, err := testTimes(t, fixture(t))
		if err != nil {
			t.Fatalf("make test-times: %v\n%s\n%s", err, out, errOut)
		}
		lines := strings.Split(strings.TrimSpace(out), "\n")
		if len(lines) != 3 {
			t.Fatalf("want two package lines and a wall line, got:\n%s", out)
		}
		f := strings.Fields(lines[0])
		if len(f) != 2 || f[1] != "example.com/testtimesfixture/slow" {
			t.Fatalf("first line is not the slow package: %q\n%s", lines[0], out)
		}
		secs, err := strconv.ParseFloat(strings.TrimSuffix(f[0], "s"), 64)
		if err != nil || secs < 2.0 {
			t.Fatalf("slow package reads %q, want at least 2.0s", f[0])
		}
		q := strings.Fields(lines[1])
		if len(q) != 2 || q[1] != "example.com/testtimesfixture/quick" {
			t.Fatalf("second line is not the quick package: %q", lines[1])
		}
		qs, err := strconv.ParseFloat(strings.TrimSuffix(q[0], "s"), 64)
		if err != nil || qs > secs {
			t.Fatalf("quick package reads %q, slow %q", q[0], f[0])
		}
		w := strings.Fields(lines[2])
		if len(w) != 2 || w[0] != "wall" {
			t.Fatalf("last line is not the wall clock: %q", lines[2])
		}
		ws, err := strconv.ParseFloat(strings.TrimSuffix(w[1], "s"), 64)
		if err != nil || ws < 2.0 {
			t.Fatalf("wall reads %q, want at least 2.0s", w[1])
		}
	})
	t.Run("T-085 AC-1: make test-times exits non-zero naming a package whose tests fail", func(t *testing.T) {
		dir := fixture(t)
		if err := os.Mkdir(filepath.Join(dir, "fails"), 0o755); err != nil {
			t.Fatal(err)
		}
		src := "package fails\n\nimport \"testing\"\n\nfunc TestFails(t *testing.T) { t.Fatal(\"broken on purpose\") }\n"
		if err := os.WriteFile(filepath.Join(dir, "fails", "fails_test.go"), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		out, errOut, err := testTimes(t, dir)
		if err == nil {
			t.Fatalf("make test-times exited 0 with a failing package:\n%s", out)
		}
		if !strings.Contains(out, "FAIL example.com/testtimesfixture/fails") {
			t.Fatalf("output does not name the failing package:\n%s\n%s", out, errOut)
		}
		if strings.Contains(out, "FAIL example.com/testtimesfixture/slow") || strings.Contains(out, "FAIL example.com/testtimesfixture/quick") {
			t.Fatalf("output names a passing package as failed:\n%s", out)
		}
		if !strings.Contains(errOut, "broken on purpose") {
			t.Fatalf("stderr does not carry the failing test's output:\n%s", errOut)
		}
	})
	t.Run("T-085 AC-1: make test-times exits non-zero naming a package that does not build, with the compiler's error", func(t *testing.T) {
		dir := fixture(t)
		if err := os.Mkdir(filepath.Join(dir, "broken"), 0o755); err != nil {
			t.Fatal(err)
		}
		src := "package broken\n\nimport \"testing\"\n\nfunc TestBroken(t *testing.T) { unusedVar := 1 }\n"
		if err := os.WriteFile(filepath.Join(dir, "broken", "broken_test.go"), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		out, errOut, err := testTimes(t, dir)
		if err == nil || !strings.Contains(out, "FAIL example.com/testtimesfixture/broken") {
			t.Fatalf("a package that does not build: err %v, output:\n%s", err, out)
		}
		if !strings.Contains(errOut, "unusedVar") {
			t.Fatalf("stderr lacks the compiler's error:\n%s", errOut)
		}
	})
	t.Run("T-085 AC-1: a failed package's output is printed for its tests that never ended, and the wall clock counts from -start", func(t *testing.T) {
		in := `{"Action":"run","Package":"m/a","Test":"TestHang"}
{"Action":"output","Package":"m/a","Test":"TestHang","Output":"still waiting on the server\n"}
{"Action":"output","Package":"m/a","Output":"panic: test timed out\n"}
{"Action":"fail","Package":"m/a","Elapsed":3.5}
`
		cmd := exec.Command("go", "run", ".", "-start", strconv.FormatInt(time.Now().Add(-100*time.Second).Unix(), 10))
		cmd.Stdin = strings.NewReader(in)
		var out, errb strings.Builder
		cmd.Stdout, cmd.Stderr = &out, &errb
		err := cmd.Run()
		if err == nil || !strings.Contains(out.String(), "FAIL m/a") {
			t.Fatalf("err %v, output:\n%s", err, out.String())
		}
		if !strings.Contains(errb.String(), "still waiting on the server") || !strings.Contains(errb.String(), "panic: test timed out") {
			t.Fatalf("stderr lacks the unfinished test's output:\n%s", errb.String())
		}
		lines := strings.Split(strings.TrimSpace(out.String()), "\n")
		var wall string
		for _, l := range lines {
			if strings.HasPrefix(l, "wall ") {
				wall = strings.TrimSuffix(strings.TrimPrefix(l, "wall "), "s")
			}
		}
		if w, err := strconv.ParseFloat(wall, 64); err != nil || w < 100 {
			t.Fatalf("wall %q, want at least 100s from -start:\n%s", wall, out.String())
		}
	})
	t.Run("T-085 AC-1: test-times exits non-zero when go test itself exited non-zero with every package it reported passing", func(t *testing.T) {
		cmd := exec.Command("go", "run", ".")
		cmd.Stdin = strings.NewReader(`{"Action":"pass","Package":"m/a","Elapsed":1.2}` + "\ngo-test-exit 2\n")
		out, err := cmd.CombinedOutput()
		if err == nil || !strings.Contains(string(out), "go test exited 2") || !strings.Contains(string(out), "1.2s  m/a") {
			t.Fatalf("err %v, output:\n%s", err, out)
		}
		cmd = exec.Command("go", "run", ".")
		cmd.Stdin = strings.NewReader(`{"Action":"pass","Package":"m/a","Elapsed":1.2}` + "\ngo-test-exit 0\n")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("go test exit 0: err %v, output:\n%s", err, out)
		}
	})
	t.Run("T-085 AC-1: test-times exits non-zero on input with no packages", func(t *testing.T) {
		cmd := exec.Command("go", "run", ".")
		cmd.Stdin = strings.NewReader("")
		out, err := cmd.CombinedOutput()
		if err == nil || !strings.Contains(string(out), "no packages") {
			t.Fatalf("empty input: err %v, output:\n%s", err, out)
		}
	})
}
