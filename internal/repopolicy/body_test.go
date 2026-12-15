package repopolicy

import (
	"strings"
	"testing"
)

func TestProseWords(t *testing.T) {
	cases := []struct {
		name string
		body string
		want int
	}{
		{"plain", "Pause the cat when idle.", 5},
		{"bullets and punctuation", "- one\n- two\n\n| a | b |\n| --- | --- |", 4},
		{"image", "Before ![the cat asleep on the menu bar](docs/sleep.png) after", 2},
		{"html image", `Look <img src="docs/cat.png" alt="a very long description of a cat"> here`, 2},
		{"link keeps its text", "See [the release notes](https://example.com/a/b/c) now", 5},
		{"bare url", "See https://example.com/one/two now", 2},
		{"html comment", "Keep <!-- a long\ntemplate hint here --> this", 2},
		{"fenced code", "Run\n```sh\ngo test ./... and many more words\n```\ndone", 2},
		{"tilde fence", "Run\n~~~\nlots of words in here\n~~~\ndone", 2},
		{"linked image", "[![alt words here](img.png)](https://example.com) ok", 1},
	}
	for _, c := range cases {
		if got := ProseWords(c.body); got != c.want {
			t.Errorf("%s: ProseWords = %d, want %d", c.name, got, c.want)
		}
	}
}

func TestBodyLength(t *testing.T) {
	check := BodyLength{Limit: 150}
	atLimit := strings.Repeat("word ", 150)
	screenshots := atLimit + strings.Repeat("![a screenshot with a long caption](docs/cat.png)\n", 20) +
		"```\n" + strings.Repeat("log line\n", 100) + "```\n"

	for name, body := range map[string]string{"at limit": atLimit, "screenshots and code": screenshots} {
		if got := check.Check(PullRequest{Body: body}); len(got) != 0 {
			t.Errorf("%s: findings %v, want none", name, got)
		}
	}
	got := check.Check(PullRequest{Body: atLimit + "extra"})
	if len(got) != 1 || got[0].Rule != "pr-body-length" || got[0].Severity != Error {
		t.Fatalf("151 words: findings %v, want one error", got)
	}
}
