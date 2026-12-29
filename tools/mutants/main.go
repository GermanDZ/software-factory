// Command mutants is this repository's commands.mutants (T-120, D-214):
// it reads the Go lines the branch added against -base, outside test
// files, and writes into -out one unified patch per mutant, at most -max,
// each flipping one binary operator, true or false, or 0 or 1 on one added line, so factory evidence
// can run each criterion's tests against it (D-213).
//
// go/parser reads each file, so only a binary expression's operator is
// flipped (never a pointer's *), and strings and comments never are. The operators are those
// unclebob/mutator uses for Go: + and -, * to /, < and <=, > and >=, ==
// and !=, && and ||, true and false, 0 and 1. A mutant that does not
// compile is the evidence's to leave out (it does not build).
//
// It uses the standard library alone, so a test can copy it into a
// fixture module.
package main

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

func main() {
	base := flag.String("base", "", "the commit the branch's changed lines are read against")
	limit := flag.Int("max", 10, "the most mutants written")
	out := flag.String("out", "", "the directory the patches are written into")
	flag.Parse()
	if *base == "" || *out == "" || *limit < 1 || flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "usage: mutants -base <commit> -max <n> -out <dir>")
		os.Exit(2)
	}
	n, err := run(".", *base, *limit, *out)
	if err != nil {
		fmt.Fprintln(os.Stderr, "mutants:", err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "mutants: wrote %d\n", n)
}

// site is one token that can be mutated: its file, its 1-based line, its
// byte column in that line, and the text it is and becomes.
type site struct {
	file     string
	line     int
	col, off int
	old, new string
}

// run writes at most limit patches into out for the sites on the lines
// dir's working tree adds against base, and returns how many it wrote.
func run(dir, base string, limit int, out string) (int, error) {
	if strings.HasPrefix(base, "-") {
		return 0, fmt.Errorf("base %q is not a commit", base)
	}
	cmd := exec.Command("git", "-c", "core.hooksPath=/dev/null", "diff", "-U0", "--no-color", "--no-ext-diff", "-M", "--src-prefix=a/", "--dst-prefix=b/",
		base, "--", "*.go", ":(exclude)*_test.go")
	cmd.Dir = dir
	diff, err := cmd.Output()
	if err != nil {
		return 0, fmt.Errorf("git diff %s: %w", base, err)
	}
	files, added := addedLines(diff)
	var sites []site
	for _, f := range files {
		src, err := os.ReadFile(filepath.Join(dir, f))
		if err != nil {
			return 0, err
		}
		sites = append(sites, sitesIn(f, src, added[f])...)
	}
	picked := sample(sites, limit)
	for i, s := range picked {
		src, err := os.ReadFile(filepath.Join(dir, s.file))
		if err != nil {
			return i, err
		}
		name := filepath.Join(out, fmt.Sprintf("%03d.patch", i+1))
		if err := os.WriteFile(name, []byte(patch(s, src)), 0o644); err != nil {
			return i, err
		}
	}
	return len(picked), nil
}

var hunkRe = regexp.MustCompile(`^@@ -\d+(?:,\d+)? \+(\d+)(?:,(\d+))? @@`)

// addedLines reads a -U0 diff: the files with added lines, in the diff's
// order, and each one's added line numbers.
func addedLines(diff []byte) (files []string, added map[string]map[int]bool) {
	added = map[string]map[int]bool{}
	cur := ""
	sc := bufio.NewScanner(bytes.NewReader(diff))
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	for sc.Scan() {
		l := sc.Text()
		switch {
		case strings.HasPrefix(l, "+++ "):
			cur = ""
			if p, ok := strings.CutPrefix(l, "+++ b/"); ok {
				cur = p
			}
		case strings.HasPrefix(l, "@@ ") && cur != "":
			m := hunkRe.FindStringSubmatch(l)
			if m == nil {
				continue
			}
			start, _ := strconv.Atoi(m[1])
			count := 1
			if m[2] != "" {
				count, _ = strconv.Atoi(m[2])
			}
			if count == 0 {
				continue
			}
			if added[cur] == nil {
				added[cur] = map[int]bool{}
				files = append(files, cur)
			}
			for n := start; n < start+count; n++ {
				added[cur][n] = true
			}
		}
	}
	return files, added
}

// flips are the binary operators and what each becomes.
var flips = map[token.Token]string{
	token.ADD:  "-",
	token.SUB:  "+",
	token.MUL:  "/",
	token.LSS:  "<=",
	token.LEQ:  "<",
	token.GTR:  ">=",
	token.GEQ:  ">",
	token.EQL:  "!=",
	token.NEQ:  "==",
	token.LAND: "||",
	token.LOR:  "&&",
}

// words are the identifiers and integer literals that flip.
var words = map[string]string{"true": "false", "false": "true", "0": "1", "1": "0"}

// sitesIn is every site of src (file f) on a line in lines, in file
// order: the operator of a binary expression, an identifier true or false,
// an integer literal 0 or 1. A file go/parser cannot read has none.
func sitesIn(f string, src []byte, lines map[int]bool) []site {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, f, src, parser.SkipObjectResolution)
	if err != nil {
		return nil
	}
	var out []site
	add := func(pos token.Pos, old, new string) {
		p := fset.PositionFor(pos, false) // the file's own lines, never a //line directive's
		if lines[p.Line] {
			out = append(out, site{file: f, line: p.Line, col: p.Column - 1, off: p.Offset, old: old, new: new})
		}
	}
	ast.Inspect(file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.BinaryExpr:
			if w, ok := flips[n.Op]; ok {
				add(n.OpPos, n.Op.String(), w)
			}
		case *ast.Ident:
			if w, ok := words[n.Name]; ok {
				add(n.Pos(), n.Name, w)
			}
		case *ast.BasicLit:
			if w, ok := words[n.Value]; ok && n.Kind == token.INT {
				add(n.Pos(), n.Value, w)
			}
		}
		return true
	})
	sort.Slice(out, func(a, b int) bool { return out[a].off < out[b].off })
	return out
}

// sample keeps limit of sites spread evenly, in their order.
func sample(sites []site, limit int) []site {
	n := len(sites)
	if n <= limit {
		return sites
	}
	out := make([]site, 0, limit)
	for i := 0; i < limit; i++ {
		out = append(out, sites[i*n/limit])
	}
	return out
}

// context is how many unchanged lines a hunk shows on each side, so git
// apply takes it without --unidiff-zero.
const context = 3

// patch is the unified diff of src (s.file) with s applied: one hunk of
// the mutated line and up to three lines on each side.
func patch(s site, src []byte) string {
	text := string(src)
	noEOL := !strings.HasSuffix(text, "\n")
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	i := s.line - 1
	from, to := max(0, i-context), min(len(lines), i+context+1)
	var b strings.Builder
	fmt.Fprintf(&b, "diff --git a/%s b/%s\n--- a/%s\n+++ b/%s\n", s.file, s.file, s.file, s.file)
	n := to - from
	fmt.Fprintf(&b, "@@ -%d,%d +%d,%d @@\n", from+1, n, from+1, n)
	mark := func(k int) {
		if noEOL && k == len(lines)-1 {
			b.WriteString("\\ No newline at end of file\n")
		}
	}
	for k := from; k < to; k++ {
		if k != i {
			b.WriteString(" " + lines[k] + "\n")
			mark(k)
			continue
		}
		l := lines[k]
		b.WriteString("-" + l + "\n")
		mark(k)
		b.WriteString("+" + l[:s.col] + s.new + l[s.col+len(s.old):] + "\n")
		mark(k)
	}
	return b.String()
}
