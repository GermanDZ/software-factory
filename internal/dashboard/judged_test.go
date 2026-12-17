package dashboard

import (
	"encoding/json"
	"os"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"
)

// judgedDash is dashRepo with each owner verdict written on its own day:
// D-1 (person) on 2026-11-10, T-1's item owner verdict on 2026-11-15,
// D-3 (supersede, its own title) on 2026-11-19, D-2 (accept) on
// 2026-11-25.
func judgedDash(t *testing.T) string {
	t.Helper()
	_, dir := dashRepo(t)
	at := func(s string) time.Time {
		w, err := time.Parse(time.RFC3339, s)
		if err != nil {
			t.Fatal(err)
		}
		return w
	}
	appendTo := func(path, line string) {
		t.Helper()
		f, err := os.OpenFile(dir+"/"+path, os.O_APPEND|os.O_WRONLY, 0)
		if err != nil {
			t.Fatal(err)
		}
		f.WriteString(line)
		f.Close()
	}
	commit := func(when, msg string) {
		dated(t, dir, at(when), "add", "-A")
		dated(t, dir, at(when), "commit", "-qm", msg)
	}
	appendTo("docs/decisions/judgments/D-1.md", "- docs/process.md\n")
	commit("2026-11-10T09:00:00+01:00", "D-1 judged")
	write(t, dir, "docs/work-items/T-1/judgments/owner.md", "---\njudge: owner\nverdict: answered\nsha: 0123456789012345678901234567890123456789\n---\n\n## Reasons\n\n- The plan's question is answered.\n")
	commit("2026-11-15T09:00:00+01:00", "T-1 answered")
	write(t, dir, "docs/decisions/D-3.md", strings.Replace(strings.ReplaceAll(dashDecision, "D-1", "D-3"), "a call", "a better call", 1))
	write(t, dir, "docs/decisions/judgments/D-3.md", "---\njudge: owner\nverdict: supersede\nsha: 0123456789012345678901234567890123456789\n---\n\n## Reasons\n\n- D-4 says it better.\n\n## Read\n\n- docs/decisions/D-3.md\n")
	commit("2026-11-19T23:30:00+01:00", "D-3 judged")
	appendTo("docs/decisions/judgments/D-2.md", "- docs/vision.md\n")
	commit("2026-11-25T09:00:00+01:00", "D-2 judged")
	sh(t, dir, "git", "push", "-q", "origin", "main")
	return dir
}

func TestDashboardJudged(t *testing.T) {
	t.Parallel()
	t.Run("T-092 AC-4: the page and /api/state list the decisions' owner verdicts newest first with title and date, ?since= keeps those judged after it, and the item verdicts follow unchanged and unfiltered", func(t *testing.T) {
		t.Parallel()
		dir := judgedDash(t)
		h := dashServer(t, dir).Handler()
		type verdict struct{ ID, Verdict, Title, Date, Reasons string }
		api := func(path string) ([]verdict, map[string]string) {
			t.Helper()
			code, body := get(t, h, path)
			if code != 200 {
				t.Fatalf("%s: %d %s", path, code, body)
			}
			var v struct {
				Verdicts []verdict `json:"verdicts"`
				Queue    []struct {
					ID      string `json:"id"`
					Reasons string `json:"reasons"`
				} `json:"queue"`
			}
			if err := json.Unmarshal([]byte(body), &v); err != nil {
				t.Fatalf("%s: %v\n%s", path, err, body)
			}
			q := map[string]string{}
			for _, e := range v.Queue {
				q[e.ID] = e.Reasons
			}
			return v.Verdicts, q
		}
		row := func(vs []verdict) []string {
			var out []string
			for _, v := range vs {
				out = append(out, strings.Join([]string{v.ID, v.Date, v.Verdict, v.Title}, "|"))
			}
			return out
		}
		all := []string{"D-2|2026-11-25|accept|a call", "D-3|2026-11-19|supersede|a better call", "D-1|2026-11-10|person|a call", "T-1||answered|"}
		vs, _ := api("/api/state")
		if got := row(vs); !reflect.DeepEqual(got, all) {
			t.Fatalf("/api/state verdicts %v, want %v", got, all)
		}
		if !strings.Contains(vs[3].Reasons, "The plan's question is answered.") {
			t.Errorf("T-1's item verdict lost its reasons: %+v", vs[3])
		}
		vs, q := api("/api/state?since=2026-11-18")
		if got, want := row(vs), []string{all[0], all[1], all[3]}; !reflect.DeepEqual(got, want) {
			t.Fatalf("?since=2026-11-18 verdicts %v, want %v", got, want)
		}
		if !strings.Contains(q["D-1"], "It sends mail outside the repository.") {
			t.Errorf("under ?since= D-1's person row lost its verdict's reasons: %q", q["D-1"])
		}
		vs, _ = api("/api/state?since=2026-11-30")
		if got, want := row(vs), []string{all[3]}; !reflect.DeepEqual(got, want) {
			t.Fatalf("?since=2026-11-30 verdicts %v, want only the item verdict %v", got, want)
		}

		page := func(path string, want []string) {
			t.Helper()
			code, body := get(t, h, path)
			if code != 200 {
				t.Fatalf("%s: %d %s", path, code, body)
			}
			i := strings.Index(body, "The owner judge's calls on decisions")
			j := strings.Index(body, "The owner judge's answers on items")
			if i < 0 || j < i {
				t.Fatalf("%s: the decision table is not before the item table:\n%s", path, body)
			}
			dec, items := body[i:j], body[j:]
			last := -1
			for _, w := range want {
				id, rest, _ := strings.Cut(w, "|")
				date, rest, _ := strings.Cut(rest, "|")
				_, title, _ := strings.Cut(rest, "|")
				k := strings.Index(dec, "<tr><td>"+date+"</td><td>"+id+"</td><td>"+title+"</td>")
				if k < 0 || k < last {
					t.Fatalf("%s: %s (%s, %q) missing or out of order in the decision table:\n%s", path, id, date, title, dec)
				}
				last = k
			}
			if n := len(regexp.MustCompile(`<tr><td>[^<]*</td><td>D-\d+</td>`).FindAllString(dec, -1)); n != len(want) {
				t.Errorf("%s: %d decision rows, want %d:\n%s", path, n, len(want), dec)
			}
			if !strings.Contains(items, "<td>T-1</td>") {
				t.Errorf("%s: T-1's item verdict is not in the item table:\n%s", path, items)
			}
		}
		page("/", all[:3])
		page("/?since=2026-11-18", all[:2])
		_, body := get(t, h, "/?since=2026-11-18")
		if !strings.Contains(body, `content="30;url=/?since=2026-11-18"`) {
			t.Errorf("the page's refresh drops ?since=")
		}

		for _, path := range []string{"/api/state?since=bad", "/?since=2026-13-01"} {
			if code, body := get(t, h, path); code != 400 || !strings.Contains(body, "since takes a date YYYY-MM-DD") {
				t.Errorf("%s: %d %s, want 400", path, code, body)
			}
		}
	})
}
