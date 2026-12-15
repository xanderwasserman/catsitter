package repopolicy

import (
	"slices"
	"strings"
	"testing"
)

func TestParseAddedLines(t *testing.T) {
	diff := strings.Join([]string{
		"diff --git a/a.go b/a.go",
		"index 1111111..2222222 100644",
		"--- a/a.go",
		"+++ b/a.go",
		"@@ -3,0 +4,2 @@ func f() {",
		"+\tone()",
		"+++ counter",
		"@@ -10 +12 @@",
		"-old",
		"+new",
		"\\ No newline at end of file",
		"diff --git a/gone.go b/gone.go",
		"deleted file mode 100644",
		"--- a/gone.go",
		"+++ /dev/null",
		"@@ -1 +0,0 @@",
		"-package gone",
		"diff --git a/img.png b/img.png",
		"Binary files a/img.png and b/img.png differ",
		`diff --git "a/my dir/x.sh" "b/my dir/x.sh"`,
		`--- "a/my dir/x.sh"`,
		`+++ "b/my dir/x.sh"`,
		"@@ -0,0 +1 @@",
		"+echo hi",
		"",
	}, "\n")
	got, err := ParseAddedLines(strings.NewReader(diff))
	if err != nil {
		t.Fatal(err)
	}
	want := []AddedLine{
		{"a.go", 4, "\tone()"},
		{"a.go", 5, "++ counter"},
		{"a.go", 12, "new"},
		{"my dir/x.sh", 1, "echo hi"},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v\nwant %v", got, want)
	}
}

func TestParseAddedLinesRejectsBadHunk(t *testing.T) {
	if _, err := ParseAddedLines(strings.NewReader("diff --git a/a b/a\n+++ b/a\n@@ nonsense\n")); err == nil {
		t.Fatal("no error for a malformed hunk header")
	}
}

func TestParseAddedLinesKeepsHeaderLikeContent(t *testing.T) {
	diff := "diff --git a/a.txt b/a.txt\n" +
		"--- a/a.txt\n+++ b/a.txt\n" +
		"@@ -0,0 +1,2 @@\n" +
		"+++ b/evil.go\n" +
		"+--- a/evil.go\n"
	got, err := ParseAddedLines(strings.NewReader(diff))
	if err != nil {
		t.Fatal(err)
	}
	want := []AddedLine{{"a.txt", 1, "++ b/evil.go"}, {"a.txt", 2, "--- a/evil.go"}}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
