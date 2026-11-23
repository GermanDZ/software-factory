package cli

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/GermanDZ/software-factory/internal/adapter"
	"github.com/GermanDZ/software-factory/internal/gitcat"
	"github.com/GermanDZ/software-factory/internal/product"
)

// notDeclared is what journeys prints for an adapter with no product:.
const notDeclared = "no product directory is declared: the adapter has no product:"

// journeysCmd lists the product's journeys at the base with the walks a
// study would run (T-077, D-141). It reads no item, no branch and no
// checkout: the base's copy alone (D-010).
func (p *proc) journeysCmd(repo string, a *adapter.Adapter, asJSON bool) error {
	if a.Product == nil {
		if asJSON {
			return p.printJSON(map[string]any{"declared": false, "journeys": []any{}, "walks": 0})
		}
		fmt.Fprintln(p.stdout, notDeclared)
		return nil
	}
	// Resolved before git reads it, so no tag called origin/main can choose
	// what is listed (D-010 §5).
	full, err := adapter.ResolveBase(repo, a.Base)
	if err != nil {
		return err
	}
	cat := gitcat.New(repo)
	defer cat.Close()
	prod, err := product.Load(cat, full, a.Product.Dir)
	if err != nil {
		return err
	}
	if !prod.Found {
		// Not a fault: the directory comes with the first personas (T-078);
		// but a typo in product.dir should not read as an empty product.
		fmt.Fprintf(p.stderr, "factory: journeys: %s is not a directory at %s\n", a.Product.Dir, adapter.Short(full))
	}
	repeats := *a.Product.Repeats
	total := 0
	for _, j := range prod.Journeys {
		total += j.Walks(repeats)
	}
	if asJSON {
		type journey struct {
			product.Journey
			Walks int `json:"walks"`
		}
		js := []journey{}
		for _, j := range prod.Journeys {
			js = append(js, journey{j, j.Walks(repeats)})
		}
		return p.printJSON(map[string]any{
			"declared": true, "base": adapter.Short(full), "dir": a.Product.Dir, "repeats": repeats,
			"personas": sortedPersonas(prod), "journeys": js, "walks": total,
		})
	}
	w := tabwriter.NewWriter(p.stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "JOURNEY\tPERSONAS\tEXPECTATIONS\tWALKS\tTITLE")
	for _, j := range prod.Journeys {
		fmt.Fprintf(w, "%s\t%s\t%d\t%d\t%s\n", j.ID, strings.Join(j.Personas, ","), len(j.Expectations), j.Walks(repeats), j.Title)
	}
	if err := w.Flush(); err != nil {
		return err
	}
	fmt.Fprintf(p.stdout, "total: %d walks (%d journeys × their personas × %d repeats)\n", total, len(prod.Journeys), repeats)
	return nil
}

// sortedPersonas are the product's personas by id.
func sortedPersonas(prod product.Product) []product.Persona {
	out := make([]product.Persona, 0, len(prod.Personas))
	for _, per := range prod.Personas {
		out = append(out, per)
	}
	slices.SortFunc(out, func(a, b product.Persona) int { return strings.Compare(a.ID, b.ID) })
	return out
}

// printJSON prints v indented, as the other commands' --json do.
func (p *proc) printJSON(v any) error {
	enc := json.NewEncoder(p.stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
