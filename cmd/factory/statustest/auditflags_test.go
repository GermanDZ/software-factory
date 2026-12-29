package statustest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestDecisionsAuditFlags checks D-B §5's refusals: each prints the
// usage, exits 1 and writes no sheet.
func TestDecisionsAuditFlags(t *testing.T) {
	t.Parallel()
	repo := auditRepo(t)
	sheet := filepath.Join(t.TempDir(), "labels.tsv")
	if err := os.WriteFile(sheet, []byte("D-1\taccept\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"--audit", "-1"},
		{"--seed", "3"},
		{"--out", "x.tsv"},
		{"--audit", "2", "--audit-read", sheet},
		{"--audit", "2", "--json"},
		{"--json", "decisions", "--audit", "2"},
		{"--audit-read", sheet, "--json"},
		{"--audit-read", sheet, "--since", "2026-11-01"},
		{"--audit-read", ""},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			t.Parallel()
			cwd := t.TempDir()
			full := append([]string{"decisions"}, args...)
			if args[0] == "--json" {
				full = args
			}
			out, se, code := auditIn(t, cwd, repo, full...)
			if code != 1 || !strings.Contains(se, "usage: factory decisions") {
				t.Errorf("exit %d, want 1 with the usage:\n%s\n%s", code, out, se)
			}
			if entries, _ := os.ReadDir(cwd); len(entries) != 0 {
				t.Errorf("a refusal wrote %v", entries)
			}
		})
	}
	t.Run("--since cuts the population --audit samples", func(t *testing.T) {
		t.Parallel()
		cwd := t.TempDir()
		out, se, code := auditIn(t, cwd, repo, "decisions", "--since", "2026-11-20", "--audit", "3", "--seed", "1")
		if code != 0 {
			t.Fatalf("exit %d\n%s\n%s", code, out, se)
		}
		if ids := auditOrder(t, out); len(ids) != 1 || ids[0] != "D-3" {
			t.Errorf("sampled %v after 2026-11-20, want D-3 alone:\n%s", ids, out)
		}
	})
}
