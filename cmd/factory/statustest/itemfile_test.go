package statustest

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"
)

// itemFileRow is one row of factory status --json.
type itemFileRow struct {
	ID    string   `json:"id"`
	Title string   `json:"title"`
	State string   `json:"state"`
	Next  string   `json:"next"`
	Notes []string `json:"notes"`
}

// itemFileStatus runs factory --offline --json status --all in w and
// returns its rows by id.
func itemFileStatus(t *testing.T, w string) map[string]itemFileRow {
	t.Helper()
	out, errs, code := factorytest.ShipRun(t, w, nil, "--json", "--offline", "status", "--all")
	if code != 0 {
		t.Fatalf("factory status exited %d:\n%s%s", code, out, errs)
	}
	// One row prints as an object, more as a list.
	var rows []itemFileRow
	if strings.HasPrefix(out, "{") {
		out = "[" + out + "]"
	}
	if err := json.Unmarshal([]byte(out), &rows); err != nil {
		t.Fatalf("not JSON: %v\n%.300q", err, out)
	}
	byID := map[string]itemFileRow{}
	for _, r := range rows {
		byID[r.ID] = r
	}
	return byID
}

const itemFileYAML = "judges: [questions, tests]\n"

// itemFileClaimed is a clone whose origin's main holds T-012 in the file
// name given, and a pushed feat/T-012-export branch that claims it in that
// same file and adds a plan with no owner questions. With renameTo set,
// the branch's claim commit also renames the file to it, title changed.
func itemFileClaimed(t *testing.T, name, renameTo string) string {
	t.Helper()
	w, _ := factorytest.ClaimRepoFiles(t, itemFileYAML, map[string]string{
		name: factorytest.ClaimItem("T-012", "Export orders as CSV", "pending", "feature"),
	})
	git := func(args ...string) { t.Helper(); factorytest.ToolsGit(t, w, args...) }
	git("switch", "-q", "-c", "feat/T-012-export", "origin/main")
	file, title := name, "Export orders as CSV"
	if renameTo != "" {
		git("mv", "docs/work-items/"+name, "docs/work-items/"+renameTo)
		file, title = renameTo, "Export orders as CSV, renamed"
	}
	factorytest.ToolsWrite(t, w, "docs/work-items/"+file, factorytest.ClaimItem("T-012", title, "in-progress", "feature"), 0o644)
	factorytest.ToolsWrite(t, w, "docs/work-items/T-012/plan.md", "# T-012 plan\n\n## Owner questions\n\nNone.\n", 0o644)
	git("add", "-A")
	git("commit", "-qm", "docs(T-012): claim and plan")
	git("push", "-q", "-u", "origin", "feat/T-012-export")
	git("switch", "-q", "main")
	return w
}

