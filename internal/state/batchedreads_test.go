package state

import (
	"math/rand"
	"path"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/quick"

	"github.com/GermanDZ/software-factory/internal/items"
)

// T-086: the engine answers merged, ahead, the overlay's diff and the
// criteria grep from batched reads. Each case below compares the batched
// answer with what the per-branch git call it replaced says on the same
// repository.

// diffItems is the overlay's old read: git diff --name-only base...b, kept
// to the ids of the item files the branch's name carries.
func diffItems(r *repo, e *Engine, b string) []string {
	r.t.Helper()
	out, err := git(r.dir, "diff", "--name-only", e.Adapter.Base+"..."+b, "--", e.Adapter.ItemsDir)
	if err != nil {
		return nil
	}
	short := strings.TrimPrefix(b, "origin/")
	var fs []string
	for _, f := range strings.Fields(string(out)) {
		id, ok := items.IDOf(path.Base(f))
		if path.Dir(f) == "docs/work-items" && ok && !slices.Contains(fs, id) && slices.ContainsFunc(branchIDRe.FindAllStringSubmatch(short, -1), func(s []string) bool { return s[1] == id }) {
			fs = append(fs, id)
		}
	}
	return fs
}

func TestBatchedReads(t *testing.T) {
	t.Parallel()
	t.Run("ahead reads the upstream's track, and asks git for another upstream or none", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t)
		r.write("docs/work-items/T-1.md", item("T-1", "pending", "feature", "", "AC-1"))
		r.commit("items")
		r.git("push", "-q", "origin", "main")
		for _, b := range []string{"feat/T-1-a", "feat/T-1-b", "feat/T-1-c"} {
			r.git("switch", "-q", "-c", b, "main")
			r.write("x-"+path.Base(b), "1\n")
			r.commit("one")
			r.git("push", "-q", "-u", "origin", b)
			r.write("y-"+path.Base(b), "2\n")
			r.commit("two")
		}
		r.git("branch", "-q", "--set-upstream-to=origin/feat/T-1-a", "feat/T-1-b") // another upstream
		r.git("branch", "-q", "--unset-upstream", "feat/T-1-c")                    // none
		r.git("switch", "-q", "main")
		e := r.engine(nil)
		for _, b := range []string{"feat/T-1-a", "feat/T-1-b", "feat/T-1-c"} {
			_, byTrack := e.aheadByTrack(b, "origin/"+b)
			if want := b == "feat/T-1-a"; byTrack != want {
				t.Errorf("%s: answered by the track %v, want %v", b, byTrack, want)
			}
			out, _ := git(r.dir, "rev-list", "--left-right", "--count", "origin/"+b+"..."+b)
			if got, want := e.ahead(b, "origin/"+b), strings.Fields(string(out))[0] == "0"; got != want {
				t.Errorf("%s: ahead %v, git says %v (%s)", b, got, want, out)
			}
		}
	})
	t.Run("a branch whose merge-base is its tip is merged, as git merge-base --is-ancestor says", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t)
		r.git("switch", "-q", "-c", "feat/T-1-done")
		r.write("a.txt", "a\n")
		r.commit("a")
		r.git("push", "-q", "origin", "feat/T-1-done")
		r.git("switch", "-q", "-c", "feat/T-2-open", "main")
		r.write("b.txt", "b\n")
		r.commit("b")
		r.git("push", "-q", "origin", "feat/T-2-open")
		r.git("switch", "-q", "main")
		r.git("merge", "-q", "--no-ff", "-m", "merge", "feat/T-1-done")
		r.git("push", "-q", "origin", "main")
		r.git("fetch", "-q")
		e := r.engine(nil)
		for b, want := range map[string]bool{"feat/T-1-done": true, "origin/feat/T-1-done": true, "feat/T-2-open": false, "origin/feat/T-2-open": false} {
			if _, listed := e.mergeBase(b); !listed {
				t.Errorf("%s: no merge-base listed", b)
			}
			if got := e.merged(b); got != want {
				t.Errorf("%s: merged %v, want %v", b, got, want)
			}
		}
	})
	t.Run("an unrelated history lists no merge-base and is not overlaid, as git diff fails on it", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t)
		r.write("docs/work-items/T-1.md", item("T-1", "pending", "feature", "", "AC-1"))
		r.commit("items")
		r.git("push", "-q", "origin", "main")
		r.git("switch", "-q", "--orphan", "feat/T-1-other")
		r.write("docs/work-items/T-1.md", item("T-1", "in-progress", "feature", "", "AC-1"))
		r.commit("orphan")
		r.git("switch", "-q", "main")
		e := r.engine(nil)
		if mbs, listed := e.mergeBase("feat/T-1-other"); !listed || len(mbs) != 0 {
			t.Errorf("merge-bases %v listed %v, want none listed", mbs, listed)
		}
		if got := e.Items["T-1"].Status; got != "pending" {
			t.Errorf("T-1 reads %q from the unrelated branch, want the base's pending", got)
		}
		if got := e.changedItems("feat/T-1-other", "feat/T-1-other"); len(got) != 0 || diffItems(r, e, "feat/T-1-other") != nil {
			t.Errorf("changed %v; git diff fails here and reads none", got)
		}
	})
	t.Run("a base edit to an item after the branch forked, which the branch never touched, keeps the base's copy", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t)
		r.write("docs/work-items/T-1.md", item("T-1", "pending", "feature", "", "AC-1"))
		r.commit("items")
		r.git("push", "-q", "origin", "main")
		r.git("switch", "-q", "-c", "feat/T-1-x")
		r.write("src/x.go", "package x\n")
		r.commit("work")
		r.git("push", "-q", "origin", "feat/T-1-x")
		r.git("switch", "-q", "main")
		r.write("docs/work-items/T-1.md", strings.Replace(item("T-1", "pending", "feature", "", "AC-1"), "priority: medium", "priority: high", 1))
		r.commit("re-prioritise")
		r.git("push", "-q", "origin", "main")
		e := r.engine(nil)
		for _, b := range []string{"feat/T-1-x", "origin/feat/T-1-x"} {
			if got, want := e.changedItems(b, strings.TrimPrefix(b, "origin/")), diffItems(r, e, b); !reflect.DeepEqual(got, want) {
				t.Errorf("%s: changed %v, git diff lists %v", b, got, want)
			}
		}
		if got := e.Items["T-1"].Priority; got != "high" {
			t.Errorf("T-1's priority %q, want the base's high", got)
		}
	})
	t.Run("two merge-bases: the overlay compares with the one git diff uses", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t)
		r.write("docs/work-items/T-1.md", item("T-1", "pending", "feature", "", "AC-1"))
		r.commit("items")
		r.git("push", "-q", "origin", "main")
		// A criss-cross: main and the branch each merge the other's first
		// commit, then move on; the item differs between the two bases.
		r.git("switch", "-q", "-c", "feat/T-1-x")
		r.write("docs/work-items/T-1.md", item("T-1", "in-progress", "feature", "", "AC-1"))
		r.commit("claim")
		r.git("switch", "-q", "main")
		r.write("m.txt", "m\n")
		r.commit("m1")
		r.git("tag", "m1")
		r.git("switch", "-q", "feat/T-1-x")
		r.git("tag", "b1")
		r.git("merge", "-q", "--no-edit", "m1")
		r.write("b.txt", "b\n")
		r.commit("b2")
		r.git("switch", "-q", "main")
		r.git("merge", "-q", "--no-edit", "b1")
		r.write("m2.txt", "m\n")
		r.commit("m2")
		r.git("push", "-q", "origin", "main", "feat/T-1-x")
		r.git("tag", "-d", "m1", "b1")
		e := r.engine(nil)
		mbs, _ := e.mergeBase("feat/T-1-x")
		if len(mbs) != 2 {
			t.Fatalf("merge-bases %v, want two", mbs)
		}
		for _, b := range []string{"feat/T-1-x", "origin/feat/T-1-x"} {
			if got, want := e.changedItems(b, strings.TrimPrefix(b, "origin/")), diffItems(r, e, b); !reflect.DeepEqual(got, want) {
				t.Errorf("%s: changed %v, git diff lists %v", b, got, want)
			}
		}
	})
	t.Run("criteria read from one grep over two refs match the per-criterion grep, AC-1 not AC-10", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t)
		r.write("docs/work-items/T-1.md", item("T-1", "pending", "feature", "", "AC-1", "AC-2", "AC-10"))
		r.write("docs/work-items/T-2.md", item("T-2", "pending", "feature", "", "AC-1", "AC-2"))
		r.commit("items")
		r.git("push", "-q", "origin", "main")
		r.git("switch", "-q", "-c", "feat/T-1-x")
		r.write("a_test.go", "// T-1 AC-10: ten\n// T-1 AC-2 two\nvar s = \"XT-2 AC-1\"\n")
		r.write("b.go", "// T-1 AC-1 not a test file\n")
		r.commit("t1")
		r.git("switch", "-q", "-c", "feat/T-2-y", "main")
		r.write("c_test.go", "// T-2 AC-2\n// T-1 AC-1x\n")
		r.commit("t2")
		r.git("switch", "-q", "main")
		e := r.engine(nil)
		for _, c := range []struct{ ref, id string }{{"feat/T-1-x", "T-1"}, {"feat/T-1-x", "T-2"}, {"feat/T-2-y", "T-1"}, {"feat/T-2-y", "T-2"}, {e.Adapter.Base, "T-1"}} {
			crit := e.Items[c.id].Criteria()
			if _, ok := e.criteriaNamed(c.ref, c.id, crit); !ok {
				t.Errorf("%s %s: not answered by the one grep", c.ref, c.id)
			}
			var want []string
			for _, ac := range crit {
				if _, err := git(r.dir, append([]string{"grep", "-q", "-E", CriterionPattern(c.id, ac), c.ref, "--"}, e.Adapter.TestGlobs...)...); err != nil {
					want = append(want, ac)
				}
			}
			if got := e.missing(c.ref, c.id, crit); !reflect.DeepEqual(got, want) {
				t.Errorf("%s %s: missing %v, the per-criterion grep says %v", c.ref, c.id, got, want)
			}
		}
	})
	t.Run("a test path holding a newline cannot name a criterion on another ref", func(t *testing.T) {
		t.Parallel()
		r := newRepo(t)
		r.write("docs/work-items/T-1.md", item("T-1", "pending", "feature", "", "AC-1"))
		r.write("docs/work-items/T-2.md", item("T-2", "pending", "feature", "", "AC-1"))
		r.commit("items")
		r.git("push", "-q", "origin", "main")
		r.git("switch", "-q", "-c", "feat/T-2-y")
		r.write("y.go", "package y\n")
		r.commit("t2")
		r.git("switch", "-q", "-c", "feat/T-1-x", "main")
		r.write("a\nfeat/T-2-y:b_test.go", "// T-2 AC-1\n")
		r.commit("forged")
		r.git("switch", "-q", "main")
		e := r.engine(nil)
		if got := e.missing("feat/T-2-y", "T-2", []string{"AC-1"}); !reflect.DeepEqual(got, []string{"AC-1"}) {
			t.Errorf("T-2 on feat/T-2-y misses %v, want AC-1: no test file there names it", got)
		}
	})
}

