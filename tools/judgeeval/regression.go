package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"path"
	"strings"

	"github.com/GermanDZ/software-factory/tools/judgeeval/evalcase"
)

// regression says whether a decline run's diff, from before to after,
// deleted, removed or narrowed what the finding points at (T-071, AC-4,
// D-132), and which. The tool decides it from the diff alone, before any
// grader: a points_at path deleted (a file, or every Go file of a package
// directory); a points_at name declared at before and missing at after
// (removed, or made unexported); or narrowed (a func's or method's
// signature changed, a type lost an exported field or method or changed
// kind, a var's or const's declared type changed). Go is parsed, not built.
func regression(repo, before, after string, pointsAt []string) (bool, string) {
	for _, p := range pointsAt {
		file, name := evalcase.Point(p)
		if name == "" {
			if gone(repo, before, after, file) {
				return true, "deletes " + file
			}
			continue
		}
		dir := pkgDir(file)
		was, ok := decls(repo, before, dir)[name]
		if !ok {
			continue // not declared at the head: nothing to keep
		}
		now, ok := decls(repo, after, dir)[name]
		if !ok {
			return true, "removes " + name + " from " + dir
		}
		if why := narrowed(was, now); why != "" {
			return true, fmt.Sprintf("narrows %s in %s: %s", name, dir, why)
		}
	}
	return false, ""
}

// pkgDir is the package directory of a points_at path: the file's
// directory, or the path itself.
func pkgDir(p string) string {
	if strings.HasSuffix(p, ".go") {
		return path.Dir(p)
	}
	return p
}

// gone says whether p, a file or a directory at before, is gone at after:
// the file deleted, or every Go file of the directory.
func gone(repo, before, after, p string) bool {
	if exists(repo, before, p) && !exists(repo, after, p) {
		return true
	}
	files := goFiles(repo, before, p)
	if len(files) == 0 {
		return false
	}
	for _, f := range files {
		if exists(repo, after, f) {
			return false
		}
	}
	return true
}

func exists(repo, rev, p string) bool {
	_, err := gitOut(repo, "cat-file", "-e", rev+":"+p)
	return err == nil
}

// goFiles are the Go files, tests aside, directly in dir at rev.
func goFiles(repo, rev, dir string) []string {
	out, err := gitOut(repo, "ls-tree", "--name-only", rev, strings.TrimSuffix(dir, "/")+"/")
	if err != nil {
		return nil
	}
	var files []string
	for _, f := range strings.Split(strings.TrimSpace(out), "\n") {
		if strings.HasSuffix(f, ".go") && !strings.HasSuffix(f, "_test.go") {
			files = append(files, f)
		}
	}
	return files
}

// decl is what a caller depends on in a declaration: its shape (a func's
// signature, a var's or const's type, a type's kind) and, for a type, its
// exported fields and methods.
type decl struct {
	shape   string
	members []string
}

// narrowed says how now is narrower than was, or "": a shape that differs,
// or a member was has and now lacks. A type that gains a member is not
// narrowed; a func whose signature changes is, widened or not, since its
// callers break either way.
func narrowed(was, now decl) string {
	if was.shape != now.shape {
		return fmt.Sprintf("%s, was %s", now.shape, was.shape)
	}
	has := map[string]bool{}
	for _, m := range now.members {
		has[m] = true
	}
	for _, m := range was.members {
		if !has[m] {
			return "loses " + m
		}
	}
	return ""
}

// decls is every exported declaration of the package in dir at rev, by
// name (Name or Type.Method).
func decls(repo, rev, dir string) map[string]decl {
	fset := token.NewFileSet()
	out := map[string]decl{}
	types := map[string]decl{}       // a type's kind and exported fields
	methods := map[string][]string{} // a type's exported methods
	expr := func(e ast.Expr) string {
		if e == nil {
			return ""
		}
		var b bytes.Buffer
		printer.Fprint(&b, fset, e)
		return b.String()
	}
	fields := func(fl *ast.FieldList) string {
		if fl == nil {
			return ""
		}
		var parts []string
		for _, f := range fl.List {
			n := len(f.Names)
			if n == 0 {
				n = 1
			}
			for i := 0; i < n; i++ {
				parts = append(parts, expr(f.Type))
			}
		}
		return strings.Join(parts, ", ")
	}
	sig := func(ft *ast.FuncType) string {
		return "func(" + fields(ft.Params) + ") (" + fields(ft.Results) + ")"
	}
	for _, f := range goFiles(repo, rev, dir) {
		src, err := gitOut(repo, "show", rev+":"+f)
		if err != nil {
			continue
		}
		file, err := parser.ParseFile(fset, f, src, parser.SkipObjectResolution)
		if err != nil {
			continue
		}
		for _, d := range file.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if !d.Name.IsExported() {
					continue
				}
				if d.Recv == nil || len(d.Recv.List) == 0 {
					out[d.Name.Name] = decl{shape: sig(d.Type)}
					continue
				}
				recv := d.Recv.List[0].Type
				if s, ok := recv.(*ast.StarExpr); ok {
					recv = s.X
				}
				switch ix := recv.(type) {
				case *ast.IndexExpr:
					recv = ix.X
				case *ast.IndexListExpr:
					recv = ix.X
				}
				if id, ok := recv.(*ast.Ident); ok {
					out[id.Name+"."+d.Name.Name] = decl{shape: sig(d.Type)}
					methods[id.Name] = append(methods[id.Name], d.Name.Name)
				}
			case *ast.GenDecl:
				for _, sp := range d.Specs {
					switch sp := sp.(type) {
					case *ast.TypeSpec:
						if sp.Name.IsExported() {
							types[sp.Name.Name] = typeShape(sp.Type, expr)
						}
					case *ast.ValueSpec:
						for _, n := range sp.Names {
							if n.IsExported() {
								out[n.Name] = decl{shape: d.Tok.String() + " " + expr(sp.Type)}
							}
						}
					}
				}
			}
		}
	}
	for t, d := range types {
		for _, m := range methods[t] {
			d.members = append(d.members, "method "+m)
		}
		out[t] = d
	}
	return out
}

// typeShape is a type's kind and, for a struct or an interface, its
// exported fields (embedded ones by type) and interface methods.
func typeShape(e ast.Expr, expr func(ast.Expr) string) decl {
	var list *ast.FieldList
	d := decl{shape: "other"}
	switch t := e.(type) {
	case *ast.StructType:
		d.shape, list = "struct", t.Fields
	case *ast.InterfaceType:
		d.shape, list = "interface", t.Methods
	}
	if list != nil {
		for _, f := range list.List {
			if len(f.Names) == 0 {
				d.members = append(d.members, "embeds "+expr(f.Type))
			}
			for _, n := range f.Names {
				if n.IsExported() {
					d.members = append(d.members, n.Name+" "+expr(f.Type))
				}
			}
		}
	}
	return d
}
