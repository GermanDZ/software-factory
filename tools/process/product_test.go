package process

import (
	"os"
	"path/filepath"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/GermanDZ/software-factory/internal/adapter"
)

func TestThisRepositoryDeclaresItsProduct(t *testing.T) {
	t.Parallel()
	t.Run("T-082 AC-4: this repository's adapter names its product directory and its stage and data commands, and sets no filings", func(t *testing.T) {
		path := filepath.Join(root, ".claude/factory.yml")
		a, err := adapter.Load(path)
		if err != nil {
			t.Fatal(err)
		}
		if a.Product == nil || a.Product.Dir != "docs/product" {
			t.Errorf("product is %+v, want dir docs/product", a.Product)
		}
		if got := a.Commands["stage"]; got != "make stage" {
			t.Errorf("commands.stage is %q, want make stage", got)
		}
		if got := a.Commands["product_data"]; got != "make product-data" {
			t.Errorf("commands.product_data is %q, want make product-data", got)
		}
		// defaults() fills filings with 0 either way: read the file itself.
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var raw struct {
			Product map[string]any `yaml:"product"`
		}
		if err := yaml.Unmarshal(b, &raw); err != nil {
			t.Fatal(err)
		}
		if raw.Product == nil {
			t.Fatal("the adapter's file sets no product:")
		}
		if v, ok := raw.Product["filings"]; ok {
			t.Errorf("the adapter sets product.filings to %v; filings is the owner's to raise", v)
		}
	})
}
