package adapter

import (
	"strings"
	"testing"
)

func TestProduct(t *testing.T) {
	t.Parallel()
	t.Run("unset and bare product are off", func(t *testing.T) {
		for _, text := range []string{"forge: none\n", "product:\n"} {
			a, err := Parse([]byte(text), "factory.yml")
			if err != nil || a.Product != nil {
				t.Errorf("%q: product = %+v, %v; want nil", text, a.Product, err)
			}
		}
	})
	t.Run("defaults fill repeats and filings and dir is cleaned", func(t *testing.T) {
		a, err := Parse([]byte("product: {dir: ./docs/product/}\n"), "factory.yml")
		if err != nil {
			t.Fatal(err)
		}
		if a.Product.Dir != "docs/product" || *a.Product.Repeats != DefaultRepeats || *a.Product.Filings != 0 {
			t.Errorf("product = %q, %d, %d; want docs/product, 2, 0", a.Product.Dir, *a.Product.Repeats, *a.Product.Filings)
		}
		a, err = Parse([]byte("product: {dir: p, repeats: 3, filings: 5}\n"), "factory.yml")
		if err != nil || *a.Product.Repeats != 3 || *a.Product.Filings != 5 {
			t.Errorf("stated values: %+v, %v; want 3 and 5 kept", a.Product, err)
		}
	})
	t.Run("T-077 AC-4: Parse refuses a bad product, naming the field and the rule", func(t *testing.T) {
		for _, c := range []struct{ text, field, rule string }{
			{"product: {}", "product.dir", "must name"},
			{`product: {dir: "/abs"}`, "product.dir", "is absolute"},
			{`product: {dir: "."}`, "product.dir", "inside the repository"},
			{`product: {dir: "./"}`, "product.dir", "inside the repository"},
			{`product: {dir: " docs/p"}`, "product.dir", "inside the repository"},
			{`product: {dir: "docs/../.."}`, "product.dir", "holds .."},
			{`product: {dir: p, repeats: 0}`, "product.repeats", "1 or more"},
			{`product: {dir: p, repeats: -2}`, "product.repeats", "1 or more"},
			{`product: {dir: p, filings: -1}`, "product.filings", "0 to 5"},
			{`product: {dir: p, filings: 6}`, "product.filings", "0 to 5"},
		} {
			_, err := Parse([]byte(c.text+"\n"), "factory.yml")
			if err == nil || !strings.Contains(err.Error(), c.field) || !strings.Contains(err.Error(), c.rule) {
				t.Errorf("%s: err = %v, want one naming %s and %q", c.text, err, c.field, c.rule)
			}
		}
	})
}
