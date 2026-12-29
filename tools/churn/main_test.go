package main

import (
	"bytes"
	"strings"
	"testing"
)

const stream = `{"Action":"start","Package":"m/a"}
{"Action":"output","Package":"m/a","Test":"TestX","Output":"churn: 999 files\n"}
{"Action":"output","Package":"m/a","Output":"churn: 7 files\n"}
{"Action":"pass","Package":"m/a"}
{"Action":"output","Package":"m/b","Output":"churn: 12 files\n"}
{"Action":"pass","Package":"m/b"}
{"Action":"pass","Package":"m/quiet"}
`

func TestRun(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name, in   string
		limit, out int
		want, errs []string
	}{
		{"under the bound", stream + "go-test-exit 0\n", 19, 0, []string{"      12  m/b\n       7  m/a\n", "total 19 files (bound 19;"}, nil},
		{"above the bound", stream + "go-test-exit 0\n", 18, 1, []string{"total 19 files (bound 18;"}, []string{"created 19 files, above the bound of 18"}},
		{"a failed package", stream + `{"Action":"fail","Package":"m/c"}` + "\ngo-test-exit 1\n", 100, 1, nil, []string{"FAIL m/c"}},
		{"go test failed alone", stream + "go-test-exit 2\n", 100, 1, nil, []string{"go test exited 2"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			var out, errb bytes.Buffer
			if got := run(strings.NewReader(c.in), &out, &errb, c.limit); got != c.out {
				t.Errorf("exit %d, want %d\n%s%s", got, c.out, out.String(), errb.String())
			}
			for _, w := range c.want {
				if !strings.Contains(out.String(), w) {
					t.Errorf("stdout lacks %q:\n%s", w, out.String())
				}
			}
			for _, w := range c.errs {
				if !strings.Contains(errb.String(), w) {
					t.Errorf("stderr lacks %q:\n%s", w, errb.String())
				}
			}
			if strings.Contains(out.String(), "m/quiet") {
				t.Errorf("a package with no count is listed:\n%s", out.String())
			}
		})
	}
}