func TestItemFile(t *testing.T) {
	t.Parallel()

	t.Run("T-141 AC-1: an item named <ID>-<slug>.md lists with the state, next and notes it has as <ID>.md, and T-1-x.md reads as T-1", func(t *testing.T) {
		t.Parallel()
		plain := itemFileStatus(t, itemFileClaimed(t, "T-012.md", ""))["T-012"]
		slug := itemFileStatus(t, itemFileClaimed(t, "T-012-export-orders-as-csv.md", ""))["T-012"]
		if plain.State != "planned" || plain.Next != "sf-build" {
			t.Fatalf("T-012.md reads %+v, want planned, sf-build", plain)
		}
		if !reflect.DeepEqual(plain, slug) {
			t.Errorf("T-012-export-orders-as-csv.md reads\n%+v\nT-012.md reads\n%+v", slug, plain)
		}

		w, _ := factorytest.ClaimRepoFiles(t, itemFileYAML, map[string]string{
			"T-1-x.md": factorytest.ClaimItem("T-1", "the one with a slug", "pending", "feature"),
			"T-12.md":  factorytest.ClaimItem("T-12", "the twelfth", "pending", "feature"),
		})
		rows := itemFileStatus(t, w)
		if r := rows["T-1"]; r.Title != "the one with a slug" || r.State != "ready" {
			t.Errorf("T-1 reads %+v, want its own title, ready", r)
		}
		if r := rows["T-12"]; r.Title != "the twelfth" || r.State != "ready" {
			t.Errorf("T-12 reads %+v, want its own title, ready", r)
		}
		if len(rows) != 2 {
			t.Errorf("status lists %d rows, want T-1 and T-12: %+v", len(rows), rows)
		}
	})

	t.Run("T-141 AC-3: two files for one id at one ref read unready with a note naming both", func(t *testing.T) {
		t.Parallel()
		w, _ := factorytest.ClaimRepoFiles(t, itemFileYAML, map[string]string{
			"T-012.md":   factorytest.ClaimItem("T-012", "plain", "pending", "feature"),
			"T-012-x.md": factorytest.ClaimItem("T-012", "slug", "pending", "feature"),
			"T-013-a.md": factorytest.ClaimItem("T-013", "a", "pending", "feature"),
			"T-013-b.md": factorytest.ClaimItem("T-013", "b", "pending", "feature"),
		})
		rows := itemFileStatus(t, w)
		for id, paths := range map[string][]string{
			"T-012": {"docs/work-items/T-012.md", "docs/work-items/T-012-x.md"},
			"T-013": {"docs/work-items/T-013-a.md", "docs/work-items/T-013-b.md"},
		} {
			r := rows[id]
			if r.State != "unready" {
				t.Errorf("%s reads %q, want unready: %+v", id, r.State, r)
			}
			notes := strings.Join(r.Notes, "\n")
			for _, p := range paths {
				if !strings.Contains(notes, p) {
					t.Errorf("%s's notes name no %s:\n%s", id, p, notes)
				}
			}
		}
	})

	t.Run("T-141 AC-3: a branch claiming the item that holds two files for its id reads unready, naming both", func(t *testing.T) {
		t.Parallel()
		w := itemFileClaimed(t, "T-012.md", "")
		git := func(args ...string) { t.Helper(); factorytest.ToolsGit(t, w, args...) }
		git("switch", "-q", "feat/T-012-export")
		factorytest.ToolsWrite(t, w, "docs/work-items/T-012-export.md", factorytest.ClaimItem("T-012", "again", "in-progress", "feature"), 0o644)
		git("add", "-A")
		git("commit", "-qm", "docs(T-012): a second file")
		git("push", "-q", "origin", "feat/T-012-export")
		git("switch", "-q", "main")
		r := itemFileStatus(t, w)["T-012"]
		notes := strings.Join(r.Notes, "\n")
		if r.State != "unready" || !strings.Contains(notes, "docs/work-items/T-012.md") || !strings.Contains(notes, "docs/work-items/T-012-export.md") {
			t.Errorf("T-012 reads %+v, want unready naming both files", r)
		}
	})

	t.Run("T-141 AC-4: an item renamed on its branch keeps the state the branch earns, and status and brief read the branch's file", func(t *testing.T) {
		t.Parallel()
		w := itemFileClaimed(t, "T-012-old.md", "T-012-new.md")
		kept := itemFileStatus(t, itemFileClaimed(t, "T-012-old.md", ""))["T-012"]
		r := itemFileStatus(t, w)["T-012"]
		if r.State != "planned" || r.Next != "sf-build" || r.Title != "Export orders as CSV, renamed" {
			t.Errorf("the renamed T-012 reads %+v, want planned, sf-build and the branch's title", r)
		}
		if r.State != kept.State || r.Next != kept.Next || !reflect.DeepEqual(r.Notes, kept.Notes) {
			t.Errorf("the renamed T-012 reads %+v, unrenamed %+v", r, kept)
		}
		out, errs, code := factorytest.ShipRun(t, w, nil, "--offline", "brief", "T-012")
		if code != 0 {
			t.Fatalf("factory brief exited %d:\n%s%s", code, out, errs)
		}
		for _, want := range []string{
			"## The item (`docs/work-items/T-012-new.md` at ",
			"title: \"Export orders as CSV, renamed\"",
			"git hash-object docs/work-items/T-012-new.md",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("the brief lacks %q", want)
			}
		}
		if strings.Contains(out, "T-012-old.md") {
			t.Errorf("the brief names the base's old file")
		}
	})
}
