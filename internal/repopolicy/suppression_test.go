package repopolicy

import (
	"strings"
	"testing"
)

func TestSuppressionReason(t *testing.T) {
	cases := []struct {
		name string
		text string
		bare bool
	}{
		{"go bare", "\tx := f() " + nolintDirective, true},
		{"go bare with linter", "\tx := f() " + nolintDirective + ":errcheck", true},
		{"go bare, spaced", "\tx := f() // " + "nolint:errcheck", true},
		{"go reason", "\tx := f() " + nolintDirective + ":errcheck // closing a read-only file", false},
		{"shell bare", "\t" + shellcheckDirective + "SC2016", true},
		{"shell bare, several codes", shellcheckDirective + "SC2016,SC2034", true},
		{"shell reason", "\t" + shellcheckDirective + "SC2016 # the dollar is literal", false},
		{"ps bare", psDirective + "'PSAvoidUsingWriteHost', '')]", true},
		{"ps empty justification", psDirective + "'PSAvoidUsingWriteHost', '', Justification = '')]", true},
		{"ps justification", psDirective + "'PSAvoidUsingWriteHost', '', Justification = 'console output')]", false},
		{"ps trailing comment", psDirective + "'PSAvoidUsingWriteHost', '')] # console output", false},
		{"plain code", "\tcursor.Close()", false},
	}
	for _, c := range cases {
		pr := PullRequest{Added: []AddedLine{{Path: "f", Line: 7, Text: c.text}}}
		got := SuppressionReason{}.Check(pr)
		if (len(got) == 1) != c.bare || len(got) > 1 {
			t.Errorf("%s: findings %v, want flagged %v", c.name, got, c.bare)
			continue
		}
		if c.bare && (got[0].File != "f" || got[0].Line != 7 || got[0].Rule != "suppression-reason") {
			t.Errorf("%s: finding %+v", c.name, got[0])
		}
	}
}

func TestSuppressionReasonOnlyReadsAddedLines(t *testing.T) {
	diff := "diff --git a/install.sh b/install.sh\n" +
		"--- a/install.sh\n+++ b/install.sh\n" +
		"@@ -120,2 +120,4 @@\n" +
		" \t" + shellcheckDirective + "SC2016\n" +
		" \techo '$HOME'\n" +
		"+\techo done\n" +
		"+\t" + shellcheckDirective + "SC2034\n"
	added, err := ParseAddedLines(strings.NewReader(diff))
	if err != nil {
		t.Fatal(err)
	}
	got := SuppressionReason{}.Check(PullRequest{Added: added})
	if len(got) != 1 || got[0].File != "install.sh" || got[0].Line != 123 {
		t.Fatalf("findings %v, want only the added directive at install.sh:123", got)
	}
}
