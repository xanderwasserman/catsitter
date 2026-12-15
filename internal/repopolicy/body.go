package repopolicy

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// BodyLength limits the pull request description to Limit prose words.
type BodyLength struct{ Limit int }

func (BodyLength) Rule() string  { return "pr-body-length" }
func (BodyLength) OwnOnly() bool { return true }

func (b BodyLength) Check(pr PullRequest) []Finding {
	n := ProseWords(pr.Body)
	if n <= b.Limit {
		return nil
	}
	return []Finding{{
		Rule:    b.Rule(),
		Problem: fmt.Sprintf("PR body has %d prose words, over the limit of %d.", n, b.Limit),
		Fix:     fmt.Sprintf("Shorten the PR description to %d words; images, links, code blocks and HTML comments are not counted.", b.Limit),
	}}
}

var (
	htmlComment = regexp.MustCompile(`(?s)<!--.*?-->`)
	image       = regexp.MustCompile(`!\[[^\]]*\](?:\([^)]*\)|\[[^\]]*\])`)
	link        = regexp.MustCompile(`\[([^\]]*)\](?:\([^)]*\)|\[[^\]]*\])`)
	linkDef     = regexp.MustCompile(`(?m)^[ \t]*\[[^\]]+\]:[ \t]*\S.*$`)
	htmlTag     = regexp.MustCompile(`</?[A-Za-z][^>]*>`)
	bareURL     = regexp.MustCompile(`\bhttps?://\S+`)
)

// ProseWords counts the words in a Markdown body, ignoring fenced code,
// HTML comments and tags, images, link targets and bare URLs.
func ProseWords(body string) int {
	text := htmlComment.ReplaceAllString(stripFences(body), " ")
	text = image.ReplaceAllString(text, " ")
	text = link.ReplaceAllString(text, "$1")
	text = linkDef.ReplaceAllString(text, " ")
	text = htmlTag.ReplaceAllString(text, " ")
	text = bareURL.ReplaceAllString(text, " ")
	n := 0
	for _, f := range strings.Fields(text) {
		if strings.IndexFunc(f, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) >= 0 {
			n++
		}
	}
	return n
}

func stripFences(body string) string {
	var kept []string
	fence := ""
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		switch {
		case fence != "":
			if strings.HasPrefix(trimmed, fence) {
				fence = ""
			}
		case strings.HasPrefix(trimmed, "```"):
			fence = "```"
		case strings.HasPrefix(trimmed, "~~~"):
			fence = "~~~"
		default:
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}
