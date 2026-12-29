package process

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// shareShedReport is the ShareShed report of the release T-116 keeps (D-211).
const shareShedReport = "benchmarks/shareshed/reports/v0.3.0.json"

// benchReportProblems says what keeps data from being tools/bench's report of
// benchmark at tag, scored over a holdout of total scenarios.
func benchReportProblems(data []byte, benchmark, tag string, total int) []string {
	if data == nil {
		return []string{"the report is missing"}
	}
	var r struct {
		Benchmark      string `json:"benchmark"`
		FactoryVersion string `json:"factory_version"`
		Holdout        struct {
			Passed *int `json:"passed"`
			Total  *int `json:"total"`
		} `json:"holdout"`
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return []string{"does not parse: " + err.Error()}
	}
	var out []string
	if r.Benchmark != benchmark {
		out = append(out, fmt.Sprintf("benchmark is %q, want %q", r.Benchmark, benchmark))
	}
	if r.FactoryVersion != tag {
		out = append(out, fmt.Sprintf("factory_version is %q, want %q", r.FactoryVersion, tag))
	}
	if r.Holdout.Passed == nil {
		out = append(out, "holdout holds no passed")
	}
	if r.Holdout.Total == nil {
		out = append(out, "holdout holds no total")
	} else if *r.Holdout.Total != total {
		out = append(out, fmt.Sprintf("holdout.total is %d, want %d", *r.Holdout.Total, total))
	}
	return out
}

func TestShareShedReportV030(t *testing.T) {
	t.Parallel()

	t.Run("T-116 AC-1: benchmarks/shareshed/reports/v0.3.0.json is the ShareShed report stamped v0.3.0, with holdout passed and a total of 10", func(t *testing.T) {
		if p := benchReportProblems(readOrNil(t, shareShedReport), "shareshed", "v0.3.0", 10); len(p) != 0 {
			t.Errorf("%s: %v", shareShedReport, p)
		}

		const good = `{"benchmark":"shareshed","factory_version":"v0.3.0","holdout":{"passed":0,"total":10}}`
		if p := benchReportProblems([]byte(good), "shareshed", "v0.3.0", 10); len(p) != 0 {
			t.Errorf("good fixture, no scenario passed: %v", p)
		}
		bad := func(from, to string) []byte { return []byte(strings.Replace(good, from, to, 1)) }
		for name, c := range map[string]struct {
			data []byte
			want string
		}{
			"missing":   {nil, "missing"},
			"not json":  {[]byte("{"), "parse"},
			"benchmark": {bad(`"shareshed"`, `"replay"`), "benchmark"},
			"version":   {bad(`"v0.3.0"`, `"v0.3.0-dirty"`), "factory_version"},
			"no passed": {bad(`"passed":0,`, ``), "no passed"},
			"no total":  {bad(`,"total":10`, ``), "no total"},
			"total":     {bad(`"total":10`, `"total":9`), "holdout.total"},
		} {
			p := benchReportProblems(c.data, "shareshed", "v0.3.0", 10)
			if len(p) != 1 || !strings.Contains(p[0], c.want) {
				t.Errorf("%s: problems %v, want one naming %q", name, p, c.want)
			}
		}
	})
}
