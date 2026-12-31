package tools

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/items"
)

// templates are the built-in item, plan and decision templates. item.md is
// a copy of this repository's docs/work-items/_TEMPLATE.md, used when the
// base holds none in the items directory.
//
//go:embed templates/*.md
var templates embed.FS

// newFile is the built-in new <kind> <ID> [<title>]: one file from a
// template, written into the checkout factory runs in, never over a file
// that is there and never committed (D-018 §5).
type newFile struct{}

func (newFile) Name() string   { return "new" }
func (newFile) Source() Source { return BuiltIn }
func (newFile) Args() Args {
	return Args{Check: checkNew, Usage: "item|plan|decision <ID> [<title>]", State: true,
		Summary: "writes an item, a plan or a decision from its template into this checkout, never committing it"}
}

// decisionRe is what a decision id looks like.
var decisionRe = regexp.MustCompile(`^D-\d+$`)

// checkNew takes a kind, an id of that kind's shape and an optional
// one-line title, and names the id.
func checkNew(args []string) (string, error) {
	if len(args) < 2 || len(args) > 3 {
		return "", errors.New("new takes a kind, an id and an optional title")
	}
	kind, id := args[0], args[1]
	switch kind {
	case "item", "plan":
		if !IDRe.MatchString(id) {
			return "", fmt.Errorf("%q is not a work item id (want e.g. T-12)", id)
		}
	case "decision":
		if !decisionRe.MatchString(id) {
			return "", fmt.Errorf("%q is not a decision id (want e.g. D-12)", id)
		}
	default:
		return "", fmt.Errorf("%q is not item, plan or decision", kind)
	}
	if len(args) == 3 && strings.ContainsAny(args[2], "\r\n") {
		return "", errors.New("the title is one line")
	}
	return id, nil
}

// Run writes the file and prints its path. An item must be one the engine
// does not know, a plan's item one it does; a decision needs the adapter's
// decisions to be a directory.
func (newFile) Run(env Env) error {
	kind, id, title := env.Args[0], env.Args[1], ""
	if len(env.Args) == 3 {
		title = env.Args[2]
	}
	a := env.Engine.Adapter
	known := env.State.ID != ""
	var rel string
	var body []byte
	var err error
	switch kind {
	case "item":
		if known {
			return fmt.Errorf("%s is already a work item", id)
		}
		// One id, one file (D-208 §3): any file of the id here, under
		// either name, is refused.
		if fs, err := items.FileIn(filepath.Join(env.Here, filepath.FromSlash(a.ItemsDir)), id); err != nil {
			return err
		} else if len(fs) > 0 {
			return fmt.Errorf("%s already has a file: %s", id, strings.Join(fs, ", "))
		}
		rel = newItemPath(a, id, title)
		body, err = newItem(env, id, title)
	case "plan":
		if !known {
			return fmt.Errorf("no work item %s in %s", id, a.ItemsDir)
		}
		if title == "" {
			title = env.State.Title
		}
		rel = path.Join(a.ItemsDir, id, "plan.md")
		body, err = fromTemplate("plan.md", id, title)
	case "decision":
		switch {
		case a.Decisions == "":
			return errors.New("the adapter names no decisions directory")
		case strings.HasSuffix(a.Decisions, ".md"):
			return fmt.Errorf("decisions are one file, %s: append a `## D-NNN` heading to it by hand", a.Decisions)
		}
		if title == "" {
			title = "the call in one line"
		}
		rel = path.Join(a.Decisions, id+".md")
		body, err = fromTemplate("decision.md", id, title)
	}
	if err != nil {
		return err
	}
	p := filepath.Join(env.Here, filepath.FromSlash(rel))
	if _, err := os.Lstat(p); err == nil {
		return fmt.Errorf("%s exists; it is left as it is", p)
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(body); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	_, err = fmt.Fprintln(env.Stdout, p)
	return err
}

// newItemPath is a new item's file, in the form the adapter's item_file
// names it.
func newItemPath(a *adapter.Adapter, id, title string) string {
	if slug := items.Slug(title); a.ItemFile == adapter.ItemFileSlug && slug != "" {
		return path.Join(a.ItemsDir, id+"-"+slug+".md")
	}
	return path.Join(a.ItemsDir, id+".md")
}

// fromTemplate is the built-in template name with the id, title and today's
// date filled in.
func fromTemplate(name, id, title string) ([]byte, error) {
	t, err := template.ParseFS(templates, "templates/"+name)
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	err = t.Execute(&b, struct{ ID, Title, Date string }{id, title, time.Now().Format("2006-01-02")})
	return b.Bytes(), err
}

// newItem is the item template, the base's <items_dir>/_TEMPLATE.md or
// else the built-in one, made into item id: every whole-word occurrence of
// the template's own id becomes id; in the frontmatter, id and status
// become id and pending, and title the title when one is given, which also
// replaces the "# <id>:" heading's text. The result must parse and carry
// the id.
func newItem(env Env, id, title string) ([]byte, error) {
	a := env.Engine.Adapter
	tpl, err := git(env.Root, "show", a.Base+":"+path.Join(a.ItemsDir, "_TEMPLATE.md"))
	if err != nil {
		if tpl, err = templates.ReadFile("templates/item.md"); err != nil {
			return nil, err
		}
	}
	tpl = bytes.ReplaceAll(tpl, []byte("\r\n"), []byte("\n"))
	// The template's own id, read from its frontmatter alone: a template
	// whose status is a placeholder is not an item, but its id is still
	// replaced (BUG-042).
	var own struct {
		ID string `yaml:"id"`
	}
	if _, err := items.Frontmatter(tpl, &own); err == nil && own.ID != "" {
		tpl = regexp.MustCompile(`\b`+regexp.QuoteMeta(own.ID)+`\b`).ReplaceAll(tpl, []byte(id))
	}
	var quoted string
	if title != "" {
		q, err := yaml.Marshal(title)
		if err != nil {
			return nil, err
		}
		quoted = strings.TrimSuffix(string(q), "\n")
	}
	lines := strings.Split(string(tpl), "\n")
	inFront := len(lines) > 0 && lines[0] == "---"
	for i := 1; i < len(lines); i++ {
		l := lines[i]
		switch {
		case inFront && l == "---":
			inFront = false
		case inFront && strings.HasPrefix(l, "id:"):
			lines[i] = "id: " + id
		case inFront && strings.HasPrefix(l, "status:"):
			lines[i] = "status: pending"
		case inFront && title != "" && strings.HasPrefix(l, "title:"):
			lines[i] = "title: " + quoted
		case !inFront && title != "" && strings.HasPrefix(l, "# "+id+":"):
			lines[i] = "# " + id + ": " + title
		}
	}
	out := []byte(strings.Join(lines, "\n"))
	it, err := items.Parse(out)
	if err != nil {
		return nil, fmt.Errorf("the item template does not make a work item: %w", err)
	}
	if it.ID != id {
		return nil, fmt.Errorf("the item template makes id %q, not %s", it.ID, id)
	}
	return out, nil
}
