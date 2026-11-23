// Package product reads a repository's personas and journeys (T-077,
// D-140, D-141): <dir>/personas/<slug>.md and <dir>/journeys/J-<n>.md, at
// a ref, never the working tree. It stores nothing and derives no state.
package product

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/GermanDZ/software-factory/internal/gitcat"
	"github.com/GermanDZ/software-factory/internal/items"
)

// Persona is who uses the product: <dir>/personas/<id>.md.
type Persona struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Path string `json:"-"`
}

// Expectation is one E-n line of a journey, written before any walk.
type Expectation struct {
	ID   string `json:"id"`
	Kind string `json:"kind"` // outcome or experience
	Text string `json:"text"`
}

// Journey is one scripted task with its expectations: <dir>/journeys/J-<n>.md.
type Journey struct {
	ID           string        `json:"id"`
	Title        string        `json:"title"`
	Personas     []string      `json:"personas"`
	Seed         string        `json:"seed"`
	Expectations []Expectation `json:"expectations"`
	Path         string        `json:"-"`
}

// Product is what a product directory holds: its personas by id and its
// journeys, sorted by number.
type Product struct {
	Personas map[string]Persona
	Journeys []Journey
	// Found is whether the directory itself is a tree at the ref.
	Found bool
}

// Walks is how many walks a study runs of j: a walk per persona per repeat.
func (j Journey) Walks(repeats int) int { return len(j.Personas) * repeats }

// ExpectationRe is an expectation line: its id, its kind and its text, as
// items.CriterionPattern reads an AC-n.
var ExpectationRe = regexp.MustCompile(`^E-(\d+) \[(outcome|experience)\] (\S.*)$`)

var journeyRe = regexp.MustCompile(`^J-(\d+)$`)

type journeyFile struct {
	ID           string   `yaml:"id"`
	Title        string   `yaml:"title"`
	Personas     []string `yaml:"personas"`
	Seed         string   `yaml:"seed"`
	Expectations []string `yaml:"expectations"`
}

// Load reads dir's personas and journeys at ref through cat. A missing
// directory holds none; a file whose name starts with _ (a template) is
// skipped.
func Load(cat *gitcat.Reader, ref, dir string) (Product, error) {
	dir = strings.Trim(dir, "/")
	p := Product{Personas: map[string]Persona{}}
	_, found, err := cat.Tree(ref + ":" + dir)
	if err != nil {
		return Product{}, err
	}
	p.Found = found
	var faults []string
	fault := func(path, f string, args ...any) { faults = append(faults, path+": "+fmt.Sprintf(f, args...)) }

	persons, err := files(cat, ref, dir+"/personas")
	if err != nil {
		return Product{}, err
	}
	var failed []string // personas with a file that is faulty
	for _, f := range persons {
		var per Persona
		if _, err := items.Frontmatter(f.body, &struct {
			ID   *string `yaml:"id"`
			Name *string `yaml:"name"`
		}{&per.ID, &per.Name}); err != nil {
			fault(f.path, "frontmatter does not parse: %v", err)
			failed = append(failed, f.name)
			continue
		}
		per.Path = f.path
		if per.ID != f.name {
			fault(f.path, "id %q is not its file name, %q", per.ID, f.name)
			failed = append(failed, f.name)
			continue
		}
		if strings.TrimSpace(per.Name) == "" {
			fault(f.path, "no name: a persona's frontmatter names it")
		}
		p.Personas[per.ID] = per
	}

	journeys, err := files(cat, ref, dir+"/journeys")
	if err != nil {
		return Product{}, err
	}
	numbers := map[int]string{}
	for _, f := range journeys {
		var jf journeyFile
		if _, err := items.Frontmatter(f.body, &jf); err != nil {
			fault(f.path, "frontmatter does not parse: %v", err)
			continue
		}
		j := Journey{ID: jf.ID, Title: jf.Title, Personas: jf.Personas, Seed: jf.Seed, Path: f.path}
		if j.Personas == nil {
			j.Personas = []string{}
		}
		j.Expectations = []Expectation{}
		bad := len(faults)
		switch {
		case j.ID != f.name:
			fault(f.path, "id %q is not its file name, %q", j.ID, f.name)
		case !journeyRe.MatchString(j.ID):
			fault(f.path, "id %q is not J-<n>", j.ID)
		default:
			// J-1 and J-01 are one number, which sorts nothing apart.
			if other, ok := numbers[number(j.ID)]; ok {
				fault(f.path, "id %q has the number of %s", j.ID, other)
			}
			numbers[number(j.ID)] = j.ID
		}
		if len(j.Personas) == 0 {
			fault(f.path, "no persona: a journey names at least one")
		}
		named := map[string]bool{}
		for _, slug := range j.Personas {
			if named[slug] {
				// Twice would count its walks twice.
				fault(f.path, "persona %q is named twice", slug)
			}
			named[slug] = true
			if _, ok := p.Personas[slug]; !ok && !slices.Contains(failed, slug) {
				fault(f.path, "persona %q has no file %s/personas/%s.md", slug, dir, slug)
			}
		}
		if len(jf.Expectations) == 0 {
			fault(f.path, "no expectation: a journey has at least one E-n line")
		}
		seen := map[int]string{}
		for _, line := range jf.Expectations {
			m := ExpectationRe.FindStringSubmatch(line)
			if m == nil {
				fault(f.path, "expectation %q does not start E-n [outcome] or E-n [experience]", line)
				continue
			}
			// The whole number, so E-1 is never E-10, and E-01 is E-1.
			id := "E-" + m[1]
			n, _ := strconv.Atoi(m[1])
			if other, ok := seen[n]; ok {
				fault(f.path, "expectation %s is repeated (%s)", id, other)
			}
			seen[n] = id
			j.Expectations = append(j.Expectations, Expectation{ID: id, Kind: m[2], Text: m[3]})
		}
		if len(faults) == bad {
			p.Journeys = append(p.Journeys, j)
		}
	}
	slices.SortFunc(p.Journeys, func(a, b Journey) int {
		if c := number(a.ID) - number(b.ID); c != 0 {
			return c
		}
		return strings.Compare(a.ID, b.ID)
	})
	if len(faults) > 0 {
		slices.Sort(faults)
		return Product{}, fmt.Errorf("%s at %s:\n%s", dir, ref, strings.Join(faults, "\n"))
	}
	return p, nil
}

