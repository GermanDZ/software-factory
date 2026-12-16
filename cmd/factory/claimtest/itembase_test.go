package claimtest

import (
	"strings"
	"testing"
)

// itemBaseClaimItem is a feature item in group billing-export.
func itemBaseClaimItem(id string) string {
	return "---\nid: " + id + "\ntitle: \"" + id + "\"\nstatus: pending\nkind: feature\npriority: high\ngroup: billing-export\nacceptance: [\"AC-1 x\"]\n---\n\n# " + id + "\n"
}

func TestClaimItemBase(t *testing.T) {
	t.Parallel()
	t.Run("T-140 AC-1: claim makes a missing group branch from create_from and pushes it, then branches the item from the group's branch", func(t *testing.T) {
		t.Parallel()
		w, _ := claimRepo(t, "judges: [questions, tests]\nitem_base:\n  field: group\n  ref: \"origin/integration/{value}\"\n  pattern: '^[a-z0-9-]+$'\n  create_from: origin/stable\n", map[string]string{
			"T-1": itemBaseClaimItem("T-1"),
			"T-2": itemBaseClaimItem("T-2"),
		})
		// stable is main and one commit: the group's branch must start there.
		toolsGit(t, w, "switch", "-q", "-c", "stable")
		toolsWrite(t, w, "stable.txt", "stable\n", 0o644)
		toolsGit(t, w, "add", "-A")
		toolsGit(t, w, "commit", "-qm", "stable")
		toolsGit(t, w, "push", "-q", "origin", "stable")
		toolsGit(t, w, "switch", "-q", "main")
		stable := claimGit(w, "rev-parse", "stable")
		if got := claimGit(w, "ls-remote", "origin", "refs/heads/integration/billing-export"); got != "" {
			t.Fatalf("the group's branch is there before the claim: %s", got)
		}

		out, errs, err := toolsRun(bin, w, "--offline", "claim", "T-1")
		if err != nil {
			t.Fatalf("factory claim T-1: %v\n%s%s", err, out, errs)
		}
		if strings.Contains(out, "state unready") {
			t.Errorf("the claimed group item reads unready:\n%s", out)
		}
		group := strings.Fields(claimGit(w, "ls-remote", "origin", "refs/heads/integration/billing-export"))
		if len(group) == 0 || group[0] != stable {
			t.Fatalf("the remote's integration/billing-export: want %s (create_from), got %v\n%s", stable, group, out)
		}
		b1 := strings.Fields(claimGit(w, "ls-remote", "origin", "refs/heads/feat/T-1-t-1"))
		if len(b1) == 0 || claimGit(w, "rev-parse", b1[0]+"^") != stable {
			t.Errorf("T-1's branch should start at the group's branch %s: %v\n%s", stable, b1, out)
		}

		// A second item in the group, and one filed on main after the group's
		// branch was made: both start at the group's branch, which stays.
		toolsWrite(t, w, "docs/work-items/T-3.md", itemBaseClaimItem("T-3"), 0o644)
		toolsGit(t, w, "add", "-A")
		toolsGit(t, w, "commit", "-qm", "docs(T-3): file")
		toolsGit(t, w, "push", "-q", "origin", "main")
		for _, id := range []string{"T-2", "T-3"} {
			if out, errs, err := toolsRun(bin, w, "--offline", "claim", id); err != nil {
				t.Fatalf("factory claim %s: %v\n%s%s", id, err, out, errs)
			}
			b := strings.Fields(claimGit(w, "ls-remote", "origin", "refs/heads/feat/"+id+"-"+strings.ToLower(id)))
			if len(b) == 0 || claimGit(w, "rev-parse", b[0]+"^") != stable {
				t.Errorf("%s's branch should start at the group's branch %s: %v", id, stable, b)
			}
			if len(b) > 0 && !strings.Contains(claimGit(w, "show", b[0]+":docs/work-items/"+id+".md"), "status: in-progress") {
				t.Errorf("%s's branch should hold its file in progress", id)
			}
		}
		if g := strings.Fields(claimGit(w, "ls-remote", "origin", "refs/heads/integration/billing-export")); len(g) == 0 || g[0] != stable {
			t.Errorf("the group's branch moved: %v", g)
		}
	})
}
