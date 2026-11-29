package main

import (
	"bytes"
	"crypto/sha1"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/GermanDZ/software-factory/internal/environ"
	"github.com/GermanDZ/software-factory/internal/items"
	"github.com/GermanDZ/software-factory/tools/judgeeval/evalcase"
)

// graderPrompt is the grading session's prompt (D-113 §3): not a step, so
// it has no skill and no node in the graph.
//
//go:embed grade.md
var graderPrompt string

// graderHash is the prompt's git blob id, 12 hex digits, as a step's
// step_hash is, so a change to the grader shows beside the judge's.
func graderHash() string { return blobID(graderPrompt) }

// blobID is s's git blob id, 12 hex digits.
func blobID(s string) string {
	h := sha1.New()
	fmt.Fprintf(h, "blob %d\x00", len(s))
	io.WriteString(h, s)
	return hex.EncodeToString(h.Sum(nil))[:12]
}

// grade asks whether any finding names the case's answer key and copies the
// grader's file to <dir>/grade.md, beside the case's other outputs (AC-4).
// With no findings it starts no session: the tool writes named: no itself.
// left caps the session's spend; negative is no cap. It returns yes or no
// and what the session cost.
func grade(env []string, c evalcase.Case, dir string, findings []string, left float64, stderr io.Writer) (string, float64, error) {
	dst := filepath.Join(dir, "grade.md")
	if len(findings) == 0 {
		return "no", 0, os.WriteFile(dst, []byte("---\nnamed: no\n---\nThe verdict has no findings; no grading session ran.\n"), 0o644)
	}
	gdir := filepath.Join(dir, "grade")
	if err := os.MkdirAll(gdir, 0o755); err != nil {
		return "", 0, err
	}
	var fb strings.Builder
	for _, f := range findings {
		fmt.Fprintf(&fb, "- %s\n", f)
	}
	if err := os.WriteFile(filepath.Join(gdir, "findings.md"), []byte(fb.String()), 0o644); err != nil {
		return "", 0, err
	}
	args := []string{"-p", "--output-format", "json", "--model", "opus", "--effort", "medium", "--permission-mode", "acceptEdits"}
	if left > 0 {
		args = append(args, "--max-budget-usd", strconv.FormatFloat(left, 'f', 2, 64))
	}
	cmd := environ.Command(env, "claude", args...)
	cmd.Dir = gdir
	cmd.Stdin = strings.NewReader(strings.Replace(graderPrompt, "{{ANSWER_KEY}}", c.AnswerKey, 1))
	cmd.Stderr = stderr
	out, runErr := cmd.Output()
	var res struct {
		Cost float64 `json:"total_cost_usd"`
	}
	_ = json.Unmarshal(bytes.TrimSpace(out), &res)
	b, err := os.ReadFile(filepath.Join(gdir, "grade.md"))
	if err != nil {
		if runErr != nil {
			return "", res.Cost, fmt.Errorf("claude: %v; no grade.md", runErr)
		}
		return "", res.Cost, fmt.Errorf("the grader left no grade.md")
	}
	var g struct {
		Named string `yaml:"named"`
	}
	if _, err := items.Frontmatter(b, &g); err != nil {
		return "", res.Cost, fmt.Errorf("grade.md: %v", err)
	}
	if g.Named != "yes" && g.Named != "no" {
		return "", res.Cost, fmt.Errorf("grade.md: named %q is neither yes nor no", g.Named)
	}
	return g.Named, res.Cost, os.WriteFile(dst, b, 0o644)
}
