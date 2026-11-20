package state

import (
	"testing"
)

// TestChecksChanged is the engine's reading of the adapter's checks (T-044,
// D-117): the paths a branch changes against its merge-base, counted.
func TestChecksChanged(t *testing.T) {
	t.Parallel()
	const checks = "checks: [Makefile, tools/process/, \"steps/judge-*.md\"]\n"

	r := newRepo(t)
	r.write("Makefile", "check:\n\tgo test ./...\n")
	r.write("tools/process/a_test.go", "package p\n// one\n// two\n")
	r.write("steps/judge-tests.md", "rubric\n")
	r.write("steps/build.md", "build\n")
	r.write("logo.bin", "x")
	r.commit("base")
	r.git("push", "-q", "origin", "main")
	r.git("switch", "-q", "-c", "feat/T-7-x")
	r.write("tools/process/a_test.go", "package p\n// one changed\n// three\n// four\n")
	r.write("tools/process/sub/b_test.go", "package sub\n")
	r.write("steps/judge-tests.md", "softer rubric\n")
	r.write("steps/build.md", "build, changed\n")
	r.write("steps/judge-x/deep.md", "not matched: * does not cross /\n")
	r.commit("work")
	// A binary file under a listed directory.
	r.write("tools/process/blob.bin", "\x00\x01\x02")
	r.commit("binary")
	// The base moves with a change to a check, and is merged: not counted.
	r.git("switch", "-q", "main")
	r.write("Makefile", "check:\n\tgo test -race ./...\n")
	r.commit("base makefile")
	r.git("push", "-q", "origin", "main")
	r.git("switch", "-q", "feat/T-7-x")
	r.git("merge", "-q", "--no-edit", "origin/main")
	head := r.out("rev-parse", "HEAD")

	got, err := r.parsed(checks).ChecksChanged(head)
	if err != nil {
		t.Fatal(err)
	}
	want := []CheckChange{
		{Path: "steps/judge-tests.md", Entry: "steps/judge-*.md", Added: 1, Removed: 1},
		{Path: "tools/process/a_test.go", Entry: "tools/process", Added: 3, Removed: 2},
		{Path: "tools/process/blob.bin", Entry: "tools/process", Binary: true},
		{Path: "tools/process/sub/b_test.go", Entry: "tools/process", Added: 1},
	}
	if len(got) != len(want) {
		t.Fatalf("ChecksChanged is %+v, want %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("change %d is %+v, want %+v", i, got[i], want[i])
		}
	}
	if got[0].Counts() != "+1 −1" || got[2].Counts() != "binary" {
		t.Errorf("counts read %q and %q", got[0].Counts(), got[2].Counts())
	}

	if got, err := r.parsed("").ChecksChanged(head); err != nil || got != nil {
		t.Errorf("with no checks: %+v, %v", got, err)
	}
	if _, err := r.parsed(checks).ChecksChanged("0000000000000000000000000000000000000001"); err == nil {
		t.Error("an unknown ref gave no error")
	}
}
