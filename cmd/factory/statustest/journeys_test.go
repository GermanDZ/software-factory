package statustest

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

// factory journeys (T-077): the product's personas and journeys, read at
// the base, listed with the walks a study would run. The helpers here are
// prefixed journeys*.

const journeysOwner = "---\nid: owner\nname: The owner\n---\nRuns the factory on their own repositories.\n"

const journeysJ01 = `---
id: J-01
title: See what each item needs next
personas: [owner]
seed: two-items
expectations:
  - "E-1 [outcome] The status lists both items with their next step."
  - "E-2 [experience] The owner finds the next step without opening the docs."
---
You have two items in flight; find out what each needs next.
`

// journeysProduct is the adapter line naming docs/product.
const journeysProduct = "product: {dir: docs/product}\n"

// journeysRepo is cliRepo with the files given on the base, and an adapter
// naming docs/product with more after it.
func journeysRepo(t *testing.T, files map[string]string, more string) (dir, cfg string) {
	t.Helper()
	dir, _ = cliRepo(t, files)
	return dir, rulesConfig(t, journeysProduct+more)
}

// journeysBase is the fixture's base: one persona, one journey.
func journeysBase() map[string]string {
	return map[string]string{
		"docs/product/personas/owner.md": journeysOwner,
		"docs/product/journeys/J-01.md":  journeysJ01,
	}
}

