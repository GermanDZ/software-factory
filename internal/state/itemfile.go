package state

import (
	"path"
	"strconv"
	"strings"

	"github.com/GermanDZ/software-factory/internal/items"
)

// itemDir is the items directory as git names it: ./x is x.
func (e *Engine) itemDir() string {
	return path.Clean(strings.Trim(e.Adapter.ItemsDir, "/"))
}

// dirTree is the object id of the items directory at ref, "" when it has
// none; an error when git fails.
func (e *Engine) dirTree(ref string) (string, error) {
	return e.blob(ref + ":" + e.itemDir())
}

// ItemFiles are the paths of every top-level file under the items
// directory at ref whose name gives id, <ID>.md or <ID>-<slug>.md, sorted
// (T-141, D-208). Read through the engine's cat-file and memoised per tree,
// so the overlay, the spec check and the brief share one read and no git
// process starts.
func (e *Engine) ItemFiles(ref, id string) []string {
	fs, _ := e.itemFiles(ref, id)
	return fs
}

// itemFiles is ItemFiles with git's error.
func (e *Engine) itemFiles(ref, id string) ([]string, error) {
	tree, err := e.dirTree(ref)
	if err != nil || tree == "" {
		return nil, err
	}
	byID, ok := e.itemNames[tree]
	if !ok {
		entries, _, err := e.cat.Tree(tree)
		if err != nil {
			return nil, err
		}
		var names []string
		for _, en := range entries {
			if strings.TrimLeft(en.Mode, "0") != "40000" {
				names = append(names, en.Name)
			}
		}
		byID = items.Names(names)
		if e.itemNames == nil {
			e.itemNames = map[string]map[string][]string{}
		}
		e.itemNames[tree] = byID
	}
	var out []string
	for _, n := range byID[id] {
		out = append(out, e.itemDir()+"/"+n)
	}
	return out, nil
}

// ItemFile is id's one file at ref; false when ref holds none, or more
// than one, which the engine never picks between (D-208 §3).
func (e *Engine) ItemFile(ref, id string) (string, bool) {
	fs := e.ItemFiles(ref, id)
	if len(fs) != 1 {
		return "", false
	}
	return fs[0], true
}

// ItemPath is id's file at ref; with none there, the name an item of id
// would have, <items_dir>/<ID>.md, for a read that then finds nothing. With
// two or more it is a path under the item's own directory that holds no
// file, so a read finds nothing and never takes one of them (D-208 §3).
func (e *Engine) ItemPath(ref, id string) string {
	fs := e.ItemFiles(ref, id)
	switch len(fs) {
	case 0:
		return e.Adapter.ItemsDir + "/" + id + ".md"
	case 1:
		return fs[0]
	}
	return e.Adapter.ItemsDir + "/" + id + "/" + id + ".md: " + strconv.Itoa(len(fs)) + " files"
}

// sameFiles: ref a and ref b hold the same files of id, by path and blob.
// A read git fails is not the same.
func (e *Engine) sameFiles(a, b, id string) bool {
	fa, err1 := e.itemFiles(a, id)
	fb, err2 := e.itemFiles(b, id)
	if err1 != nil || err2 != nil || len(fa) != len(fb) {
		return false
	}
	for i := range fa {
		if fa[i] != fb[i] {
			return false
		}
		x, err1 := e.blob(a + ":" + fa[i])
		y, err2 := e.blob(b + ":" + fb[i])
		if err1 != nil || err2 != nil || x != y {
			return false
		}
	}
	return true
}
