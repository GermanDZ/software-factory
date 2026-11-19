package factorytest

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

func Sh(t *testing.T, dir, name string, args ...string) string {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
	return string(out)
}

func Item(id, status string) string {
	return "---\nid: " + id + "\ntitle: " + id + " title\nstatus: " + status + "\nkind: feature\npriority: medium\nmilestone: M1\nacceptance:\n  - \"AC-1 something\"\n---\n\n# " + id + "\n"
}

// Factory runs the built binary on dir and returns its stdout.
func Factory(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command(Bin, append([]string{"--repo", dir, "--offline"}, args...)...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("factory %v: %v\n%s", args, err, stderr.String())
	}
	return string(out)
}

type St struct {
	ID    string   `json:"id"`
	State string   `json:"state"`
	Next  string   `json:"next"`
	Notes []string `json:"notes"`
}

func States(t *testing.T, out string) map[string]St {
	t.Helper()
	var list []St
	if err := json.Unmarshal([]byte(out), &list); err != nil {
		var one St
		if err1 := json.Unmarshal([]byte(out), &one); err1 != nil {
			t.Fatalf("not JSON: %v\n%s", err, out)
		}
		list = []St{one}
	}
	m := map[string]St{}
	for _, s := range list {
		m[s.ID] = s
	}
	return m
}
