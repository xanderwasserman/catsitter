package repopolicy

import (
	"regexp"
	"strings"
)

// VerifiedNote warns when app code changes and the description has no
// "Verified:" line saying what was run against the live app.
type VerifiedNote struct{}

func (VerifiedNote) Rule() string  { return "verified-note" }
func (VerifiedNote) OwnOnly() bool { return true }

var verifiedLine = regexp.MustCompile(`(?im)^[\s>*_-]*verified[*_]*:[*_]*[ \t]*[^\s*_]`)

func (v VerifiedNote) Check(pr PullRequest) []Finding {
	if !changesAppCode(pr.Changed) || verifiedLine.MatchString(pr.Body) {
		return nil
	}
	return []Finding{{
		Rule:     v.Rule(),
		Severity: Warning,
		Problem:  "app code changed but the PR body has no Verified: line.",
		Fix:      "Add a line such as \"Verified: ran the app on macOS and paused it from the menu\".",
	}}
}

var nonAppPrefixes = []string{"internal/repopolicy/", "cmd/repopolicy/"}

func changesAppCode(paths []string) bool {
	for _, p := range paths {
		if isAppCode(p) {
			return true
		}
	}
	return false
}

func isAppCode(path string) bool {
	if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || strings.Contains(path, "/testdata/") {
		return false
	}
	for _, prefix := range nonAppPrefixes {
		if strings.HasPrefix(path, prefix) {
			return false
		}
	}
	return true
}
