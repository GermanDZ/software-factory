package factorytest

import (
	"path/filepath"
	"testing"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

const OwnerBase = "forge: none\ndecisions: docs/decisions\ntest_globs: [\"*_test.go\"]\nsession: {retries: 1}\nread_first: {all: [docs/rules.md], judge-owner: [docs/rules.md]}\n"

// OwnerDecision cites an item in its Context, a decision, a file, a
// path#heading, a missing path, a heading that does not resolve, and a
// markdown link relative to the decisions directory.
const OwnerDecision = "# D-3 — Read the thing from git\n\n**Date**: 2026-11-14\n\n**status**: proposed\n\n**Accepted by**: nobody yet.\n\n**Context**: T-1 found it (`docs/guide.md`).\n\n**Decision**:\n\n1. As D-2 says, see `docs/guide.md#the-part`, `docs/missing.md`, `docs/other.md#no-such-heading` and [the notes](../notes.md#notes).\n2. T-9 is not where it came from.\n"

// OwnerRepo is a clone of a bare origin whose main holds a proposed D-3,
// an accepted D-2, an item T-1 with a plan, T-9, and the files D-3 cites.
func OwnerRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	up, dir := filepath.Join(root, "o.git"), filepath.Join(root, "repo")
	gitfixture.Init(t, up, "--bare", "-b", "main")
	gitfixture.Clone(t, up, dir)
	files := map[string]string{
		".claude/factory.yml":         OwnerBase,
		"docs/decisions/D-2.md":       "# D-2 — Earlier\n\n**status**: accepted\n\nSee `docs/rules.md`.\n",
		"docs/decisions/D-3.md":       OwnerDecision,
		"docs/work-items/T-1.md":      "---\nid: T-1\ntitle: one\nstatus: done\nkind: feature\npriority: high\nacceptance: [\"AC-1 x\"]\n---\n",
		"docs/work-items/T-1/plan.md": "# plan\n",
		"docs/work-items/T-9.md":      "---\nid: T-9\ntitle: nine\nstatus: done\nkind: feature\npriority: high\nacceptance: [\"AC-1 x\"]\n---\n",
		"docs/guide.md":               "# Guide\n\n## The part\n\ntext\n",
		"docs/other.md":               "# Other\n",
		"docs/notes.md":               "# Notes\n\nn\n",
		"docs/rules.md":               "# Rules\n",
	}
	for p, b := range files {
		PlugWrite(t, filepath.Join(dir, p), b)
	}
	PlugGit(t, dir, "add", "-A")
	PlugGit(t, dir, "commit", "-qm", "init")
	PlugGit(t, dir, "push", "-q", "origin", "main")
	return dir
}
