package runner

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/testbin"
)

// modelsLog is every entry of r's run log.
func modelsLog(t *testing.T, r *Runner) []Entry {
	t.Helper()
	p, err := r.LogPath()
	if err != nil {
		t.Fatal(err)
	}
	b, err := readEndedFile(p)
	if err != nil {
		t.Fatal(err)
	}
	var out []Entry
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		var e Entry
		if err := json.Unmarshal([]byte(l), &e); err != nil {
			t.Fatalf("%v: %s", err, l)
		}
		if !strings.Contains(l, `"effort":"`) {
			t.Errorf("line has no effort: %s", l)
		}
		out = append(out, e)
	}
	return out
}

// modelsRunner is a runner on a fresh bugRepo with fake as its claude and
// models as its adapter's override.
func modelsRunner(t *testing.T, fake string, models map[string]adapter.ModelOverride) *Runner {
	t.Helper()
	root, dir := bugRepo(t)
	bin := filepath.Join(root, "claude")
	if err := testbin.WriteFile(bin, []byte(fake), 0o755); err != nil {
		t.Fatal(err)
	}
	a := &adapter.Adapter{TestGlobs: []string{"*_test.go"}, Forge: "none", Merge: "self", Models: models, Judges: []string{"questions", "tests"}} // not about the spec judge: a ready bug goes to sf-build
	a.Defaults()
	return &Runner{Root: dir, Claude: bin, Engine: func() (*state.Engine, error) {
		c := *a
		return state.New(dir, &c, nil)
	}}
}

func TestTheLogRecordsModelAndEffort(t *testing.T) {
	t.Parallel()
	t.Run("T-010 AC-3: every run log entry records the model and the effort the session ran with", func(t *testing.T) {
		for _, c := range []struct {
			name          string
			models        map[string]adapter.ModelOverride
			model, effort string
		}{
			{"overridden by the adapter", map[string]adapter.ModelOverride{"build": {Model: "sonnet", Effort: "low"}}, "sonnet", "low"},
			{"the step's own", nil, "opus", "medium"},
		} {
			t.Run("step, "+c.name, func(t *testing.T) {
				r := modelsRunner(t, fakeClaude, c.models)
				if _, err := r.Step("BUG-1", ""); err != nil {
					t.Fatal(err)
				}
				log := modelsLog(t, r)
				if len(log) != 2 {
					t.Fatalf("%d entries, want two attempts", len(log))
				}
				for _, e := range log {
					if e.Step != "build" || e.Model != c.model || e.Effort != c.effort {
						t.Errorf("attempt %d: step %q model %q effort %q, want build %q %q", e.Attempt, e.Step, e.Model, e.Effort, c.model, c.effort)
					}
				}
			})
		}
		t.Run("file, overridden by the adapter", func(t *testing.T) {
			r := modelsRunner(t, fakeFile, map[string]adapter.ModelOverride{"item": {Model: "haiku", Effort: "low"}})
			r.Env = append(r.Env, "FAKE_MODE=branch")
			if _, err := r.File("tea shops want a loyalty card"); err != nil {
				t.Fatal(err)
			}
			log := modelsLog(t, r)
			if len(log) != 1 || log[0].Step != "item" || log[0].Model != "haiku" || log[0].Effort != "low" {
				t.Errorf("log %+v, want one item entry on haiku, low", log)
			}
		})
	})
}
