package tools

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path"
	"strings"
	"sync"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"gopkg.in/yaml.v3"
)

// gate is the built-in gate <ID> (D-007 §1, D-021 §2): in the item's own
// worktree it fetches the base's remote, merges the base, runs the
// adapter's gate command and commits what it saw to <items_dir>/<ID>/gate.md.
// It reports; it never decides: it exits 1 when the command failed, with
// the record committed, and pushes nothing.
type gate struct{}

func (gate) Name() string   { return "gate" }
func (gate) Source() Source { return BuiltIn }

// gateTail is how many of the command's last output lines the record keeps.
const gateTail = 30

// GateRecord is gate.md's frontmatter. Sha is the head the command ran
// at: the base's merge, before the record's own commit.
type GateRecord struct {
	Tool    string `yaml:"tool"`
	Command string `yaml:"command"`
	SHA     string `yaml:"sha"`
	Result  string `yaml:"result"`
	Exit    int    `yaml:"exit"`
}

func (gate) Run(env Env) error {
	id, a := env.Vars.ID, env.Engine.Adapter
	wt, err := itemWorktree(env)
	if err != nil {
		return err
	}
	if err := dirtyTracked(wt); err != nil {
		return err
	}
	command := strings.TrimSpace(a.Commands["gate"])
	if command == "" {
		return fmt.Errorf("the adapter has no gate command (commands.gate); nothing ran")
	}
	remote := remoteOf(a.Base)
	if remote == "" {
		return fmt.Errorf("the base %q is not a remote-tracking branch; gate fetches its remote", a.Base)
	}
	if _, err := git(wt, "fetch", "--quiet", remote); err != nil {
		return err
	}
	if _, err := git(wt, "merge", "--quiet", "--no-edit", a.Base); err != nil {
		out, _ := git(wt, "diff", "--name-only", "--diff-filter=U")
		conflicts := strings.Fields(string(out))
		if _, aerr := git(wt, "merge", "--abort"); aerr != nil && len(conflicts) > 0 {
			return fmt.Errorf("merging %s conflicts in %s, and the merge could not be aborted: %w", adapter.Short(a.Base), strings.Join(conflicts, ", "), aerr)
		}
		if len(conflicts) > 0 {
			return fmt.Errorf("merging %s into %s conflicts in %s; the merge was aborted and nothing was recorded: merge by hand, commit, and run factory gate %s again", adapter.Short(a.Base), env.Vars.Branch, strings.Join(conflicts, ", "), id)
		}
		return err
	}
	out, err := git(wt, "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	sha := strings.TrimSpace(string(out))

	var buf lockedBuffer
	cmd := exec.Command("/bin/sh", "-c", command)
	cmd.Dir = wt
	cmd.Env = childEnv(env)
	cmd.Stdout = io.MultiWriter(env.Stdout, &buf)
	cmd.Stderr = io.MultiWriter(env.Stderr, &buf)
	rec := GateRecord{Tool: "gate", Command: command, SHA: sha, Result: "pass"}
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			return fmt.Errorf("running the gate %q: %w", command, err)
		}
		rec.Result, rec.Exit = "fail", ee.ExitCode()
	}
	body, err := gateFile(rec, buf.String())
	if err != nil {
		return err
	}
	rel := path.Join(a.ItemsDir, id, "gate.md")
	if _, err := commitFile(wt, rel, body, fmt.Sprintf("chore(%s): gate %s at %s", id, rec.Result, sha[:7])); err != nil {
		return err
	}
	fmt.Fprintf(env.Stdout, "gate: %s at %s (%s), recorded in %s; not pushed\n", rec.Result, sha[:7], command, rel)
	if rec.Result != "pass" {
		return fmt.Errorf("the gate %q failed with exit %d at %s; recorded in %s", command, rec.Exit, sha[:7], rel)
	}
	return nil
}

// gateFile is gate.md: the record's frontmatter, then the last gateTail
// lines of output in a fence longer than any backtick run they hold.
func gateFile(rec GateRecord, output string) ([]byte, error) {
	fm, err := yaml.Marshal(rec)
	if err != nil {
		return nil, err
	}
	var lines []string
	if trimmed := strings.TrimRight(output, "\n"); trimmed != "" {
		lines = strings.Split(trimmed, "\n")
	}
	if len(lines) > gateTail {
		lines = lines[len(lines)-gateTail:]
	}
	tail := strings.Join(lines, "\n")
	fence := "```"
	for strings.Contains(tail, fence) {
		fence += "`"
	}
	var b bytes.Buffer
	fmt.Fprintf(&b, "---\n%s---\n\n# Gate: %s\n\n`%s` at %s, exit %d. The last %d lines of its output:\n\n%s\n%s\n%s\n",
		fm, rec.Result, rec.Command, rec.SHA, rec.Exit, len(lines), fence, tail, fence)
	return b.Bytes(), nil
}

// lockedBuffer is a buffer two writers (a command's stdout and stderr) can
// share.
type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}
