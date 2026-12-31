package state

import (
	"fmt"

	"github.com/GermanDZ/software-factory/internal/adapter"
)

// home is the default base's full ref: the base every item reads without
// a group of its own (T-140).
func (e *Engine) home() string {
	if e.Adapter.Home != "" {
		return e.Adapter.Home
	}
	return e.Adapter.Base
}

// ItemBase is the full ref the item id reads against, branches from, gates
// against and opens its pull request into (T-140, D-207 §3): the default
// base for an item with no item_base field, or in a repository whose
// adapter names no item_base; else the group's ref the field's value
// fills. err says why a value names no base (it fails the pattern, it
// makes no ref name, it makes the default branch): the item then reads
// unready, never the default base. note is set when the group's ref is not
// on the remote, and base is then the default base; create says the ref
// must be made (claim makes it).
func (e *Engine) ItemBase(id string) (base, note string, err error) {
	base, _, note, err = e.itemBase(id)
	return base, note, err
}

// GroupRef is the item's group ref, full, whether or not the remote holds
// it yet; "" for an item with no group. err as ItemBase's.
func (e *Engine) GroupRef(id string) (string, error) {
	_, group, _, err := e.itemBase(id)
	return group, err
}

func (e *Engine) itemBase(id string) (base, group, note string, err error) {
	ib := e.Adapter.ItemBase
	if ib == nil {
		return e.home(), "", "", nil
	}
	it, ok := e.Items[id]
	if !ok {
		return e.home(), "", "", nil
	}
	v, ok, ferr := it.Field(ib.Field)
	if ferr != nil {
		return "", "", "", ferr
	}
	if !ok || v == "" {
		return e.home(), "", "", nil
	}
	full, gerr := e.Adapter.GroupRef(v)
	if gerr != nil {
		return "", "", "", fmt.Errorf("%s: %q %v", ib.Field, v, gerr)
	}
	if _, ok := e.commit(full); !ok {
		return e.home(), full, fmt.Sprintf("%s %s: %s is not on the remote; read against %s", ib.Field, v, adapter.Short(full), adapter.Short(e.home())), nil
	}
	return full, full, "", nil
}

// For is the engine whose base is the item's own (T-140): the engine
// itself for an item of its base, else a sub-engine on the group's ref,
// built once per command on the same refs listing and git cat-file, its
// pull requests read through this engine's one listing. A sub-engine never
// dispatches again.
func (e *Engine) For(id string) (*Engine, error) {
	if e.parent != nil || e.Adapter.ItemBase == nil {
		return e, nil
	}
	base, note, err := e.ItemBase(id)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", id, err)
	}
	if note != "" {
		// A tool never falls back to the default base: it would ship a
		// group item straight into it (D-207 §3).
		return nil, fmt.Errorf("%s: %s; fetch it, or run factory claim %s to make it", id, note, id)
	}
	return e.sub(base, id)
}

// sub is the engine on base, which is e itself when base is e's.
func (e *Engine) sub(base, id string) (*Engine, error) {
	if base == e.Adapter.Base {
		return e, nil
	}
	s, ok := e.subs[base]
	if !ok {
		c := *e.Adapter
		c.Base, c.Home = base, e.home()
		var err error
		if s, err = load(e.Root, &c, e.LookupPR, e.ListPRs, e.cat, e.refs); err != nil {
			return nil, err
		}
		s.parent, s.LookupThreads, s.LookupDiscussions = e, e.LookupThreads, e.LookupDiscussions
		if e.subs == nil {
			e.subs = map[string]*Engine{}
		}
		e.subs[base] = s
	}
	// An item filed on the default branch after the group's branch was
	// made: the group's branch holds no copy, and its base copy is not done.
	if _, ok := s.Items[id]; !ok {
		if it, ok := e.Items[id]; ok {
			s.Items[id] = it
		}
	}
	return s, nil
}

// Of derives one item's state, against the item's own base (T-140): an
// item whose item_base field names no base reads unready with a note
// naming the field and the value (D-207 §3).
func (e *Engine) Of(id string) (State, error) {
	if e.parent != nil || e.Adapter.ItemBase == nil {
		return e.of(id)
	}
	if _, ok := e.Decisions[id]; ok {
		return e.of(id)
	}
	if _, ok := e.Broken[id]; ok {
		return e.of(id)
	}
	it, ok := e.Items[id]
	if !ok {
		return e.of(id)
	}
	base, note, err := e.ItemBase(id)
	if err != nil {
		_, name := e.branchFor(id)
		return State{ID: id, Title: it.Title, Priority: it.Priority, State: Unready, Next: nextStep[Unready], Branch: name,
			Notes: []string{err.Error() + ": the item names no base it can be read against"}}, nil
	}
	s, err := e.sub(base, id)
	if err != nil {
		return State{}, err
	}
	st, err := s.of(id)
	if err != nil {
		return st, err
	}
	if base != e.home() {
		st.Base = adapter.Short(base)
	}
	if note != "" && st.State != Done {
		st.Notes = append(st.Notes, note)
	}
	return st, nil
}
