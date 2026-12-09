package items

import (
	"fmt"
	"math/rand"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/quick"
)

func itemAs(id, status string) string {
	return "---\nid: " + id + "\ntitle: " + id + "\nstatus: " + status + "\nkind: bug\n---\n\n# x\n"
}

func TestParseStatus(t *testing.T) {
	t.Parallel()
	for _, s := range Statuses {
		if _, err := Parse([]byte(itemAs("T-1", s))); err != nil {
			t.Errorf("status %s: %v", s, err)
		}
	}
	for _, s := range []string{"Done", "open", "PENDING", "in progress", `""`} {
		_, err := Parse([]byte(itemAs("T-1", s)))
		if err == nil || !strings.Contains(err.Error(), "pending, in-progress, done, parked") {
			t.Errorf("status %s: %v, want an error naming the four", s, err)
		}
	}
}

func TestParseAs(t *testing.T) {
	t.Parallel()
	if it, err := ParseAs("T-1", []byte(itemAs("T-1", "pending"))); err != nil || it.ID != "T-1" {
		t.Errorf("own id: %+v %v", it, err)
	}
	noID := strings.Replace(itemAs("T-1", "pending"), "id: T-1\n", "", 1)
	if it, err := ParseAs("T-4", []byte(noID)); err != nil || it.ID != "T-4" {
		t.Errorf("no id takes the file's name: %+v %v", it, err)
	}
	if _, err := ParseAs("T-1", []byte(itemAs("T-10", "pending"))); err == nil || err.Error() != `id "T-10" is not the file's name, T-1` {
		t.Errorf("another id: %v", err)
	}
}

// Whatever ids the files hold, Load files each item under its own file's
// name and nothing else: a file read as id X is X.md, and every file is
// either good or broken under its name, never both (BUG-042).
func TestLoadFilesByName(t *testing.T) {
	t.Parallel()
	prop := func(seed int64) bool {
		r := rand.New(rand.NewSource(seed))
		dir := filepath.Join(t.TempDir(), "items")
		n := 1 + r.Intn(6)
		bodies := map[string]string{}
		for i := 1; i <= n; i++ {
			name := fmt.Sprintf("T-%d", i)
			id := fmt.Sprintf("T-%d", 1+r.Intn(n))
			bodies[name] = itemAs(id, Statuses[r.Intn(len(Statuses))])
			itemsWrite(t, dir, name+".md", bodies[name])
		}
		good, bad, err := Load(dir)
		if err != nil || len(good)+len(bad) != n {
			t.Logf("seed %d: %d good, %d bad, %v", seed, len(good), len(bad), err)
			return false
		}
		for name, body := range bodies {
			want, _ := Parse([]byte(body))
			it, ok := good[name]
			_, broken := bad[name]
			if want.ID == name {
				if !ok || broken || !reflect.DeepEqual(it, want) {
					t.Logf("seed %d: %s holds its own id but reads %+v (broken %v)", seed, name, it, broken)
					return false
				}
			} else if ok || !broken {
				t.Logf("seed %d: %s holds %s but reads good %v, broken %v", seed, name, want.ID, ok, broken)
				return false
			}
		}
		return true
	}
	if err := quick.Check(prop, &quick.Config{MaxCount: 50}); err != nil {
		t.Error(err)
	}
}
