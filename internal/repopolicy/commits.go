package repopolicy

import (
	"fmt"
	"regexp"
	"strings"
)

const (
	webFlowName  = "GitHub"
	webFlowEmail = "noreply@github.com"
)

// CommitIdentity requires every commit to be authored and committed by the owner.
// GitHub's web-flow committer is accepted when the owner is the author.
type CommitIdentity struct{}

func (CommitIdentity) Rule() string  { return "commit-identity" }
func (CommitIdentity) OwnOnly() bool { return true }

func (c CommitIdentity) Check(pr PullRequest) []Finding {
	var out []Finding
	fix := fmt.Sprintf("Recommit with author and committer %s <%s>.", ownerName, ownerEmail)
	for _, cm := range pr.Commits {
		authorOK := isOwner(cm.AuthorName, cm.AuthorEmail)
		if !authorOK {
			out = append(out, c.finding(cm, "author", cm.AuthorName, cm.AuthorEmail, fix))
		}
		webFlow := cm.CommitterName == webFlowName && cm.CommitterEmail == webFlowEmail
		if !isOwner(cm.CommitterName, cm.CommitterEmail) && !(webFlow && authorOK) {
			out = append(out, c.finding(cm, "committer", cm.CommitterName, cm.CommitterEmail, fix))
		}
	}
	return out
}

func (c CommitIdentity) finding(cm Commit, role, name, email, fix string) Finding {
	return Finding{
		Rule:    c.Rule(),
		Commit:  short(cm.SHA),
		Problem: fmt.Sprintf("%s is %s <%s>.", role, name, email),
		Fix:     fix,
	}
}

func isOwner(name, email string) bool { return name == ownerName && email == ownerEmail }

// CommitAttribution rejects tool attribution in commit messages: co-author or
// tool trailers, "made with" style phrases, and bot or agent addresses.
type CommitAttribution struct{}

func (CommitAttribution) Rule() string  { return "commit-attribution" }
func (CommitAttribution) OwnOnly() bool { return true }

func (c CommitAttribution) Check(pr PullRequest) []Finding {
	var out []Finding
	for _, cm := range pr.Commits {
		if problem := attributionProblem(cm.Message); problem != "" {
			out = append(out, Finding{
				Rule:    c.Rule(),
				Commit:  short(cm.SHA),
				Problem: problem,
				Fix:     "Reword the commit message without the attribution line.",
			})
		}
	}
	return out
}

const toolPattern = `(?:ai|cursor|claude|copilot|codex|chatgpt|gpt|gemini|llm|assistant|agent)`

var (
	trailerLine     = regexp.MustCompile(`(?m)^[ \t]*([A-Za-z][A-Za-z0-9]*(?:-[A-Za-z0-9]+)*)[ \t]*:[ \t]*\S`)
	attributionText = regexp.MustCompile(`(?i)\b(?:generated|made|written|created|authored|built)\s+(?:with|by|using|in)\s+\W{0,2}(?:an?\s+)?` + toolPattern + `\b`)
	addressText     = regexp.MustCompile(`[A-Za-z0-9._%+\-\[\]]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)
	wordSplit       = regexp.MustCompile(`[^a-z0-9]+`)
	toolWord        = regexp.MustCompile(`^` + toolPattern + `$`)
)

var trailerKeyWords = map[string]bool{"generated": true, "assisted": true}

var addressWords = map[string]bool{"bot": true, "anthropic": true, "openai": true}

func attributionProblem(msg string) string {
	for _, m := range trailerLine.FindAllStringSubmatch(msg, -1) {
		key := strings.ToLower(m[1])
		if key == "co-authored-by" {
			return fmt.Sprintf("message has a %q trailer.", m[1])
		}
		for _, w := range strings.Split(key, "-") {
			if toolWord.MatchString(w) || trailerKeyWords[w] {
				return fmt.Sprintf("message has a %q trailer.", m[1])
			}
		}
	}
	if m := attributionText.FindString(msg); m != "" {
		return fmt.Sprintf("message says %q.", m)
	}
	for _, addr := range addressText.FindAllString(msg, -1) {
		if isBotAddress(addr) {
			return fmt.Sprintf("message names the address %s.", addr)
		}
	}
	return ""
}

func isBotAddress(addr string) bool {
	lower := strings.ToLower(addr)
	if strings.Contains(lower, "[bot]") {
		return true
	}
	for _, w := range wordSplit.Split(lower, -1) {
		if toolWord.MatchString(w) || addressWords[w] || strings.HasSuffix(w, "bot") {
			return true
		}
	}
	return false
}

func short(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}
