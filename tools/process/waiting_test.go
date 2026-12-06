package process

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestVisionTryAge(t *testing.T) {
	t.Parallel()
	t.Run("T-089 AC-4: the vision's measure for criteria waiting for a person's try names an age a try row stays under, read as the waiting age in factory status", func(t *testing.T) {
		b, err := os.ReadFile(filepath.Join(root, "docs/vision.md"))
		if err != nil {
			t.Fatal(err)
		}
		var rows [][]string
		for _, l := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(l, "| Criteria waiting for a person's try |") {
				cells := strings.Split(strings.Trim(l, "| "), "|")
				for i := range cells {
					cells[i] = strings.TrimSpace(cells[i])
				}
				rows = append(rows, cells)
			}
		}
		if len(rows) != 1 || len(rows[0]) != 3 {
			t.Fatalf("want one measure row of three cells for criteria waiting for a try, got %q", rows)
		}
		target, source := rows[0][1], rows[0][2]
		// Any age: the owner judge may name another one (D-054 §2).
		if !regexp.MustCompile(`\bunder \d+ days?\b`).MatchString(target) {
			t.Errorf("the target %q names no age a try row stays under", target)
		}
		if !strings.Contains(source, "factory status") || !strings.Contains(source, "waiting") {
			t.Errorf("the source %q does not name the waiting age in factory status", source)
		}
	})
}