// number is a journey id's number, J-2 before J-10; -1 for none.
func number(id string) int {
	m := journeyRe.FindStringSubmatch(id)
	if m == nil {
		return -1
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		return -1
	}
	return n
}

type file struct {
	path, name string
	body       []byte
}

// entries are the entries of ref:dir that Load reads: regular .md files
// not starting with _, directly under dir; none when the directory is
// missing.
func entries(cat *gitcat.Reader, ref, dir string) ([]gitcat.Entry, error) {
	all, ok, err := cat.Tree(ref + ":" + dir)
	if err != nil || !ok {
		return nil, err
	}
	var out []gitcat.Entry
	for _, en := range all {
		// Regular files only: no subdirectory, symlink or submodule.
		if en.Mode != "100644" && en.Mode != "100755" {
			continue
		}
		if !strings.HasSuffix(en.Name, ".md") || strings.HasPrefix(en.Name, "_") {
			continue
		}
		out = append(out, en)
	}
	return out, nil
}

// Files maps each persona and journey file Load would read at ref to its
// blob id: what a study design's session left is told by these (T-078).
// A missing ref or directory holds none.
func Files(cat *gitcat.Reader, ref, dir string) (map[string]string, error) {
	dir = strings.Trim(dir, "/")
	got := map[string]string{}
	for _, sub := range []string{dir + "/personas", dir + "/journeys"} {
		es, err := entries(cat, ref, sub)
		if err != nil {
			return nil, err
		}
		for _, en := range es {
			got[sub+"/"+en.Name] = en.SHA
		}
	}
	return got, nil
}

// files are the blobs entries names, with their paths.
func files(cat *gitcat.Reader, ref, dir string) ([]file, error) {
	es, err := entries(cat, ref, dir)
	if err != nil {
		return nil, err
	}
	var out []file
	for _, en := range es {
		p := dir + "/" + en.Name
		obj, ok, err := cat.Read(en.SHA)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, fmt.Errorf("%s: %s missing", p, en.SHA)
		}
		out = append(out, file{path: p, name: strings.TrimSuffix(en.Name, ".md"), body: obj.Body})
	}
	return out, nil
}
