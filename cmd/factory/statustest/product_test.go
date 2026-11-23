package statustest

import (
	"strings"
	"testing"
)

// The adapter's product: as the binary reads it (T-077 stage 1).
func TestProductAdapter(t *testing.T) {
	t.Parallel()
	dir, _ := cliRepo(t, nil)
	t.Run("T-077 AC-4: factory status exits non-zero, naming product, for a product.dir absolute, . or holding .., a repeats below 1, or filings below 0 or above 5", func(t *testing.T) {
		for _, more := range []string{
			`product: {dir: "/abs/product"}`,
			`product: {dir: "."}`,
			`product: {dir: "docs/../.."}`,
			`product: {dir: docs/product, repeats: 0}`,
			`product: {dir: docs/product, filings: -1}`,
			`product: {dir: docs/product, filings: 6}`,
		} {
			out, errs, code := cliRun(t, dir, rulesConfig(t, more+"\n"), "status")
			if code == 0 || !strings.Contains(errs, "product") {
				t.Errorf("%s: exit %d, stderr %q, stdout %q; want non-zero and stderr naming product", more, code, errs, out)
			}
		}
		// The boundaries the criterion allows still read.
		for _, more := range []string{`product: {dir: docs/product, repeats: 1, filings: 0}`, `product: {dir: docs/product, filings: 5}`} {
			if _, errs, code := cliRun(t, dir, rulesConfig(t, more+"\n"), "status"); code != 0 {
				t.Errorf("%s: exit %d, stderr %q; want 0", more, code, errs)
			}
		}
	})
}
