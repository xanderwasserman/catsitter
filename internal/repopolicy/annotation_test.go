package repopolicy

import "testing"

func TestAnnotation(t *testing.T) {
	cases := []struct {
		name string
		f    Finding
		want string
	}{
		{
			"file and line",
			Finding{Rule: "suppression-reason", File: "a,b.go", Line: 7, Problem: "no reason.", Fix: "Add one."},
			"::error title=suppression-reason,file=a%2Cb.go,line=7::suppression-reason: a,b.go:7: no reason. Fix: Add one.",
		},
		{
			"commit",
			Finding{Rule: "commit-identity", Commit: "abc123", Problem: "author is X <x@y>.", Fix: "Recommit."},
			"::error title=commit-identity::commit-identity: abc123: author is X <x@y>. Fix: Recommit.",
		},
		{
			"warning with escapes",
			Finding{Rule: "verified-note", Severity: Warning, Problem: "100% of\nlines.", Fix: "Note it."},
			"::warning title=verified-note::verified-note: 100%25 of%0Alines. Fix: Note it.",
		},
		{
			"escapes in properties and fix",
			Finding{Rule: "r", File: "50%:\r\nx.go", Problem: "p.", Fix: "a\r\nb%"},
			"::error title=r,file=50%25%3A%0D%0Ax.go::r: 50%25:%0D%0Ax.go: p. Fix: a%0D%0Ab%25",
		},
	}
	for _, c := range cases {
		if got := c.f.Annotation(); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", c.name, got, c.want)
		}
	}
}
