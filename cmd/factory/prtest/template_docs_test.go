package prtest

import (
	"strings"
	"testing"
)

// factory pr and a pull request template kept at docs/PULL_REQUEST_TEMPLATE.md
// (T-084): GitHub reads it there, so pr does and the ship step names it.
func TestPRTemplateUnderDocs(t *testing.T) {
	t.Parallel()
	t.Run("T-084 AC-1: factory pr puts a template kept only at docs/PULL_REQUEST_TEMPLATE.md in the body, and the ship brief names that path", func(t *testing.T) {
		const tmpl = "DOCS-TEMPLATE-MARKER\n\n## Owed checks\n\n<!-- UPPER-DOCS-COMMENT -->\n"
		w, wt, _ := shipPRRepoFiles(t, "true", "", nil, map[string]string{"docs/PULL_REQUEST_TEMPLATE.md": tmpl})
		toolsGit(t, wt, "rm", "-q", ".github/pull_request_template.md")
		toolsGit(t, wt, "commit", "-qm", "the template only under docs")
		env, _, bodyFile := shipGH(t)
		if out, errs, code := shipRun(t, w, env, "--offline", "pr", "T-1"); code != 0 {
			t.Fatalf("factory pr exited %d:\n%s%s", code, out, errs)
		}
		body := shipRead(t, bodyFile)
		if !strings.Contains(body, "DOCS-TEMPLATE-MARKER") || !strings.Contains(body, "<!-- UPPER-DOCS-COMMENT -->") {
			t.Errorf("the body lacks the template at docs/PULL_REQUEST_TEMPLATE.md:\n%s", body)
		}
		const line = "- The pull request template (`docs/PULL_REQUEST_TEMPLATE.md`): not filled in by the ship session; ship-notes.md lacks `## Owed checks`"
		if !strings.Contains(notCheckedOf(t, body), line) {
			t.Errorf("Not checked does not name the docs template unfilled:\n%s", body)
		}

		out, errs, code := shipRun(t, w, nil, "--offline", "brief", "T-1", "--step", "sf-ship")
		if code != 0 {
			t.Fatalf("factory brief exited %d:\n%s%s", code, out, errs)
		}
		if !strings.Contains(out, "`docs/pull_request_template.md`, `docs/PULL_REQUEST_TEMPLATE.md`,") {
			t.Errorf("the ship brief does not name docs/PULL_REQUEST_TEMPLATE.md among the template's places:\n%s", out)
		}
	})
}
