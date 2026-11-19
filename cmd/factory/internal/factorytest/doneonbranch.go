package factorytest

import (
	"strings"
)

// NoPRFakeGH answers pr list with no pull request, logs every call to
// $GH_LOG, and fails on anything else.
const NoPRFakeGH = `#!/bin/sh
echo "$*" >> "$GH_LOG"
case "$1 $2" in
"pr list") echo '[]' ;;
*) echo "fake gh: unknown call: $*" >&2; exit 1 ;;
esac
`

// DoneRow is T-1's row of factory status's output, or "".
func DoneRow(out string) string {
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, "T-1 ") {
			return l
		}
	}
	return ""
}
