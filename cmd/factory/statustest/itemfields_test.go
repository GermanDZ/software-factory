package statustest

import (
	"strings"
	"testing"
)

func TestItemIDAndStatus(t *testing.T) {
	t.Parallel()
	// T-5 sorts before T-6 and T-7 after it, so whichever order the files
	// are read in, one impostor is read after T-6's own file.
	six := strings.Replace(item("T-6", "pending"), "T-6 title", "the real T-6", 1)
	dir := clone(t, map[string]string{
		"docs/work-items/T-5.md":   item("T-6", "pending"),
		"docs/work-items/T-6.md":   six,
		"docs/work-items/T-7.md":   strings.Replace(item("T-6", "done"), "T-6 title", "an impostor", 1),
		"docs/work-items/T-8.md":   item("T-8", "Done"),
		"docs/work-items/T-9.md":   item("T-9", "open"),
		"docs/work-items/T-10.md":  strings.Replace(item("T-10", "pending"), "status: pending\n", "", 1),
		"docs/work-items/T-11.md":  item("T-11", "pending"),
		"docs/work-items/BUG-1.md": item("BUG-1", "parked"),
	})

	t.Run("BUG-042 AC-1: an item file whose id is not its file name reads unready with the mismatch, and the item of that id reads as its own file says", func(t *testing.T) {
		all := states(t, factory(t, dir, "--json", "status", "--all"))
		for _, f := range []string{"T-5", "T-7"} {
			s, ok := all[f]
			if !ok {
				t.Fatalf("%s is not listed: %+v", f, all)
			}
			notes := strings.Join(s.Notes, "; ")
			if s.State != "unready" || !strings.Contains(notes, "docs/work-items/"+f+".md") || !strings.Contains(notes, `id "T-6"`) || !strings.Contains(notes, f) {
				t.Errorf("%s: %+v, want unready naming the file, its id T-6 and its name", f, s)
			}
		}
		if got := all["T-6"]; got.State != "ready" || got.Title != "the real T-6" {
			t.Errorf("T-6 reads %+v, want ready with its own file's title", got)
		}
		if table := factory(t, dir, "status", "--all"); !strings.Contains(table, `id "T-6"`) {
			t.Errorf("the table does not name the mismatch:\n%s", table)
		}
		if got := strings.TrimSpace(factory(t, dir, "next")); got != "T-6" {
			t.Errorf("next = %q, want T-6, the first well-formed ready item", got)
		}
	})

	t.Run("BUG-042 AC-2: an item whose status is not one of the four reads unready naming the value and the four", func(t *testing.T) {
		all := states(t, factory(t, dir, "--json", "status", "--all"))
		for id, value := range map[string]string{"T-8": `"Done"`, "T-9": `"open"`, "T-10": `""`} {
			s := all[id]
			notes := strings.Join(s.Notes, "; ")
			if s.State != "unready" || !strings.Contains(notes, "status "+value) {
				t.Errorf("%s: %+v, want unready naming status %s", id, s, value)
			}
			for _, w := range []string{"pending", "in-progress", "done", "parked"} {
				if !strings.Contains(notes, w) {
					t.Errorf("%s: the note does not name %s: %q", id, w, notes)
				}
			}
		}
		// The four allowed still read as they did.
		for id, want := range map[string]string{"T-11": "ready", "BUG-1": "parked", "T-6": "ready"} {
			if got := all[id].State; got != want {
				t.Errorf("%s: %s, want %s", id, got, want)
			}
		}
	})

	t.Run("BUG-042: a branch that writes a bad status or another id into its item reads it unready", func(t *testing.T) {
		for _, c := range []struct{ branch, body, want string }{
			{"feat/T-11-thing", item("T-11", "In-Progress"), `status "In-Progress"`},
			{"feat/T-11-other", item("T-12", "in-progress"), `id "T-12"`},
		} {
			sh(t, dir, "git", "switch", "-q", "-c", c.branch, "main")
			write(t, dir, "docs/work-items/T-11.md", c.body)
			sh(t, dir, "git", "commit", "-qam", "claim, badly")
			sh(t, dir, "git", "push", "-q", "-u", "origin", c.branch)
			all := states(t, factory(t, dir, "--json", "status", "--all"))
			if got := all["T-11"]; got.State != "unready" || !strings.Contains(strings.Join(got.Notes, "; "), c.want) {
				t.Errorf("%s: T-11 reads %+v, want unready naming %s", c.branch, got, c.want)
			}
			if _, ok := all["T-12"]; ok {
				t.Errorf("%s: a T-12 row appeared from T-11's file", c.branch)
			}
			sh(t, dir, "git", "switch", "-q", "main")
			sh(t, dir, "git", "push", "-q", "origin", "--delete", c.branch)
			sh(t, dir, "git", "branch", "-qD", c.branch)
		}
	})
}