// TestCriteriaInMatchesThePattern: criteriaIn finds "<ID> AC-n" in a line
// exactly where CriterionPattern's regular expression does, for every id
// and criterion, on lines drawn from the characters that matter.
func TestCriteriaInMatchesThePattern(t *testing.T) {
	t.Parallel()
	ids := map[string]bool{"T-1": true, "T-12": true, "XT-1": true, "BUG-2": true}
	acs := []string{"AC-1", "AC-2", "AC-10", "AC-12"}
	alphabet := []string{"T", "X", "B", "U", "G", "-", "1", "2", "0", " ", "AC-", " AC-1", "T-1", "a", ":"}
	gen := func(vals []reflect.Value, rnd *rand.Rand) {
		var b strings.Builder
		for n := rnd.Intn(24); n > 0; n-- {
			b.WriteString(alphabet[rnd.Intn(len(alphabet))])
		}
		vals[0] = reflect.ValueOf(b.String())
	}
	f := func(line string) bool {
		got := criteriaIn(line, ids)
		for id := range ids {
			for _, ac := range acs {
				want := regexp.MustCompile(CriterionPattern(id, ac)).MatchString(line)
				if got[id+" "+ac] != want {
					t.Logf("line %q: %s %s found %v, pattern %v", line, id, ac, got[id+" "+ac], want)
					return false
				}
			}
		}
		return true
	}
	if err := quick.Check(f, &quick.Config{MaxCount: 20000, Values: gen}); err != nil {
		t.Error(err)
	}
	for _, line := range []string{"T-1 AC-1", "T-1 AC-10", "XT-1 AC-1", "T-12 AC-1", "T-1 AC-1x", "T-1  AC-1", "T-1 AC-"} {
		if !f(line) {
			t.Errorf("line %q differs", line)
		}
	}
}
