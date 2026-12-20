package runner

import (
	"flag"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// zoneChild marks a child test binary that zoneRun started, so the child
// never re-runs the zone tests itself (BUG-051).
const zoneChild = "FACTORY_ZONE_CHILD"

// zoneTests are the package's tests that read the local zone: they format
// a time with its zone's name or build one in time.Local. A gate in
// Madrid runs them in Madrid only; TestTheZoneTestsPassInAnotherZone runs
// them again under another TZ, where the release runner's gate runs
// (BUG-051). A new test that reads time.Local or formats with MST joins
// the list.
var zoneTests = []string{
	"TestFactoryRunWaitsOnA429",
	"TestFactoryRunPacesToTheBudgets",
	"TestTheRunnerOpensThePullRequestAStepUsedTo",
	"TestRetroReadsANewFile",
	"TestRetroReviewRules",
	"TestRetroPushesItsFilings",
	"TestStudy",
	"TestStudyDesign",
	"TestWalk",
}

// zoneRun runs tests in this package's test binary, a child process, with
// TZ set to zone, and returns its verbose output and its error. The child
// keeps the parent's -test.parallel, so it loads the machine no more than
// the run that started it (BUG-050).
func zoneRun(t *testing.T, zone string, tests ...string) (string, error) {
	t.Helper()
	args := []string{"-test.run", "^(" + strings.Join(tests, "|") + ")$", "-test.count=1", "-test.v"}
	if f := flag.Lookup("test.parallel"); f != nil {
		args = append(args, "-test.parallel="+f.Value.String())
	}
	cmd := exec.Command(os.Args[0], args...)
	for _, kv := range os.Environ() {
		if k, _, _ := strings.Cut(kv, "="); k != "TZ" && k != zoneChild {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	cmd.Env = append(cmd.Env, "TZ="+zone, zoneChild+"=1")
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// passedAll fails t unless out, a child's verbose output, reads each of
// tests passed at the top level: a name no test has any more runs nothing
// and would pass unseen.
func passedAll(t *testing.T, out string, tests []string) {
	t.Helper()
	for _, name := range tests {
		if !strings.Contains(out, "\n--- PASS: "+name+" (") {
			t.Errorf("the child did not report %s passed", name)
		}
	}
}

func TestTheZoneTestsPassInAnotherZone(t *testing.T) {
	if os.Getenv(zoneChild) != "" {
		t.Skip("a zone child does not start another")
	}
	t.Parallel()
	t.Run("BUG-051 AC-1: TestFactoryRunWaitsOnA429 passes with TZ=UTC, where the engine prints a Madrid reset as CET, and with TZ=Europe/Madrid", func(t *testing.T) {
		t.Parallel()
		for _, zone := range []string{"UTC", "Europe/Madrid"} {
			out, err := zoneRun(t, zone, "TestFactoryRunWaitsOnA429")
			if err != nil {
				t.Fatalf("TZ=%s: TestFactoryRunWaitsOnA429 failed (%v):\n%s", zone, err, out)
			}
			passedAll(t, out, []string{"TestFactoryRunWaitsOnA429"})
		}
	})
	t.Run("BUG-051 AC-2: every test of the package that reads the local zone, TestFactoryRunWaitsOnA429 and TestFactoryRunPacesToTheBudgets among them, passes again in the test binary with TZ=UTC, and a failure there fails this test with its output", func(t *testing.T) {
		t.Parallel()
		out, err := zoneRun(t, "UTC", zoneTests...)
		if err != nil {
			t.Fatalf("with TZ=UTC the tests that read the local zone failed (%v):\n%s", err, out)
		}
		passedAll(t, out, zoneTests)
	})
}
