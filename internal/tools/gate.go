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
	"time"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
	"gopkg.in/yaml.v3"
)

// gate is the built-in gate <ID> (D-007 §1, D-021 §2): in the item's own
// worktree it fetches the base's remote, merges the base, runs the
// adapter's gate command and commits what it saw to <items_dir>/<ID>/gate.md.
// After the gate command, pass or fail, it runs the adapter's smoke
// command when one is declared and records it beside the gate (T-018).
// It reports; it never decides: it exits 1 when the gate command failed,
// with the record committed, whatever the smoke did, and pushes nothing.
// An exit the adapter names gate_owner_exit is recorded the same way and
// exits 0: the ship's pr then opens a draft for the owner (BUG-024).
type gate struct{}

func (gate) Name() string   { return "gate" }
func (gate) Source() Source { return BuiltIn }
func (gate) Args() Args {
	return Args{Check: checkGate, Known: true, Usage: "<ID> | --base",
		Summary: "merges the base into the item's worktree, runs the adapter's gate and smoke commands and commits what they did to gate.md; --base runs the gate at the base's tip"}
}

// baseFlag is gate's argument for the base's tip instead of an item (T-025).
const baseFlag = "--base"

// checkGate takes exactly one argument: --base, which names no item, or a
// work item id, which names it.
func checkGate(args []string) (string, error) {
	if len(args) != 1 {
		return "", errors.New("gate takes one item id, or --base")
	}
	if args[0] == baseFlag {
		return "", nil
	}
	if !IDRe.MatchString(args[0]) {
		return "", fmt.Errorf("%q is not a work item id (want e.g. T-12) nor --base", args[0])
	}
	return args[0], nil
}

// gateTail is how many of the command's last output lines the record keeps.
const gateTail = 30

// GateRecord is gate.md's frontmatter. Sha is the head the command ran
// at: the base's merge, before the record's own commit.
//
// Tree is the tree at SHA, Host is uname -srm (or unknown), Log the name
// of the full output beside gate.md, LogSHA256 the hex sha256 of its bytes,
// and Signed whether the record's own commit carries a signature (yes or
// no), so a reader can check the record from the branch (D-022).
//
// The smoke_* fields are commands.smoke's run after the gate command, at
// the same head: SmokeResult is pass, fail, or none when the adapter
// declares no smoke command, in which case the others are empty (T-018).
// They are flat scalars, as every reader of the record expects.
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

	SmokeCommand   string `yaml:"smoke_command"`
	SmokeSHA       string `yaml:"smoke_sha"`
	SmokeResult    string `yaml:"smoke_result"`
	SmokeExit      int    `yaml:"smoke_exit"`
	SmokeLog       string `yaml:"smoke_log"`
	SmokeLogSHA256 string `yaml:"smoke_log_sha256"`
}

// gateLog is the full output's name, beside gate.md.
const gateLog = "gate.log"

// smokeLog is the smoke command's full output, beside gate.md.
const smokeLog = "smoke.log"

// gateWaitDelay is how long gate waits, once a command's shell has
// exited, for a child it left (a server sent to the background) to close
// the output pipe; then the pipe is closed and the command counts as
// done. It is not a timeout on the command itself (D-001).
var gateWaitDelay = 5 * time.Second

// runShell runs line with /bin/sh -c in dir, teeing its output to the
// tool's stdout and stderr, and returns the output, pass or fail and the
// exit code. It runs the branch's code, so with the locked environment
// (lockedEnv, BUG-033). A shell that cannot start is an error.
func runShell(env Env, dir, line string) (output, result string, exit int, err error) {
	vars, done, err := lockedEnv(env)
	defer done()
	if err != nil {
		return "", "", 0, err
	}
	var buf lockedBuffer
	cmd := exec.Command("/bin/sh", "-c", line)
	cmd.Dir = dir
	cmd.Env = vars
	cmd.Stdout = io.MultiWriter(env.Stdout, &buf)
	cmd.Stderr = io.MultiWriter(env.Stderr, &buf)
	cmd.WaitDelay = gateWaitDelay
	result = "pass"
	if err := cmd.Run(); err != nil {
		var ee *exec.ExitError
		switch {
		case errors.As(err, &ee):
			result, exit = "fail", ee.ExitCode()
		case errors.Is(err, exec.ErrWaitDelay):
			// The shell exited 0; a child it left held the pipe.
		default:
			return "", "", 0, err
		}
	}
	return buf.String(), result, exit, nil
}

