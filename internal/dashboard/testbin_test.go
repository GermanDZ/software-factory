package dashboard

import (
	"testing"

	"github.com/GermanDZ/software-factory/internal/testbin"
)

// TestT144BinaryRemoved holds that a lone go test of this package leaves no
// factory binary in TMPDIR (T-144 AC-4, D-243).
func TestT144BinaryRemoved(t *testing.T) { testbin.CheckRemoved(t) }
