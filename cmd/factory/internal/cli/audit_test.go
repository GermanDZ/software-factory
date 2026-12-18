package cli

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"testing"
	"testing/quick"

	"github.com/GermanDZ/software-factory/internal/state"
)

func auditIDs(cs []state.OwnerCall) []string {
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = c.ID
	}
	return out
}

// TestAuditSample checks D-A §1's sample as properties: it does not rest
// on the order of the calls, a smaller sample is the start of a larger
// one, and it never repeats a call or takes more than there are.
func TestAuditSample(t *testing.T) {
	t.Parallel()
	prop := func(seed uint64, size, n uint8, shuffle uint64) bool {
		calls := make([]state.OwnerCall, int(size%40))
		for i := range calls {
			calls[i] = state.OwnerCall{ID: fmt.Sprintf("D-%d", i+1)}
		}
		k := int(n%50) + 1
		a := auditIDs(auditSample(calls, k, seed))
		mixed := append([]state.OwnerCall(nil), calls...)
		rand.New(rand.NewPCG(shuffle, 1)).Shuffle(len(mixed), func(i, j int) { mixed[i], mixed[j] = mixed[j], mixed[i] })
		if !reflect.DeepEqual(a, auditIDs(auditSample(mixed, k, seed))) {
			return false
		}
		if want := min(k, len(calls)); len(a) != want {
			return false
		}
		all := auditIDs(auditSample(calls, len(calls), seed))
		if !reflect.DeepEqual(a, all[:len(a)]) {
			return false
		}
		seen := map[string]bool{}
		for _, id := range a {
			if seen[id] {
				return false
			}
			seen[id] = true
		}
		return true
	}
	if err := quick.Check(prop, nil); err != nil {
		t.Error(err)
	}
	// Two seeds over enough calls do not give the same order.
	calls := make([]state.OwnerCall, 20)
	for i := range calls {
		calls[i] = state.OwnerCall{ID: fmt.Sprintf("D-%d", i+1)}
	}
	if reflect.DeepEqual(auditIDs(auditSample(calls, 20, 1)), auditIDs(auditSample(calls, 20, 2))) {
		t.Error("seeds 1 and 2 give the same order of 20 decisions")
	}
}
