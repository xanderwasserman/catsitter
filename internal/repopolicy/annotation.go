package repopolicy

import (
	"fmt"
	"strings"
)

// Annotation renders the finding as a one-line GitHub Actions workflow command.
func (f Finding) Annotation() string {
	level := "error"
	if f.Severity == Warning {
		level = "warning"
	}
	props := []string{"title=" + escapeProperty(f.Rule)}
	where := f.Commit
	if f.File != "" {
		props = append(props, "file="+escapeProperty(f.File))
		where = f.File
		if f.Line > 0 {
			props = append(props, fmt.Sprintf("line=%d", f.Line))
			where = fmt.Sprintf("%s:%d", f.File, f.Line)
		}
	}
	msg := f.Rule + ": "
	if where != "" {
		msg += where + ": "
	}
	msg += f.Problem + " Fix: " + f.Fix
	return "::" + level + " " + strings.Join(props, ",") + "::" + escapeData(msg)
}

var (
	dataEscaper     = strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A")
	propertyEscaper = strings.NewReplacer(":", "%3A", ",", "%2C")
)

func escapeData(s string) string { return dataEscaper.Replace(s) }

// escapeProperty escapes a value for a workflow command property, which also
// reserves ":" and ",".
func escapeProperty(s string) string { return propertyEscaper.Replace(escapeData(s)) }
