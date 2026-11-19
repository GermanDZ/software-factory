package sessiontest

import (
	"testing"

	"github.com/GermanDZ/software-factory/cmd/factory/internal/factorytest"
)

// Serial: it points factorytest.Bin and bin at a logging wrapper and sets
// the git dates for the process while it runs (T-059).
func TestInProcess(t *testing.T) {
	t.Run("T-064 AC-1: status, next, brief, claim, new item and gate print and exit the same in-process as through the binary, and the helpers start no binary", func(t *testing.T) {
		factorytest.Parity(t, &bin)
	})
}