type journeysJSON struct {
	Declared *bool  `json:"declared"`
	Base     string `json:"base"`
	Dir      string `json:"dir"`
	Repeats  int    `json:"repeats"`
	Personas []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"personas"`
	Journeys []struct {
		ID           string   `json:"id"`
		Title        string   `json:"title"`
		Personas     []string `json:"personas"`
		Seed         string   `json:"seed"`
		Expectations []struct {
			ID   string `json:"id"`
			Kind string `json:"kind"`
			Text string `json:"text"`
		} `json:"expectations"`
		Walks int `json:"walks"`
	} `json:"journeys"`
	Walks int `json:"walks"`
}

func TestJourneys(t *testing.T) {
	t.Parallel()

	t.Run("T-077 AC-1: factory journeys prints one row for J-01 with its persona, its expectation count and its walks, personas times repeats, and a last line with the study's total walks", func(t *testing.T) {
		dir, cfg := journeysRepo(t, journeysBase(), "")
		header, rows := cliTable(t, cliOK(t, dir, cfg, "journeys"))
		if want := []string{"JOURNEY", "PERSONAS", "EXPECTATIONS", "WALKS", "TITLE"}; !reflect.DeepEqual(header, want) {
			t.Fatalf("header %q, want %q", header, want)
		}
		want := [][]string{
			append([]string{"J-01", "owner", "2", "2"}, strings.Fields("See what each item needs next")...),
			{"total:", "2", "walks", "(1", "journeys", "×", "their", "personas", "×", "2", "repeats)"},
		}
		if !reflect.DeepEqual(rows, want) {
			t.Errorf("rows %q, want %q", rows, want)
		}

		// Two personas and repeats: 3 read 6: the walks are personas × repeats.
		files := journeysBase()
		files["docs/product/personas/newcomer.md"] = "---\nid: newcomer\nname: A newcomer\n---\nNew here.\n"
		files["docs/product/journeys/J-01.md"] = strings.Replace(journeysJ01, "personas: [owner]", "personas: [owner, newcomer]", 1)
		dir, cfg = journeysRepo(t, files, "")
		cfg = rulesConfig(t, "product: {dir: docs/product, repeats: 3}\n")
		_, rows = cliTable(t, cliOK(t, dir, cfg, "journeys"))
		if len(rows) != 2 || !reflect.DeepEqual(rows[0][:4], []string{"J-01", "owner,newcomer", "2", "6"}) || rows[1][1] != "6" {
			t.Errorf("rows %q, want J-01 owner,newcomer 2 6 and a total of 6", rows)
		}
	})

	t.Run("T-077 AC-2: factory journeys --json prints each journey's id, title, personas, seed and each expectation's id, kind and text", func(t *testing.T) {
		dir, cfg := journeysRepo(t, journeysBase(), "")
		for _, args := range [][]string{{"journeys", "--json"}, {"--json", "journeys"}} {
			var got journeysJSON
			if err := json.Unmarshal([]byte(cliOK(t, dir, cfg, args...)), &got); err != nil {
				t.Fatalf("%v: %v", args, err)
			}
			if len(got.Journeys) != 1 {
				t.Fatalf("%v: journeys %+v, want one", args, got.Journeys)
			}
			j := got.Journeys[0]
			if j.ID != "J-01" || j.Title != "See what each item needs next" || !reflect.DeepEqual(j.Personas, []string{"owner"}) || j.Seed != "two-items" || j.Walks != 2 {
				t.Errorf("%v: journey %+v", args, j)
			}
			type exp = struct{ ID, Kind, Text string }
			var es []exp
			for _, e := range j.Expectations {
				es = append(es, exp{e.ID, e.Kind, e.Text})
			}
			want := []exp{
				{"E-1", "outcome", "The status lists both items with their next step."},
				{"E-2", "experience", "The owner finds the next step without opening the docs."},
			}
			if !reflect.DeepEqual(es, want) {
				t.Errorf("%v: expectations %+v, want %+v", args, es, want)
			}
			if got.Walks != 2 || got.Repeats != 2 || got.Dir != "docs/product" || len(got.Personas) != 1 || got.Personas[0].Name != "The owner" {
				t.Errorf("%v: %+v", args, got)
			}
		}
	})

	t.Run("T-077 AC-5: a journey edited only in the checkout, or only on a pushed branch, does not change what factory journeys prints", func(t *testing.T) {
		dir, cfg := journeysRepo(t, journeysBase(), "")
		before := cliOK(t, dir, cfg, "journeys")
		beforeJSON := cliOK(t, dir, cfg, "journeys", "--json")
		edited := strings.Replace(journeysJ01, "---\nYou have", "  - \"E-3 [outcome] A third.\"\n---\nYou have", 1)
		edited = strings.Replace(edited, "See what each", "Edited: see what each", 1)

		sh(t, dir, "git", "switch", "-q", cliClaim)
		write(t, dir, "docs/product/journeys/J-01.md", edited)
		write(t, dir, "docs/product/journeys/J-02.md", strings.Replace(journeysJ01, "id: J-01", "id: J-02", 1))
		sh(t, dir, "git", "add", "-A")
		sh(t, dir, "git", "commit", "-qm", "edit J-01 on the branch")
		sh(t, dir, "git", "push", "-q", "origin", cliClaim)
		sh(t, dir, "git", "switch", "-q", "main")
		if got := cliOK(t, dir, cfg, "journeys"); got != before {
			t.Errorf("after a branch edit:\n%s\nwant the base's:\n%s", got, before)
		}

		write(t, dir, "docs/product/journeys/J-01.md", edited)
		if got := cliOK(t, dir, cfg, "journeys"); got != before {
			t.Errorf("after a checkout edit:\n%s\nwant the base's:\n%s", got, before)
		}
		if got := cliOK(t, dir, cfg, "journeys", "--json"); got != beforeJSON {
			t.Errorf("--json after the edits:\n%s\nwant the base's:\n%s", got, beforeJSON)
		}
		if !strings.Contains(before, "See what each") || strings.Contains(before, "Edited") {
			t.Errorf("base output %q does not read the base's J-01", before)
		}
	})

	t.Run("T-077 AC-6: with no product: factory journeys says none is declared and exits zero, and factory status prints the same rows as with the key removed", func(t *testing.T) {
		dir, cfg := cliRepo(t, journeysBase())
		out := cliOK(t, dir, cfg, "journeys")
		// The lines after it are T-101's (journeys_hint_test.go).
		if first, _, _ := strings.Cut(out, "\n"); first != "no product directory is declared: the adapter has no product:" {
			t.Errorf("journeys with no product: %q", out)
		}
		var got journeysJSON
		if err := json.Unmarshal([]byte(cliOK(t, dir, cfg, "journeys", "--json")), &got); err != nil || got.Declared == nil || *got.Declared || got.Walks != 0 || len(got.Journeys) != 0 {
			t.Errorf("journeys --json with no product: %+v, %v", got, err)
		}
		with := rulesConfig(t, journeysProduct)
		for _, args := range [][]string{{"status"}, {"status", "--all"}, {"--json", "status", "--all"}} {
			if a, b := cliOK(t, dir, with, args...), cliOK(t, dir, cfg, args...); a != b {
				t.Errorf("%v with product:\n%s\nwithout:\n%s", args, a, b)
			}
		}
	})
}
