package state

import (
	"regexp"
	"strings"
)

// The severities a tests finding carries (D-079 §1).
const (
	Important   = "Important"
	Nit         = "Nit"
	PreExisting = "Pre-existing"
)

// severityRe is a finding's leading severity word, optionally bold, before
// a colon (inside or outside the bold).
var severityRe = regexp.MustCompile(`(?i)^\*{0,2}(important|nit|pre-existing)(?::\*{0,2}|\*{0,2}:)`)

// Severity is the severity a finding line names with its leading word,
// Important, Nit or Pre-existing, read case-insensitively and optionally
// bold, before a colon. Anything else reads as Important, so a line with
// no severity keeps its meaning (D-079 §2). It reads the word the judge
// wrote and grades nothing (D-001).
func Severity(finding string) string {
	m := severityRe.FindStringSubmatch(finding)
	if m == nil {
		return Important
	}
	switch strings.ToLower(m[1]) {
	case "nit":
		return Nit
	case "pre-existing":
		return PreExisting
	}
	return Important
}
