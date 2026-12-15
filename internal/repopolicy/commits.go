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

// CommitAttribution rejects tool attribution in commit messages: attribution
// trailers, "made with" style phrases naming a tool, and bot or agent addresses.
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

var attributionKeys = map[string]bool{
	"co-authored-by": true,
	"assisted-by":    true,
	"generated-by":   true,
	"ai-assisted":    true,
	"ai-generated":   true,
	"made-with":      true,
	"generated-with": true,
	"x-ai-assisted":  true,
	"x-ai-generated": true,
}

const toolName = `(?:claude|chatgpt|gpt(?:-?\d[\w.]*)?|copilot|codex|gemini|cursor[ -](?:agent|ai)|llms?|ai(?:[ -](?:assistant|agent|tool|model))?)`

var (
	trailerKey = regexp.MustCompile(`(?m)^[ \t]*([A-Za-z][A-Za-z0-9-]*)[ \t]*:`)
	// toolPhrase matches a verb such as "generated with" followed by a tool
	// name, optionally inside a Markdown link.
	toolPhrase = regexp.MustCompile(`(?i)\b(?:generated|made|created|written|built|produced|authored)\s+(?:with|by|using|via)\s+(?:(?:an?|the)\s+)?\[?` + toolName + `\b`)
	// madeWithCursor matches the attribution line "Made with Cursor", where no
	// further word follows the tool name, so "made with cursor keys" is left alone.
	madeWithCursor = regexp.MustCompile(`(?im)\bmade\s+with\s+\[?cursor\]?(?:\([^)\s]*\))?[^\w\n]*$`)
	addressText    = regexp.MustCompile(`[A-Za-z0-9._%+\-\[\]]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`)
	// botLocalPart matches the part of a bot address before the @, after any
	// numeric GitHub noreply prefix.
	botLocalPart = regexp.MustCompile(`(?i)^(?:.*\[bot\]|.*[-_.]bot|cursoragent|copilot|devin-ai-integration)$`)
	noreplyID    = regexp.MustCompile(`^\d+\+`)
)

var agentDomains = []string{"anthropic.com", "cursor.com", "cursor.sh", "openai.com"}

func attributionProblem(msg string) string {
	for _, m := range trailerKey.FindAllStringSubmatch(msg, -1) {
		if attributionKeys[strings.ToLower(m[1])] {
			return fmt.Sprintf("message has a %q trailer.", m[1])
		}
	}
	for _, re := range []*regexp.Regexp{toolPhrase, madeWithCursor} {
		if m := re.FindString(msg); m != "" {
			return fmt.Sprintf("message says %q.", strings.TrimSpace(m))
		}
	}
	for _, addr := range addressText.FindAllString(msg, -1) {
		if isBotAddress(addr) {
			return fmt.Sprintf("message names the address %s.", addr)
		}
	}
	return ""
}

func isBotAddress(addr string) bool {
	local, domain, _ := strings.Cut(strings.ToLower(addr), "@")
	if botLocalPart.MatchString(noreplyID.ReplaceAllString(local, "")) {
		return true
	}
	for _, d := range agentDomains {
		if domain == d || strings.HasSuffix(domain, "."+d) {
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
