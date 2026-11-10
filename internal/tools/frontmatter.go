package tools

import (
	"bytes"
	"fmt"
	"os"
	"strings"

	"github.com/GermanDZ/software-factory/internal/items"
)

// setStatus sets the status: line of the work item at path to value and
// reports whether the file changed. Only that frontmatter line changes;
// its line ending is kept. A file whose frontmatter has no status: line
// gets one before the closing ---. The result must parse and read value.
func setStatus(path, value string) (bool, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	lines := strings.SplitAfter(string(b), "\n")
	if len(lines) == 0 || strings.TrimRight(lines[0], "\r\n") != "---" {
		return false, fmt.Errorf("%s has no frontmatter", path)
	}
	end := -1
	for i := 1; i < len(lines); i++ {
		l := strings.TrimRight(lines[i], "\r\n")
		if l == "---" {
			end = i
			break
		}
		if strings.HasPrefix(l, "status:") {
			nl := lines[i][len(l):]
			lines[i] = "status: " + value + nl
			end = -2
			break
		}
	}
	switch end {
	case -1:
		return false, fmt.Errorf("%s: the frontmatter does not end", path)
	case -2:
	default:
		nl := lines[end][len(strings.TrimRight(lines[end], "\r\n")):]
		lines = append(lines[:end], append([]string{"status: " + value + nl}, lines[end:]...)...)
	}
	out := []byte(strings.Join(lines, ""))
	if bytes.Equal(out, b) {
		return false, nil
	}
	it, err := items.Parse(out)
	if err != nil {
		return false, fmt.Errorf("%s with status %s does not parse: %w", path, value, err)
	}
	if it.Status != value {
		return false, fmt.Errorf("%s with the line set reads status %q, not %s", path, it.Status, value)
	}
	fi, err := os.Stat(path)
	if err != nil {
		return false, err
	}
	return true, os.WriteFile(path, out, fi.Mode().Perm())
}