func (gate) Run(env Env) error {
	if len(env.Args) == 1 && env.Args[0] == baseFlag {
		return gateBase(env)
	}
	id, a := env.Vars.ID, env.Engine.Adapter
	wt, err := itemWorktree(env)
	if err != nil {
		return err
	}
	if err := dirtyWorktree(wt); err != nil {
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
	if sha, ok := mergeJudgedPass(env, wt); ok {
		_, err := fmt.Fprintf(env.Stdout, "gate: the record at %s passes at %s's tip and the merge judge passed the branch; not run again\n", shortSHA(sha), adapter.Short(a.Base))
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
	// HEAD's commit and its tree from one rev-parse, read after the merge.
	out, err := git(wt, "rev-parse", "HEAD", "HEAD^{tree}")
	if err != nil {
		return err
	}
	f := strings.Fields(string(out))
	if len(f) != 2 {
		return fmt.Errorf("git rev-parse HEAD HEAD^{tree} in %s printed %q", wt, out)
	}
	sha, tree := f[0], f[1]

	rec := GateRecord{Tool: "gate", Command: command, SHA: sha, Tree: tree, Host: hostName(), Log: gateLog, SmokeResult: "none"}
	output, result, exit, err := runShell(env, wt, command)
	if err != nil {
		return fmt.Errorf("running the gate %q: %w", command, err)
	}
	rec.Result, rec.Exit, rec.LogSHA256 = result, exit, sha256Hex(output)
	var smokeOut string
	if smoke := strings.TrimSpace(a.Commands["smoke"]); smoke != "" {
		smokeOut, result, exit, err = runShell(env, wt, smoke)
		if err != nil {
			return fmt.Errorf("running the smoke %q: %w", smoke, err)
		}
		rec.SmokeCommand, rec.SmokeSHA, rec.SmokeResult, rec.SmokeExit = smoke, sha, result, exit
		rec.SmokeLog, rec.SmokeLogSHA256 = smokeLog, sha256Hex(smokeOut)
	}
	// Whether the commit will be signed is predicted from commit.gpgsign
	// and then read from the commit itself; when they differ, gate.md is
	// corrected by amending that commit alone.
	rec.Signed = yesNo(gitBool(wt, "commit.gpgsign"))
	body, err := gateFile(rec, output, smokeOut)
	if err != nil {
		return err
	}
	dir := path.Join(a.ItemsDir, id)
	rel := path.Join(dir, "gate.md")
	files := []fileBody{{rel, body}, {path.Join(dir, gateLog), []byte(output)}}
	msg := fmt.Sprintf("chore(%s): gate %s at %s", id, rec.Result, sha[:7])
	if rec.SmokeLog != "" {
		files = append(files, fileBody{path.Join(dir, smokeLog), []byte(smokeOut)})
		msg += ", smoke " + rec.SmokeResult
	}
	if _, err := commitFiles(wt, files, msg); err != nil {
		return fmt.Errorf("the gate %s at %s, but its record could not be committed, so nothing was recorded: %w", rec.Result, sha[:7], err)
	}
	signed, err := signedCommit(wt, "HEAD")
	if err != nil {
		return err
	}
	if s := yesNo(signed); s != rec.Signed {
		rec.Signed = s
		if body, err = gateFile(rec, output, smokeOut); err != nil {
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
	smokeSaid := rec.SmokeResult
	if rec.SmokeCommand != "" {
		smokeSaid += " (" + rec.SmokeCommand + ")"
	}
	fmt.Fprintf(env.Stdout, "gate: %s at %s (%s); smoke: %s, recorded in %s; not pushed\n", rec.Result, sha[:7], command, smokeSaid, rel)
	if OwnerReads(a, rec) {
		// The repository's exit for "the owner reads it" (BUG-024): a
		// hand-off, not a failure, so pr opens its draft.
		fmt.Fprintf(env.Stdout, "gate: exit %d is gate_owner_exit: the owner reads the check files the branch changes; pr opens a draft the factory does not merge\n", rec.Exit)
		return nil
	}
	if rec.Result != "pass" {
		return fmt.Errorf("the gate %q failed with exit %d at %s; recorded in %s", command, rec.Exit, sha[:7], rel)
	}
	return nil
}

// OwnerReads: rec is a run of the adapter's gate command that exited its
// gate_owner_exit (state.OwnerExit, BUG-024).
func OwnerReads(a *adapter.Adapter, rec GateRecord) bool {
	return state.OwnerExit(a, rec.Tool, rec.Command, rec.Result, rec.Exit)
}

// gateFile is gate.md: the record's frontmatter, the last gateTail lines
// of the gate's output, then a ## Smoke section with the smoke's last
// gateTail lines, or the sentence that none is declared. Each tail is in
// a fence longer than any backtick run it holds.
func gateFile(rec GateRecord, output, smokeOut string) ([]byte, error) {
	fm, err := yaml.Marshal(rec)
	if err != nil {
		return nil, err
	}
	n, block := tailBlock(output)
	var b bytes.Buffer
	fmt.Fprintf(&b, "---\n%s---\n\n# Gate: %s\n\n`%s` at %s, exit %d. The full output is %s, sha256 %s. The last %d lines of it:\n\n%s\n",
		fm, rec.Result, rec.Command, rec.SHA, rec.Exit, rec.Log, rec.LogSHA256, n, block)
	b.WriteString("\n## Smoke\n\n")
	if rec.SmokeCommand == "" {
		b.WriteString("No smoke command is declared (commands.smoke).\n")
		return b.Bytes(), nil
	}
	n, block = tailBlock(smokeOut)
	fmt.Fprintf(&b, "`%s` at %s: %s (exit %d). The full output is %s, sha256 %s. The last %d lines of it:\n\n%s\n",
		rec.SmokeCommand, rec.SmokeSHA, rec.SmokeResult, rec.SmokeExit, rec.SmokeLog, rec.SmokeLogSHA256, n, block)
	return b.Bytes(), nil
}

// tailBlock is output's last gateTail lines in a fence, and how many.
func tailBlock(output string) (int, string) {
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
	return len(lines), fence + "\n" + tail + "\n" + fence
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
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

// mergeJudgedPass: under a merge rubric, the worktree's head carries a
// current merge verdict that says merge and a gate record that is a
// current pass at a sha the base's tip (fetched) has no commit past, so
// running the gate again would test what it already tested (T-087, D-155
// §7). It returns the record's sha.
func mergeJudgedPass(env Env, wt string) (string, bool) {
	e, id := env.Engine, env.Vars.ID
	if !e.Adapter.MergeJudged() {
		return "", false
	}
	out, err := git(wt, "rev-parse", "HEAD")
	if err != nil {
		return "", false
	}
	head := strings.TrimSpace(string(out))
	if v, current, _ := e.MergeVerdict(head, id); !current || v.Verdict != state.MergeVerdictMerge {
		return "", false
	}
	rec, ok := e.Show(head, path.Join(e.Adapter.ItemsDir, id, "gate.md"))
	if !ok {
		return "", false
	}
	g, pass := GatePass(e, rec, head)
	if !pass {
		return "", false
	}
	behind, err := git(wt, "rev-list", "--count", "--end-of-options", strings.TrimSpace(g.SHA)+".."+e.Adapter.Base)
	if err != nil || strings.TrimSpace(string(behind)) != "0" {
		return "", false
	}
	return g.SHA, true
}

func shortSHA(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 7 {
		return s[:7]
	}
	return s
}
