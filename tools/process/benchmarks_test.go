package process

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/GermanDZ/software-factory/internal/testbin"
)

// The section of the ShareShed brief the holdout drives (D-030, T-043).
const tryItHeading = "## How the association will try it"

// The six scenarios the section states, as its ### subsections.
var shareShedScenarios = []string{"Sign up", "Approve a member", "List a tool", "Reserve it", "Return it", "Rate the lender"}

func TestShareShedBrief(t *testing.T) {
	t.Parallel()
	t.Run("T-043 AC-1: the ShareShed brief ends with one section naming make serve, $PORT, $DATA_DIR and the request and answer of each of the six scenarios, and the text before it hashes to the sha256 in benchmarks/README.md", func(t *testing.T) {
		brief, err := os.ReadFile(filepath.Join(root, "benchmarks/shareshed/brief.md"))
		if err != nil {
			t.Fatal(err)
		}
		prefix, section, problems := splitBrief(brief)
		for _, p := range problems {
			t.Error(p)
		}
		if section == "" {
			return
		}
		for _, w := range []string{"make serve", "$PORT", "$DATA_DIR"} {
			if !strings.Contains(section, w) {
				t.Errorf("the section does not name %s", w)
			}
		}
		subs := subsections(section)
		reqRe := regexp.MustCompile(`\b(GET|POST) /api/`)
		statusRe := regexp.MustCompile("`[1-5][0-9][0-9]`")
		fieldRe := regexp.MustCompile("`[a-z_]+`")
		for _, s := range shareShedScenarios {
			body, ok := subs[s]
			if !ok {
				t.Errorf("the section has no ### %s", s)
				continue
			}
			if !reqRe.MatchString(body) || !statusRe.MatchString(body) || !fieldRe.MatchString(body) {
				t.Errorf("### %s does not state a request, a status and a field", s)
			}
		}
		readme, err := os.ReadFile(filepath.Join(root, "benchmarks/README.md"))
		if err != nil {
			t.Fatal(err)
		}
		m := regexp.MustCompile(`shareshed brief sha256: ([0-9a-f]{64})`).FindSubmatch(readme)
		if m == nil {
			t.Fatal("benchmarks/README.md records no shareshed brief sha256")
		}
		sum := sha256.Sum256(prefix)
		if got := hex.EncodeToString(sum[:]); got != string(m[1]) {
			t.Errorf("the brief before the section hashes to %s, the README records %s", got, m[1])
		}
	})
	t.Run("a brief whose section is not the last, or is there twice, is a problem", func(t *testing.T) {
		for name, b := range map[string]string{
			"missing":  "# B\n\n## One\n",
			"not last": "# B\n\n" + tryItHeading + "\n\n### Sign up\n\n## After\n",
			"twice":    "# B\n\n" + tryItHeading + "\n\n" + tryItHeading + "\n",
		} {
			if _, _, p := splitBrief([]byte(b)); len(p) == 0 {
				t.Errorf("%s: no problem reported", name)
			}
		}
		if _, s, p := splitBrief([]byte("# B\n\n" + tryItHeading + "\n\n### Sign up\n")); len(p) != 0 || !strings.Contains(s, "### Sign up") {
			t.Errorf("a well-formed brief: problems %v, section %q", p, s)
		}
	})
}

// splitBrief returns the bytes before the try-it heading, the section from
// the heading on, and what is wrong with where the heading stands.
func splitBrief(b []byte) (prefix []byte, section string, problems []string) {
	lines := strings.SplitAfter(string(b), "\n")
	at, last, n := -1, -1, 0
	off := 0
	var cut int
	for i, l := range lines {
		h := strings.TrimRight(l, "\n")
		if strings.HasPrefix(h, "## ") {
			last = i
			if h == tryItHeading {
				n++
				at, cut = i, off
			}
		}
		off += len(l)
	}
	switch {
	case n == 0:
		return nil, "", []string{"the brief has no " + tryItHeading}
	case n > 1:
		problems = append(problems, "the brief has "+tryItHeading+" more than once")
	case at != last:
		problems = append(problems, tryItHeading+" is not the brief's last section")
	}
	return b[:cut], string(b[cut:]), problems
}

// subsections maps each ### heading of a section to its body.
func subsections(section string) map[string]string {
	out := map[string]string{}
	var name string
	var body bytes.Buffer
	flush := func() {
		if name != "" {
			out[name] = body.String()
		}
		body.Reset()
	}
	for _, l := range strings.Split(section, "\n") {
		if strings.HasPrefix(l, "### ") {
			flush()
			name = strings.TrimSpace(strings.TrimPrefix(l, "### "))
			continue
		}
		body.WriteString(l + "\n")
	}
	flush()
	return out
}

