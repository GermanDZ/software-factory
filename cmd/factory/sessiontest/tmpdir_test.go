package sessiontest

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// settingsEnv runs factory step T-1 on a fresh repository with a fake claude
// under env's extra entries, the runner's own TMPDIR left out unless one of
// them sets it, and returns the env block of the --settings the session was
// given, or nil with seen false when it was given none (BUG-050).
// runnerSettingsVars are the only variables the runner's --settings may
// carry (D-240): a block that grows past them fails here and in T-125 AC-2.
var runnerSettingsVars = []string{"TMPDIR", "GOTMPDIR", "GOCACHE", "GOMODCACHE", "STATICCHECK_CACHE", "TEST_P", "TEST_PARALLEL"}

func settingsEnv(t *testing.T, extra ...string) (block map[string]string, seen bool) {
	t.Helper()
	repo := plugRepo(t)
	bin := plugBuild(t)
	fake, argsFile := plugFake(t)
	var env []string
	for _, kv := range plugEnv(t.TempDir(), fake, "FACTORY_PLUGIN_DIR="+plugPlugin(t, t.TempDir())) {
		k, _, _ := strings.Cut(kv, "=")
		switch k {
		case "TMPDIR", "GOCACHE", "GOMODCACHE", "GOTMPDIR", "STATICCHECK_CACHE", "TEST_P", "TEST_PARALLEL":
			continue
		}
		env = append(env, kv)
	}
	env = append(env, extra...)
	if _, stderr, err := plugRun(t, bin, env, "--repo", repo, "--offline", "step", "T-1"); err != nil {
		t.Fatalf("step: %v\n%s", err, stderr)
	}
	args := plugArgs(t, argsFile)
	if args == nil {
		t.Fatal("claude never ran")
	}
	vals, seen := flagArgs(args, "--settings")
	if !seen {
		return nil, false
	}
	if len(vals) != 1 {
		t.Fatalf("--settings given %d times (%q), want once", len(vals), vals)
	}
	var s map[string]json.RawMessage
	if err := json.Unmarshal([]byte(vals[0]), &s); err != nil {
		t.Fatalf("--settings %q is not a JSON object: %v", vals[0], err)
	}
	for k := range s {
		if k != "env" {
			t.Errorf("--settings %q holds %q: the runner's settings hold only env", vals[0], k)
		}
	}
	if err := json.Unmarshal(s["env"], &block); err != nil {
		t.Fatalf("--settings %q: env is not a map of strings: %v", vals[0], err)
	}
	for k := range block {
		if !slices.Contains(runnerSettingsVars, k) {
			t.Errorf("--settings env names %s, not one of the runner's %v", k, runnerSettingsVars)
		}
	}
	return block, true
}

func TestSessionTmpdir(t *testing.T) {
	t.Parallel()

	t.Run("BUG-050 AC-1: factory step under TMPDIR=<dir> gives the session --settings whose env holds TMPDIR=<dir>", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		cache := t.TempDir()
		static := t.TempDir()
		block, seen := settingsEnv(t, "TMPDIR="+dir, "GOCACHE="+cache, "STATICCHECK_CACHE="+static, "GH_TOKEN=secret-token", "GITHUB_TOKEN=secret-token", "TEST_P=3")
		if !seen {
			t.Fatal("the session was given no --settings")
		}
		// The session's own TMPDIR, under the operator's (BUG-049, D-241 §5).
		if !strings.HasPrefix(block["TMPDIR"], dir+string(filepath.Separator)) {
			t.Errorf("--settings env TMPDIR %q, want a directory under %q; env %v", block["TMPDIR"], dir, block)
		}
		if block["GOCACHE"] != cache {
			t.Errorf("--settings env GOCACHE %q, want %q", block["GOCACHE"], cache)
		}
		if block["STATICCHECK_CACHE"] != static {
			t.Errorf("--settings env STATICCHECK_CACHE %q, want %q", block["STATICCHECK_CACHE"], static)
		}
		if block["TEST_P"] != "3" {
			t.Errorf("--settings env TEST_P %q, want the operator's 3", block["TEST_P"])
		}
		if _, ok := block["GOMODCACHE"]; ok {
			t.Errorf("--settings env names GOMODCACHE, which the runner's environment does not hold: %v", block)
		}
		for k, v := range block {
			if strings.Contains(v, "secret-token") || k == "GH_TOKEN" || k == "GITHUB_TOKEN" {
				t.Errorf("--settings env carries a credential: %s=%s", k, v)
			}
		}
	})

	t.Run("BUG-050 AC-2: with the runner's environment holding no TMPDIR, the session gets no TMPDIR setting and starts as today", func(t *testing.T) {
		t.Parallel()
		block, seen := settingsEnv(t)
		if seen {
			t.Errorf("--settings given with nothing to carry: env %v", block)
		}
		if _, ok := block["TMPDIR"]; ok {
			t.Errorf("--settings env names TMPDIR %q with none in the runner's environment", block["TMPDIR"])
		}
	})
}
