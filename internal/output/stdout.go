package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/vhco/upgrade-guard/internal/analyst"
)

// WriteStdout writes the analysis result to the given writer as formatted text.
func WriteStdout(w io.Writer, result *analyst.AnalysisResult) error {
	if result.RawMarkdown != "" {
		_, err := fmt.Fprintln(w, result.RawMarkdown)
		return err
	}

	if _, err := fmt.Fprintf(w, "🛡️ Upgrade Guard — Risk Assessment (level: %s)\n", result.GuardLevel); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(w, strings.Repeat("=", 60)); err != nil {
		return err
	}

	for _, a := range result.Assessments {
		riskIcon := riskIcon(a.Risk)
		if _, err := fmt.Fprintf(w, "\n%s %s  %s → %s  %s %s\n",
			riskIcon, a.Component.Name,
			a.Component.FromVersion, a.Component.ToVersion,
			strings.ToUpper(string(a.Risk)), "RISK"); err != nil {
			return err
		}
		if _, err := fmt.Fprintln(w, strings.Repeat("-", 40)); err != nil {
			return err
		}
		text := a.Summary
		if a.Markdown != "" {
			text = a.Markdown
		}
		if _, err := fmt.Fprintln(w, text); err != nil {
			return err
		}
	}

	return nil
}

func riskIcon(r analyst.RiskLevel) string {
	switch r {
	case analyst.RiskHigh:
		return "🔴"
	case analyst.RiskMedium:
		return "🟡"
	default:
		return "🟢"
	}
}