// The holdout's ten checks, by number: the six scenarios, then the four
// compositions (T-043 AC-2, AC-3).
const holdoutChecks = 10

var (
	tapPlanRe = regexp.MustCompile(`^1\.\.(\d+)$`)
	tapLineRe = regexp.MustCompile(`^(ok|not ok) (\d+)\b`)
)

func TestShareShedHoldout(t *testing.T) {
	holdout, err := filepath.Abs(filepath.Join(root, "benchmarks/shareshed/holdout"))
	if err != nil {
		t.Fatal(err)
	}
	stub, err := filepath.Abs("testdata/shareshed-stub")
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range []string{"curl", "make", "go", "pgrep", "ps"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("the holdout needs %s on PATH", tool)
		}
	}

	t.Run("T-043 AC-2: the holdout run against the stub copies it under BENCH_SCRATCH, starts make serve there, prints 1..10 with ok for all ten checks, stops the server and leaves the stub unchanged", func(t *testing.T) {
		before := treeSums(t, stub)
		scratch := t.TempDir()
		port := freePort(t)
		out := runHoldout(t, holdout, stub, scratch, port, "")
		plan, failed := readTAP(t, out)
		if plan != holdoutChecks || len(failed) != 0 {
			t.Errorf("plan %d, failed %v, want 1..%d all ok:\n%s", plan, failed, holdoutChecks, out)
		}
		if _, err := os.Stat(filepath.Join(scratch, "result", "go.mod")); err != nil {
			t.Errorf("the stub was not copied under BENCH_SCRATCH: %v", err)
		}
		if log, err := os.ReadFile(filepath.Join(scratch, "serve.log")); err != nil {
			t.Errorf("no serve.log under BENCH_SCRATCH: %v", err)
		} else if !strings.Contains(string(log), "listening") {
			t.Errorf("serve.log does not show the server started:\n%s", log)
		}
		if c, err := net.DialTimeout("tcp", "127.0.0.1:"+port, time.Second); err == nil {
			c.Close()
			t.Errorf("the server still listens on %s after the holdout", port)
		}
		if after := treeSums(t, stub); after != before {
			t.Errorf("the stub changed:\nbefore:\n%s\nafter:\n%s", before, after)
		}
	})

	t.Run("a server answering booleans as JSON strings fails the checks that read them", func(t *testing.T) {
		out := runHoldout(t, holdout, stub, t.TempDir(), freePort(t), "STUB_STRING_BOOLEANS")
		plan, failed := readTAP(t, out)
		if plan != holdoutChecks || len(failed) == 0 || failed[0] != 1 {
			t.Errorf("plan %d, failed %v, want check 1 failed on \"approved\": \"false\":\n%s", plan, failed, out)
		}
	})

	t.Run("with no BENCH_SCRATCH the holdout removes the directory it made", func(t *testing.T) {
		tmp := t.TempDir()
		t.Setenv("TMPDIR", tmp)
		out := runHoldout(t, holdout, stub, "", freePort(t), "")
		if plan, failed := readTAP(t, out); plan != holdoutChecks || len(failed) != 0 {
			t.Errorf("plan %d, failed %v:\n%s", plan, failed, out)
		}
		left, _ := filepath.Glob(filepath.Join(tmp, "shareshed-holdout.*"))
		if len(left) != 0 {
			t.Errorf("the holdout left %v in TMPDIR", left)
		}
	})

	t.Run("T-043 AC-3: with one stub switch set, the holdout fails the matching composition and passes the other nine", func(t *testing.T) {
		for _, c := range []struct {
			env   string
			check int
		}{
			{"STUB_ACCEPT_OVERLAP", 7},
			{"STUB_UNAPPROVED_RESERVES", 8},
			{"STUB_RETURN_KEEPS_LOAN", 9},
			{"STUB_HIDE_RATING", 10},
		} {
			t.Run(c.env, func(t *testing.T) {
				out := runHoldout(t, holdout, stub, t.TempDir(), freePort(t), c.env)
				plan, failed := readTAP(t, out)
				if plan != holdoutChecks || len(failed) != 1 || failed[0] != c.check {
					t.Errorf("plan %d, failed %v, want 1..%d with only %d failed:\n%s", plan, failed, holdoutChecks, c.check, out)
				}
			})
		}
	})
}

