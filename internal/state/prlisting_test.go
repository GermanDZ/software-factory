package state

import (
	"errors"
	"fmt"
	"math/rand"
	"reflect"
	"testing"
	"testing/quick"
)

// forgePRs is a forge's pull requests, newest first, over six head
// branches, and the bound its listing stops at.
type forgePRs struct {
	PRs   []PR
	Limit int
}

var forgeHeads = []string{"b0", "b1", "b2", "b3", "b4", "b5"}

func (forgePRs) Generate(r *rand.Rand, size int) reflect.Value {
	n := r.Intn(size + 1)
	f := forgePRs{Limit: 1 + r.Intn(size+1)}
	states := []string{"OPEN", "MERGED", "CLOSED"}
	for i := 0; i < n; i++ {
		num := n - i // newest first
		f.PRs = append(f.PRs, PR{Number: num, State: states[r.Intn(3)], URL: fmt.Sprintf("u/%d", num), HeadRefOid: fmt.Sprintf("%x", r.Int63()), HeadRefName: forgeHeads[r.Intn(5)]})
	}
	return reflect.ValueOf(f)
}

// one is the forge's per-branch answer: the newest pull request on head,
// as gh pr list --head <head> --limit 1 gives it.
func (f forgePRs) one(head string) (*PR, error) {
	for i := range f.PRs {
		if f.PRs[i].HeadRefName == head {
			pr := f.PRs[i]
			return &pr, nil
		}
	}
	return nil, nil
}

// list is the forge's listing, stopped at the bound.
func (f forgePRs) list() ([]PR, bool, error) {
	prs := f.PRs
	if len(prs) >= f.Limit {
		prs = prs[:f.Limit]
	}
	return append([]PR(nil), prs...), len(prs) < f.Limit, nil
}

func TestLookupPRFromListing(t *testing.T) {
	t.Parallel()

	t.Run("T-122 AC-1: every branch's pull request read through the one listing is the one its own lookup gives, and only branches the bounded listing misses are asked on their own", func(t *testing.T) {
		t.Parallel()
		prop := func(f forgePRs) bool {
			var asked []string
			listings := 0
			listed := &Engine{
				LookupPR: func(b string) (*PR, error) { asked = append(asked, b); return f.one(b) },
				ListPRs:  func() ([]PR, bool, error) { listings++; return f.list() },
			}
			alone := &Engine{LookupPR: f.one}
			prs, complete, _ := f.list()
			for _, b := range append(forgeHeads, forgeHeads...) { // each twice
				got, err1 := listed.lookupPR(b)
				want, err2 := alone.lookupPR(b)
				if err1 != nil || err2 != nil || (got == nil) != (want == nil) || (got != nil && (got.Number != want.Number || got.State != want.State || got.HeadRefOid != want.HeadRefOid || got.URL != want.URL)) {
					t.Logf("%s: listing %+v, own %+v", b, got, want)
					return false
				}
			}
			if listings != 1 {
				t.Logf("%d listings, want 1", listings)
				return false
			}
			var wantAsked []string
			for _, b := range forgeHeads {
				inList := false
				for _, p := range prs {
					inList = inList || p.HeadRefName == b
				}
				if !inList && !complete {
					wantAsked = append(wantAsked, b)
				}
			}
			if !reflect.DeepEqual(asked, wantAsked) {
				t.Logf("asked %v, want %v", asked, wantAsked)
				return false
			}
			return true
		}
		if err := quick.Check(prop, &quick.Config{MaxCount: 500}); err != nil {
			t.Error(err)
		}
	})

	t.Run("T-122 AC-4: a failed listing fails every branch with its error and asks none on its own", func(t *testing.T) {
		t.Parallel()
		boom := errors.New("rate limited")
		asked := 0
		e := &Engine{
			LookupPR: func(string) (*PR, error) { asked++; return &PR{State: "OPEN"}, nil },
			ListPRs:  func() ([]PR, bool, error) { return nil, false, boom },
		}
		for _, b := range forgeHeads {
			if pr, err := e.lookupPR(b); !errors.Is(err, boom) || pr != nil {
				t.Errorf("%s: got %+v, %v; want the listing's error", b, pr, err)
			}
		}
		if asked != 0 {
			t.Errorf("%d branches asked on their own after the listing failed", asked)
		}
	})

	t.Run("T-122: a listing whose entries do not name their head branch answers for none, so each branch is asked on its own", func(t *testing.T) {
		t.Parallel()
		asked := 0
		e := &Engine{
			LookupPR: func(string) (*PR, error) { asked++; return &PR{Number: 9, State: "MERGED"}, nil },
			ListPRs:  func() ([]PR, bool, error) { return []PR{{Number: 9, State: "MERGED"}}, true, nil },
		}
		if pr, err := e.lookupPR("b0"); err != nil || pr == nil || pr.Number != 9 || asked != 1 {
			t.Errorf("got %+v, %v after %d own lookups; want #9 from its own lookup", pr, err, asked)
		}
	})
}
