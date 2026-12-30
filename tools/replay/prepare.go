package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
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
// parent as main and the tags that parent had (baseTags), pushed from the
// source with no hooks, so it holds no later commit and no held-out file; its
// clone <dir>/repo; and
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
	tags, err := baseTags(src, parent)
	if err != nil {
		return p, err
	}
	// --no-tags alone leaves the operator's push.followTags on.
	push := []string{"-C", src, "-c", "core.hooksPath=/dev/null", "push", "-q", "--no-tags", "--no-follow-tags", p.origin, parent + ":refs/heads/main"}
	for _, args := range [][]string{
		{"init", "-q", "--bare", "-b", "main", p.origin},
		append(push, tags...),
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

// baseTags are the refspecs of the tags src had at base: those on base or an
// ancestor of it, an annotated one only when it was made no later than base,
// since its message may speak of what came after. A lightweight tag has no
// date, so its commit decides alone (BUG-057).
func baseTags(src, base string) ([]string, error) {
	made, err := replaycase.Git(src, "show", "-s", "--no-show-signature", "--format=%ct", base)
	if err != nil {
		return nil, err
	}
	until, err := strconv.ParseInt(made, 10, 64)
	if err != nil {
		return nil, err
	}
	out, err := replaycase.Git(src, "for-each-ref", "--merged="+base, "--format=%(refname) %(objecttype) %(taggerdate:unix)", "refs/tags")
	if err != nil {
		return nil, err
	}
	var specs []string
	for _, l := range strings.Split(out, "\n") {
		f := strings.Fields(l)
		if len(f) < 2 {
			continue
		}
		if f[1] == "tag" {
			// One that names no tagger has no date to read: left out.
			if len(f) < 3 {
				continue
			}
			if at, err := strconv.ParseInt(f[2], 10, 64); err != nil || at > until {
				continue
			}
		}
		specs = append(specs, f[0]+":"+f[0])
	}
	return specs, nil
}
