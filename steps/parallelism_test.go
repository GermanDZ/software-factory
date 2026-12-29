package steps

import (
	"os"
	"strings"
	"testing"
)

func TestTestParallelism(t *testing.T) {
	t.Parallel()
	t.Run("BUG-050 AC-4: the build and tests-judge skills say to run make test, make check and make test-times at the Makefile's default TEST_P and TEST_PARALLEL unless the operator's environment raises them", func(t *testing.T) {
		t.Parallel()
		want := []string{"`make test`", "`make check`", "`make test-times`", "`TEST_P`", "`TEST_PARALLEL`", "default", "unless the operator's environment raises them"}
		for _, name := range []string{"sf-build", "sf-judge-tests"} {
			b, err := os.ReadFile("../skills/" + name + "/SKILL.md")
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, line := range strings.Split(string(b), "\n") {
				ok := true
				for _, w := range want {
					if !strings.Contains(line, w) {
						ok = false
						break
					}
				}
				if ok {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("%s has no line naming all of %q", name, want)
			}
		}
	})
}
