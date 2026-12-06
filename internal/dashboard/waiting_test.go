package dashboard

import (
	"encoding/json"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
	"time"
)

// dated runs git in dir with its author and committer dates at when.
func dated(t *testing.T, dir string, when time.Time, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	d := when.Format(time.RFC3339)
	cmd.Env = append(os.Environ(), "GIT_COMMITTER_DATE="+d, "GIT_AUTHOR_DATE="+d)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestDashboardWaiting(t *testing.T) {
	t.Parallel()
	t.Run("T-089 AC-3: the view lists each queue entry with waiting_since, try and needs-person rows oldest first in one list, and the page shows each entry's age in days", func(t *testing.T) {
		t.Parallel()
		_, dir := dashRepo(t)
		now := time.Now().UTC().Truncate(time.Second)
		day := 24 * time.Hour
		// T-5 is made done 9 days ago; D-1's person verdict, which the
		// fixture wrote at now, is written again 2 days ago.
		tDone, tPerson := now.Add(-9*day-time.Hour), now.Add(-2*day-time.Hour)
		write(t, dir, "docs/work-items/T-5.md", strings.Replace(tryItem, "status: done", "status: pending", 1))
		dated(t, dir, now.Add(-20*day), "add", "-A")
		dated(t, dir, now.Add(-20*day), "commit", "-qm", "T-5 filed")
		write(t, dir, "docs/work-items/T-5.md", tryItem)
		dated(t, dir, tDone, "commit", "-qam", "T-5 done")
		f, err := os.OpenFile(dir+"/docs/decisions/judgments/D-1.md", os.O_APPEND|os.O_WRONLY, 0)
		if err != nil {
			t.Fatal(err)
		}
		f.WriteString("- docs/process.md\n")
		f.Close()
		dated(t, dir, tPerson, "commit", "-qam", "D-1 verdict read again")
		sh(t, dir, "git", "push", "-q", "origin", "main")

		srv := dashServer(t, dir)
		srv.Now = func() time.Time { return now }
		h := srv.Handler()
		code, body := get(t, h, "/api/state")
		if code != 200 {
			t.Fatalf("/api/state: %d %s", code, body)
		}
		var v struct {
			Queue []struct {
				ID           string     `json:"id"`
				Kind         string     `json:"kind"`
				WaitingSince *time.Time `json:"waiting_since"`
			} `json:"queue"`
		}
		if err := json.Unmarshal([]byte(body), &v); err != nil {
			t.Fatalf("%v: %s", err, body)
		}
		var got []string
		for _, q := range v.Queue {
			got = append(got, q.Kind+" "+q.ID)
			want := map[string]time.Time{"T-5": tDone, "D-1": tPerson}[q.ID]
			if q.WaitingSince == nil || !q.WaitingSince.Equal(want) {
				t.Errorf("%s %s waiting_since %v, want %s", q.Kind, q.ID, q.WaitingSince, want.Format(time.RFC3339))
			}
		}
		if strings.Join(got, ", ") != "try T-5, person D-1" {
			t.Errorf("queue %v, want the older try T-5 before the person row D-1", got)
		}

		_, page := get(t, h, "/")
		i := strings.Index(page, "The person's queue")
		if i < 0 {
			t.Fatalf("no queue on the page:\n%s", page)
		}
		queue := page[i:]
		j := strings.Index(queue, "</table>")
		if j < 0 {
			t.Fatalf("no queue table on the page:\n%s", queue)
		}
		queue = queue[:j]
		ages := regexp.MustCompile(`<td class="age">([^<]*)</td>`).FindAllStringSubmatch(queue, -1)
		if len(ages) != 2 || ages[0][1] != "9d" || ages[1][1] != "2d" {
			t.Errorf("the queue's ages are %v, want 9d then 2d:\n%s", ages, queue)
		}
		if !strings.Contains(queue, "<th>waiting</th>") {
			t.Errorf("the queue has no waiting column:\n%s", queue)
		}
	})
}
