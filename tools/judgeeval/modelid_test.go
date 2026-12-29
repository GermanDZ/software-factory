package main

import (
	"path/filepath"
	"testing"

	"github.com/GermanDZ/software-factory/internal/gitfixture"
)

// The clone's log holds more than the judged session: start lines, earlier
// attempts, and the line of a filing the session nested.
func TestLoggedReadsTheStepsLastAttempt(t *testing.T) {
	t.Parallel()
	const (
		start  = `{"item":"T-1","step":"judge-tests","attempt":2,"model":"opus","outcome":"started"}` + "\n"
		first  = `{"item":"T-1","step":"judge-tests","attempt":1,"model":"opus","model_id":"claude-opus-5-5","cost_usd":1,"outcome":"retry"}` + "\n"
		second = `{"item":"T-1","step":"judge-tests","attempt":2,"model":"opus","model_id":"claude-opus-5-6","cost_usd":2,"outcome":"advanced"}` + "\n"
		silent = `{"item":"T-1","step":"judge-tests","attempt":2,"model":"opus","cost_usd":2,"outcome":"advanced"}` + "\n"
		filing = `{"item":"T-2","step":"item","attempt":1,"model":"sonnet","model_id":"claude-sonnet-5-6","cost_usd":4,"outcome":"advanced"}` + "\n"
		other  = `{"item":"T-1","step":"build","attempt":1,"model":"sonnet","model_id":"claude-sonnet-5-6","cost_usd":4,"outcome":"advanced"}` + "\n"
	)
	for name, c := range map[string]struct {
		log, id string
		cost    float64
	}{
		"the last attempt's":                      {first + start + second, "claude-opus-5-6", 3},
		"none when the last attempt named none":   {first + start + silent, "", 3},
		"not a nested filing's":                   {second + filing, "claude-opus-5-6", 6},
		"not another step's":                      {second + other, "claude-opus-5-6", 6},
		"a start line after it does not blank it": {second + start, "claude-opus-5-6", 2},
	} {
		repo := filepath.Join(t.TempDir(), "repo")
		gitfixture.Init(t, repo)
		write(t, filepath.Join(repo, ".git", "factory", "runs.jsonl"), c.log)
		cost, id, err := logged(repo, "T-1", "judge-tests")
		if err != nil || cost != c.cost || id != c.id {
			t.Errorf("%s: cost %v, id %q, %v; want %v, %q", name, cost, id, err, c.cost, c.id)
		}
	}
}
