package tools

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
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
//
// Tree is the tree at SHA, Host is uname -srm (or unknown), Log the name
// of the full output beside gate.md, LogSHA256 the hex sha256 of its bytes,
// and Signed whether the record's own commit carries a signature (yes or
// no), so a reader can check the record from the branch (D-022).
type GateRecord struct {
	Tool      string `yaml:"tool"`
	Command   string `yaml:"command"`
	SHA       string `yaml:"sha"`
	Result    string `yaml:"result"`
	Exit      int    `yaml:"exit"`
	Tree      string `yaml:"tree"`
	Host      string `yaml:"host"`
	Log       string `yaml:"log"`
	LogSHA256 string `yaml:"log_sha256"`
	Signed    string `yaml:"signed"`
}

// gateLog is the full output's name, beside gate.md.
const gateLog = "gate.log"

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
	out, err = git(wt, "rev-parse", sha+"^{tree}")
	if err != nil {
		return err
	}
	tree := strings.TrimSpace(string(out))

	var buf lockedBuffer
	cmd := exec.Command("/bin/sh", "-c", command)
	cmd.Dir = wt
	cmd.Env = childEnv(env)
	cmd.Stdout = io.MultiWriter(env.Stdout, &buf)
	cmd.Stderr = io.MultiWriter(env.Stderr, &buf)
	rec := GateRecord{Tool: "gate", Command: command, SHA: sha, Result: "pass", Tree: tree, Host: hostName(), Log: gateLog}
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		if !errors.As(err, &ee) {
			return fmt.Errorf("running the gate %q: %w", command, err)
		}
		rec.Result, rec.Exit = "fail", ee.ExitCode()
	}
	output := buf.String()
	sum := sha256.Sum256([]byte(output))
	rec.LogSHA256 = hex.EncodeToString(sum[:])
	// Whether the commit will be signed is predicted from commit.gpgsign
	// and then read from the commit itself; when they differ, gate.md is
	// corrected by amending that commit alone.
	rec.Signed = yesNo(gitBool(wt, "commit.gpgsign"))
	body, err := gateFile(rec, output)
	if err != nil {
		return err
	}
	dir := path.Join(a.ItemsDir, id)
	rel := path.Join(dir, "gate.md")
	files := []fileBody{{rel, body}, {path.Join(dir, gateLog), []byte(output)}}
	if _, err := commitFiles(wt, files, fmt.Sprintf("chore(%s): gate %s at %s", id, rec.Result, sha[:7])); err != nil {
		return fmt.Errorf("the gate %s at %s, but its record could not be committed, so nothing was recorded: %w", rec.Result, sha[:7], err)
	}
	signed, err := signedCommit(wt, "HEAD")
	if err != nil {
		return err
	}
	if s := yesNo(signed); s != rec.Signed {
		rec.Signed = s
		if body, err = gateFile(rec, output); err != nil {
			return err
		}
		if err := writeFile(wt, rel, body); err != nil {
			return err
		}
		if _, err := git(wt, "add", "--", rel); err != nil {
			return err
		}
		if _, err := git(wt, "commit", "--quiet", "--amend", "--no-edit", "--", rel); err != nil {
			return err
		}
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
	fmt.Fprintf(&b, "---\n%s---\n\n# Gate: %s\n\n`%s` at %s, exit %d. The full output is %s, sha256 %s. The last %d lines of it:\n\n%s\n%s\n%s\n",
		fm, rec.Result, rec.Command, rec.SHA, rec.Exit, rec.Log, rec.LogSHA256, len(lines), fence, tail, fence)
	return b.Bytes(), nil
}

// hostName is uname -srm, the kernel and the machine (not the host's
// name), or unknown when it cannot run.
func hostName() string {
	out, err := exec.Command("uname", "-srm").Output()
	if h := strings.TrimSpace(string(out)); err == nil && h != "" {
		return h
	}
	return "unknown"
}

// gitBool is git config --bool key in dir; unset or unreadable is false.
func gitBool(dir, key string) bool {
	out, err := git(dir, "config", "--bool", key)
	return err == nil && strings.TrimSpace(string(out)) == "true"
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

// writeFile writes body to rel below dir, never through a symlink.
func writeFile(dir, rel string, body []byte) error {
	if err := noSymlinkBelow(dir, rel); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, filepath.FromSlash(rel)), body, 0o644)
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
