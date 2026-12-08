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
	"github.com/GermanDZ/software-factory/steps"
)

// notDeclared is what journeys prints for an adapter with no product:.
const notDeclared = "no product directory is declared: the adapter has no product:"

// noProductHint is what journeys prints after notDeclared (T-101): how to
// declare a product and hand its session the definition (D-143's
// read_first), what factory study-design writes, and the model,
// effort and cap its one session would run with under a, resolved through
// the same ModelFor the session's brief uses. No dollar estimate: the cap
// is the most one session can spend.
func noProductHint(a *adapter.Adapter) ([]string, error) {
	st, err := steps.Get("study-design")
	if err != nil {
		return nil, err
	}
	model, effort := a.ModelFor(st.Step, st.Model, st.Effort)
	limit := "with no cap (session.max_budget_usd is not set above 0)"
	if b := a.Session.MaxBudgetUSD; b > 0 {
		limit = fmt.Sprintf("capped at $%.2f (session.max_budget_usd)", b)
	}
	return []string{
		fmt.Sprintf("declare one in %s on %s: product: {dir: docs/product}, and name the product definition for the session under read_first: {study-design: [<its files>]}", adapter.DefaultPath, adapter.Short(a.Base)),
		"then factory study-design writes the personas and journeys from the product definition onto a branch docs/study-design-<date> the owner merges",
		fmt.Sprintf("factory study-design runs one Claude session at the %s step's model %s, effort %s, %s", st.Step, model, effort, limit),
	}, nil
}

// journeysCmd lists the product's journeys at the base with the walks a
// study would run (T-077, D-141). It reads no item, no branch and no
// checkout: the base's copy alone (D-010).
func (p *proc) journeysCmd(repo string, a *adapter.Adapter, asJSON bool) error {
	if a.Product == nil {
		hint, err := noProductHint(a)
		if err != nil {
			return err
		}
		if asJSON {
			return p.printJSON(map[string]any{"declared": false, "journeys": []any{}, "walks": 0, "hint": hint})
		}
		fmt.Fprintln(p.stdout, notDeclared)
		for _, l := range hint {
			fmt.Fprintln(p.stdout, l)
		}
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
