package repopolicy

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
)

var hunkHeader = regexp.MustCompile(`^@@ -\d+(?:,\d+)? \+(\d+)(?:,\d+)? @@`)

// ParseAddedLines returns the added lines of a unified diff produced by git diff.
func ParseAddedLines(r io.Reader) ([]AddedLine, error) {
	var out []AddedLine
	path := ""
	next := 0
	inHunk := false
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "diff --git "):
			path, inHunk = "", false
		case !inHunk && strings.HasPrefix(line, "+++ "):
			path = diffPath(strings.TrimPrefix(line, "+++ "))
		case strings.HasPrefix(line, "@@"):
			m := hunkHeader.FindStringSubmatch(line)
			if m == nil {
				return nil, fmt.Errorf("malformed hunk header %q", line)
			}
			next, _ = strconv.Atoi(m[1])
			inHunk = true
		case inHunk && strings.HasPrefix(line, "+"):
			if path != "" {
				out = append(out, AddedLine{Path: path, Line: next, Text: line[1:]})
			}
			next++
		case inHunk && strings.HasPrefix(line, " "):
			next++
		}
	}
	return out, sc.Err()
}

func diffPath(s string) string {
	s = strings.TrimSuffix(s, "\t")
	if s == "/dev/null" {
		return ""
	}
	if strings.HasPrefix(s, `"`) {
		if u, err := strconv.Unquote(s); err == nil {
			s = u
		}
	}
	return strings.TrimPrefix(s, "b/")
}