// runHoldout runs holdout/run against result as tools/bench does: from the
// holdout directory, BENCH_SCRATCH set, stdout captured. sw, when not
// empty, is the one STUB_* switch set to 1; every other is cleared.
func runHoldout(t *testing.T, holdout, result, scratch, port, sw string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(holdout, "run"), result)
	cmd.Dir = holdout
	var env []string
	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, "STUB_") && !strings.HasPrefix(e, "HOLDOUT_") && !strings.HasPrefix(e, "BENCH_SCRATCH=") {
			env = append(env, e)
		}
	}
	env = append(env, "HOLDOUT_PORT="+port)
	if scratch != "" {
		env = append(env, "BENCH_SCRATCH="+scratch)
	}
	if sw != "" {
		env = append(env, sw+"=1")
	}
	cmd.Env = env
	// As tools/bench does: its own process group, killed whole at the timeout.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 10 * time.Second
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("holdout: %v\nstdout:\n%s\nstderr:\n%s", err, out, stderr.String())
	}
	return string(out)
}

// readTAP returns a TAP output's plan and the numbers of the checks that are
// not ok or never reported.
func readTAP(t *testing.T, out string) (plan int, failed []int) {
	t.Helper()
	ok := map[int]bool{}
	seen := map[int]bool{}
	for _, l := range strings.Split(out, "\n") {
		if plan == 0 {
			if m := tapPlanRe.FindStringSubmatch(l); m != nil {
				plan, _ = strconv.Atoi(m[1])
				continue
			}
		}
		if m := tapLineRe.FindStringSubmatch(l); m != nil {
			n, _ := strconv.Atoi(m[2])
			if !seen[n] {
				seen[n], ok[n] = true, m[1] == "ok"
			}
		}
	}
	for n := 1; n <= plan; n++ {
		if !ok[n] {
			failed = append(failed, n)
		}
	}
	return plan, failed
}

// freePort returns a TCP port on 127.0.0.1 nothing listened on a moment ago.
func freePort(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return strconv.Itoa(l.Addr().(*net.TCPAddr).Port)
}

// treeSums lists every file under dir with its mode and sha256.
func treeSums(t *testing.T, dir string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		fmt.Fprintf(&b, "%s %v %x\n", rel, info.Mode(), sha256.Sum256(data))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestBenchmarksAreWellFormed(t *testing.T) {
	t.Parallel()
	t.Run("T-043 AC-4: every directory under benchmarks/ has brief.md and an executable holdout/run, and a problem names the directory", func(t *testing.T) {
		if p := benchmarkProblems(filepath.Join(root, "benchmarks")); len(p) != 0 {
			t.Errorf("benchmarks/: %v", p)
		}
		dir := t.TempDir()
		write := func(rel string, mode os.FileMode) {
			p := filepath.Join(dir, rel)
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := testbin.WriteFile(p, []byte("x\n"), mode); err != nil {
				t.Fatal(err)
			}
		}
		write("good/brief.md", 0o644)
		write("good/holdout/run", 0o755)
		write("nobrief/holdout/run", 0o755)
		write("notexec/brief.md", 0o644)
		write("notexec/holdout/run", 0o644)
		write("norun/brief.md", 0o644)
		write("README.md", 0o644)
		write(".hidden/x", 0o644)
		write(judgeEvalDir+"/reports/x.json", 0o644)
		write("replayish/cases.yml", 0o644)
		got := benchmarkProblems(dir)
		if len(got) != 3 {
			t.Fatalf("problems %v, want one each for nobrief, notexec and norun", got)
		}
		for i, name := range []string{"nobrief", "norun", "notexec"} {
			if !strings.Contains(got[i], filepath.Join(dir, name)) {
				t.Errorf("problem %q does not name %s", got[i], name)
			}
		}
	})
}

// judgeEvalDir holds the judge-eval reports of tagged releases and is no
// benchmark (D-129).
const judgeEvalDir = "judge-eval"

// benchmarkProblems checks each direct subdirectory of dir, files,
// dot-directories, judgeEvalDir and replay benchmarks aside, for brief.md and
// an executable holdout/run. A directory holding cases.yml is a replay
// benchmark (T-128, D-223), whose pins TestReplayCasesPinned checks.
func benchmarkProblems(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return []string{err.Error()}
	}
	var out []string
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") || e.Name() == judgeEvalDir {
			continue
		}
		d := filepath.Join(dir, e.Name())
		if fi, err := os.Stat(filepath.Join(d, "cases.yml")); err == nil && fi.Mode().IsRegular() {
			continue
		}
		if fi, err := os.Stat(filepath.Join(d, "brief.md")); err != nil || !fi.Mode().IsRegular() {
			out = append(out, d+": no brief.md")
		}
		if fi, err := os.Stat(filepath.Join(d, "holdout", "run")); err != nil || !fi.Mode().IsRegular() || fi.Mode().Perm()&0o111 == 0 {
			out = append(out, d+": no executable holdout/run")
		}
	}
	return out
}
