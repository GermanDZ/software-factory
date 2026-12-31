package tools

import (
	"bytes"
	"fmt"
	"os"
	"strings"

	"github.com/GermanDZ/software-factory/internal/items"
)

// setStatus sets the status: line of the work item at path to value and
// reports whether the file changed (withFront). The result must parse and
// read value.
func setStatus(path, value string) (bool, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	out, err := withFront(path, b, "status", value)
	if err != nil || bytes.Equal(out, b) {
		return false, err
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

// withFront is the item file b, named path in errors, with its frontmatter's
// key: line set to value. Only that line changes; its line ending is kept.
// A frontmatter with no such line gets one before the closing ---.
func withFront(path string, b []byte, key, value string) ([]byte, error) {
	lines := strings.SplitAfter(string(b), "\n")
	if strings.TrimRight(lines[0], "\r\n") != "---" {
		return nil, fmt.Errorf("%s has no frontmatter", path)
	}
	for i := 1; i < len(lines); i++ {
		l := strings.TrimRight(lines[i], "\r\n")
		nl := lines[i][len(l):]
		if strings.HasPrefix(l, key+":") {
			lines[i] = key + ": " + value + nl
			return []byte(strings.Join(lines, "")), nil
		}
		if l == "---" {
			lines[i] = key + ": " + value + nl + lines[i]
			return []byte(strings.Join(lines, "")), nil
		}
	}
	return nil, fmt.Errorf("%s: the frontmatter does not end", path)
}
