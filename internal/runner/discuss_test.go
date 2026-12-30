package runner

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/GermanDZ/software-factory/internal/brief"
	"github.com/GermanDZ/software-factory/internal/state"
	"github.com/GermanDZ/software-factory/internal/tools"
)

func TestReplyLeavesALiveRunsWorktree(t *testing.T) {
	t.Parallel()
	t.Run("T-149 AC-2: a run that takes the reply while another's step reads the discussion keeps its worktree, and the other starts nothing", func(t *testing.T) {
		r, root, out := soleBug(t)
		pid, _ := liveProcess(t)
		engine := r.Engine
		var theirs string
		r.Engine = func() (*state.Engine, error) {
			e, err := engine()
			if err != nil {
				return nil, err
			}
			e.Adapter.Forge, e.Adapter.Discussions = "github", true
			e.LookupDiscussions = func() ([]state.Issue, error) {
				if theirs == "" { // the other run starts its session now
					theirs = filepath.Join(tools.DiscussPath(r.Root, e.Adapter, "BUG-1"), "theirs")
					if err := os.MkdirAll(filepath.Dir(theirs), 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(theirs, nil, 0o644); err != nil {
						t.Fatal(err)
					}
					holdIn(t, r, "BUG-1", pid)
				}
				return []state.Issue{{Number: 12, Comments: []state.IssueComment{{ID: 1, Body: state.CoveredMarker("BUG-1") + "\nwhy?"}}}}, nil
			}
			return e, nil
		}
		_, err := r.Step("BUG-1", brief.Discuss)
		var held *HeldError
		if !errors.As(err, &held) || sessions(root) != 0 {
			t.Errorf("the step returned %v after %d sessions, want it held\n%s", err, sessions(root), out)
		}
		if _, err := os.Stat(theirs); err != nil {
			t.Errorf("the other run's worktree is gone: %v", err)
		}
	})
}
