package repopolicy

import (
	"fmt"
	"regexp"
)

// SuppressionReason requires every lint suppression the pull request adds to
// give its reason on the same line.
type SuppressionReason struct{}

func (SuppressionReason) Rule() string  { return "suppression-reason" }
func (SuppressionReason) OwnOnly() bool { return false }

type suppression struct {
	name      string
	directive *regexp.Regexp
	// reason matches the text after the directive when it carries a reason.
	reason *regexp.Regexp
	fix    string
}

var suppressions = []suppression{
	{
		name:      "nolint directive",
		directive: regexp.MustCompile(`//[ \t]?nolint(?::[A-Za-z0-9_,\-]+)?`),
		reason:    regexp.MustCompile(`^\s*//\s*\S`),
		fix:       "Write the reason after the nolint directive, on the same line, as a second // comment.",
	},
	{
		name:      "shellcheck directive",
		directive: regexp.MustCompile(`#[ \t]*shellcheck[ \t]+disable=[A-Za-z0-9,]+`),
		reason:    regexp.MustCompile(`^\s*#\s*\S`),
		fix:       "Write the reason after the directive: # shellcheck disable=<code> # <reason>.",
	},
	{
		name:      "PSScriptAnalyzer suppression",
		directive: regexp.MustCompile(`\[\s*(?:System\.)?(?:Diagnostics\.)?(?:CodeAnalysis\.)?SuppressMessage(?:Attribute)?\s*\(`),
		reason:    regexp.MustCompile(`(?i)Justification\s*=\s*['"]\s*[^'"\s]|\]\s*#\s*\S`),
		fix:       "Give a reason on the same line: Justification = '<reason>'.",
	},
}

func (s SuppressionReason) Check(pr PullRequest) []Finding {
	var out []Finding
	for _, line := range pr.Added {
		for _, sup := range suppressions {
			loc := sup.directive.FindStringIndex(line.Text)
			if loc == nil || sup.reason.MatchString(line.Text[loc[1]:]) {
				continue
			}
			out = append(out, Finding{
				Rule:    s.Rule(),
				File:    line.Path,
				Line:    line.Line,
				Problem: fmt.Sprintf("added %s has no reason.", sup.name),
				Fix:     sup.fix,
			})
		}
	}
	return out
}
