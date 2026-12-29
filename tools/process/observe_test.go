package process

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/GermanDZ/software-factory/internal/adapter"
)

func TestSpecJudgeIsObserved(t *testing.T) {
	t.Parallel()
	t.Run("T-119 AC-1: this repository's adapter sets observe: [spec], its comment naming T-119 and the thirty items at which the trial ends", func(t *testing.T) {
		path := filepath.Join(root, ".claude/factory.yml")
		a, err := adapter.Load(path)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(a.Observe, []string{"spec"}) {
			t.Errorf("observe is %v, want [spec]", a.Observe)
		}
		if !a.Observes("spec") {
			t.Error("the adapter does not observe the spec judge")
		}
		// The adapter keeps no comments: read them from the file's own nodes.
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var doc yaml.Node
		if err := yaml.Unmarshal(b, &doc); err != nil {
			t.Fatal(err)
		}
		top := doc.Content[0].Content // key, value, key, value, …
		for i := 0; i+1 < len(top); i += 2 {
			if top[i].Value != "observe" {
				continue
			}
			comment := top[i].HeadComment + "\n" + top[i].LineComment + "\n" + top[i+1].LineComment
			for _, want := range []string{`\bT-119\b`, `\bends at thirty items\b`} {
				if !regexp.MustCompile(want).MatchString(comment) {
					t.Errorf("observe's comment does not match %s:\n%s", want, comment)
				}
			}
			return
		}
		t.Error("the adapter's file sets no observe:")
	})
}
