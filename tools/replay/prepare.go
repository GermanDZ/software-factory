package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/GermanDZ/software-factory/internal/environ"
	"github.com/GermanDZ/software-factory/tools/judgeeval/evalcase"
	"github.com/GermanDZ/software-factory/tools/replay/replaycase"
)

// prepared is a case's repository: its bare origin, the clone and the
// adapter every factory command of the case reads, but a joined step, which
// reads joined ("" unless the arm joins).
type prepared struct{ origin, repo, config, joined string }

// prepare makes <dir>/origin.git, bare, holding only the merge's first
// parent as main (pushed from the source with no tags and no hooks, so it
// holds no later commit and no held-out file), its clone <dir>/repo, and
// <dir>/factory.yml: the parent's adapter with forge: none and merge: self,
// and a model arm's model (decision §2). For an arm that joins it also writes
// the joined step's adapter, <dir>/factory-joined.yml (evalcase.JoinConfig).
func prepare(env []string, src string, c replaycase.Case, a *evalcase.Arm, dir string) (prepared, error) {
	p := prepared{origin: filepath.Join(dir, "origin.git"), repo: filepath.Join(dir, "repo")}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return p, err
	}
	parent, err := replaycase.Git(src, "rev-parse", c.Merge+"^1")
	if err != nil {
		return p, err
	}
	for _, args := range [][]string{
		{"init", "-q", "--bare", "-b", "main", p.origin},
		{"-C", src, "-c", "core.hooksPath=/dev/null", "push", "-q", "--no-tags", p.origin, parent + ":refs/heads/main"},
		{"clone", "-q", p.origin, p.repo},
	} {
		if out, err := environ.Command(env, "git", args...).CombinedOutput(); err != nil {
			return p, fmt.Errorf("git %s: %v\n%s", strings.Join(args, " "), err, out)
		}
	}
	// Sessions commit as whoever the operator's git says; with none set,
	// as the replay.
	for k, v := range map[string]string{"user.name": "replay", "user.email": "replay@localhost"} {
		if b, _ := environ.Command(env, "git", "-C", p.repo, "config", k).Output(); len(strings.TrimSpace(string(b))) == 0 {
			if out, err := environ.Command(env, "git", "-C", p.repo, "config", k, v).CombinedOutput(); err != nil {
				return p, fmt.Errorf("git config %s: %v\n%s", k, err, out)
			}
		}
	}
	p.config, err = evalcase.WriteConfig(p.repo, dir, a, map[string]any{"forge": "none", "merge": "self"})
	if err == nil && a != nil && a.IsJoin() {
		p.joined, err = evalcase.JoinConfig(p.config)
	}
	return p, err
}
