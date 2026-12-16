package adapter

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/GermanDZ/software-factory/internal/items"
)

const itemBaseOK = "item_base:\n  field: group\n  ref: \"origin/integration/{value}\"\n  pattern: '^[a-z0-9-]+$'\n  create_from: origin/main\n"

func TestItemBaseParse(t *testing.T) {
	t.Parallel()
	a, err := Parse([]byte(itemBaseOK), "f")
	if err != nil || a.ItemBase == nil || a.ItemBase.Field != "group" || a.ItemBase.CreateFrom != "origin/main" {
		t.Fatalf("a valid item_base: %+v, %v", a.ItemBase, err)
	}
	for _, c := range []struct{ yaml, want string }{
		{strings.Replace(itemBaseOK, "field: group", "field: Group", 1), "lower-case"},
		{strings.Replace(itemBaseOK, "field: group", "field: status", 1), "item's own field"},
		{strings.Replace(itemBaseOK, "{value}\"", "x\"", 1), "{value} once"},
		{strings.Replace(itemBaseOK, "{value}\"", "{value}/{value}\"", 1), "{value} once"},
		{strings.Replace(itemBaseOK, "origin/integration", "upstream/integration", 1), "start with origin/"},
		{strings.Replace(itemBaseOK, "'^[a-z0-9-]+$'", "''", 1), "pattern is empty"},
		{strings.Replace(itemBaseOK, "'^[a-z0-9-]+$'", "'('", 1), "does not compile"},
		{strings.Replace(itemBaseOK, "create_from: origin/main", "create_from: --x", 1), "not a ref"},
	} {
		if _, err := Parse([]byte(c.yaml), "f"); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("want an error with %q, got %v for\n%s", c.want, err, c.yaml)
		}
	}
}

func TestItemFieldsAreTheItemsOwn(t *testing.T) {
	t.Parallel()
	var names []string
	ty := reflect.TypeOf(items.Item{})
	for i := 0; i < ty.NumField(); i++ {
		if n, _, _ := strings.Cut(ty.Field(i).Tag.Get("yaml"), ","); n != "" {
			names = append(names, n)
		}
	}
	if !slices.Equal(names, ItemFields) {
		t.Errorf("ItemFields %v, items.Item's yaml names %v", ItemFields, names)
	}
}

func TestGroupRef(t *testing.T) {
	t.Parallel()
	a, err := Parse([]byte(itemBaseOK), "f")
	if err != nil {
		t.Fatal(err)
	}
	a.Base, a.Home = "refs/remotes/origin/main", "refs/remotes/origin/main"
	if got, err := a.GroupRef("billing-export"); err != nil || got != "refs/remotes/origin/integration/billing-export" {
		t.Errorf("GroupRef: %q, %v", got, err)
	}
	if _, err := a.GroupRef("Bad Value"); err == nil || !strings.Contains(err.Error(), "pattern") {
		t.Errorf("a value failing the pattern: %v", err)
	}
	// An engine on the group's own ref (a sub-engine's adapter, merge's
	// fresh engine) still reads its group (code review, T-140).
	g := *a
	g.Base = "refs/remotes/origin/integration/billing-export"
	if _, err := g.GroupRef("billing-export"); err != nil {
		t.Errorf("GroupRef on the group's own engine: %v", err)
	}
	a.ItemBase.Ref, a.ItemBase.Pattern = "origin/{value}", "^.+$"
	// Under a base: hop the default branch is refused too, and origin/HEAD.
	h := *a
	h.Base, h.Home, h.Default = "refs/remotes/origin/dev", "refs/remotes/origin/dev", "refs/remotes/origin/main"
	for _, v := range []string{"main", "HEAD", "dev"} {
		if _, err := h.GroupRef(v); err == nil {
			t.Errorf("GroupRef(%q) under a hop should be refused", v)
		}
	}
	for _, v := range []string{"main", "a..b", "x.lock", "a b", "a/", "a~b"} {
		if _, err := a.GroupRef(v); err == nil {
			t.Errorf("GroupRef(%q) should be refused", v)
		}
	}
}

// The hop's adapter keeps the default branch's item_base, never its own
// (D-010 §2, T-140).
func TestItemBaseFromTheDefaultBranch(t *testing.T) {
	t.Parallel()
	def := []byte("base: origin/dev\n" + itemBaseOK)
	hop := []byte(strings.Replace(itemBaseOK, "^[a-z0-9-]+$", "^.*$", 1))
	a, err := fromDefault(def, "origin/main", func(string) (string, error) { return "refs/remotes/origin/dev", nil },
		func(string) ([]byte, bool) { return hop, true })
	if err != nil {
		t.Fatal(err)
	}
	if a.ItemBase == nil || a.ItemBase.Pattern != "^[a-z0-9-]+$" {
		t.Errorf("want the default branch's item_base, got %+v", a.ItemBase)
	}
	a, err = fromDefault([]byte("base: origin/dev\n"), "origin/main", func(string) (string, error) { return "refs/remotes/origin/dev", nil },
		func(string) ([]byte, bool) { return hop, true })
	if err != nil || a.ItemBase != nil {
		t.Errorf("an item_base on the hop alone must not be read: %+v, %v", a.ItemBase, err)
	}
}
