package product

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/gitcat"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// repo commits files in a new repository and returns it with the commit.
func repo(t *testing.T, files map[string]string) (dir, sha string) {
	t.Helper()
	dir = t.TempDir()
	run := func(args ...string) string {
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	gitfixture.Init(t, dir)
	for p, body := range files {
		full := filepath.Join(dir, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run("add", "-A")
	run("commit", "-q", "--allow-empty", "-m", "fixture")
	return dir, run("rev-parse", "HEAD")
}

func journey(id string) string {
	return "---\nid: " + id + "\ntitle: t " + id + "\npersonas: [p]\nexpectations:\n  - \"E-1 [outcome] x\"\n---\nbody\n"
}

func TestLoad(t *testing.T) {
	t.Parallel()
	t.Run("journeys sort by number, templates and subdirectories are skipped", func(t *testing.T) {
		dir, sha := repo(t, map[string]string{
			"prod/personas/p.md":         "---\nid: p\nname: P\n---\n",
			"prod/personas/_TEMPLATE.md": "not frontmatter",
			"prod/journeys/J-10.md":      journey("J-10"),
			"prod/journeys/J-2.md":       journey("J-2"),
			"prod/journeys/_TEMPLATE.md": "not frontmatter",
			"prod/journeys/notes/x.md":   "not frontmatter",
			"prod/journeys/README.txt":   "not a journey",
		})
		cat := gitcat.New(dir)
		defer cat.Close()
		p, err := Load(cat, sha, "prod/")
		if err != nil {
			t.Fatal(err)
		}
		var ids []string
		for _, j := range p.Journeys {
			ids = append(ids, j.ID)
		}
		if !reflect.DeepEqual(ids, []string{"J-2", "J-10"}) || len(p.Personas) != 1 || p.Personas["p"].Name != "P" {
			t.Errorf("journeys %v, personas %+v", ids, p.Personas)
		}
		if w := p.Journeys[0].Walks(3); w != 3 {
			t.Errorf("walks = %d, want 3", w)
		}
	})
	t.Run("a missing directory holds none", func(t *testing.T) {
		dir, sha := repo(t, map[string]string{"README.md": "x"})
		cat := gitcat.New(dir)
		defer cat.Close()
		p, err := Load(cat, sha, "prod")
		if err != nil || len(p.Journeys) != 0 || len(p.Personas) != 0 {
			t.Errorf("Load = %+v, %v; want empty", p, err)
		}
	})
}
