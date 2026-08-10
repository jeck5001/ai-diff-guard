package output

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/jeck5001/ai-diff-guard/internal/engine"
)

func RenderText(w io.Writer, result *engine.ScanResult) {
	fmt.Fprintln(w, "ai-diff-guard scan result")
	fmt.Fprintln(w, strings.Repeat("\u2550", 25))
	fmt.Fprintln(w)

	fmt.Fprintf(w, "Risk Score: %3d/100    Status: %s (threshold: %d)\n",
		result.RiskScore, strings.ToUpper(result.Status), result.Threshold)
	fmt.Fprintf(w, "Files: %d    Additions: +%d    Deletions: -%d\n",
		result.FilesChanged, result.Additions, result.Deletions)
	fmt.Fprintln(w)

	if len(result.Hits) == 0 {
		fmt.Fprintln(w, "No rules matched. All clear.")
		return
	}

	// count unique rules
	ruleSet := make(map[string]bool)
	for _, h := range result.Hits {
		ruleSet[h.RuleID] = true
	}
	fmt.Fprintf(w, "Hits (%d rules matched):\n", len(ruleSet))
	fmt.Fprintln(w, strings.Repeat("\u2500", 22))
	fmt.Fprintln(w)

	// sort hits by severity order then rule ID
	sorted := make([]engine.Hit, len(result.Hits))
	copy(sorted, result.Hits)
	sort.Slice(sorted, func(i, j int) bool {
		oi := severityOrder(sorted[i].Severity)
		oj := severityOrder(sorted[j].Severity)
		if oi != oj {
			return oi < oj
		}
		return sorted[i].RuleID < sorted[j].RuleID
	})

	for _, hit := range sorted {
		sevLabel := strings.ToUpper(string(hit.Severity))
		fmt.Fprintf(w, "  [%s] %s (%d pts)\n", sevLabel, hit.RuleID, hit.Score)

		location := hit.File
		if hit.Line != nil {
			location = fmt.Sprintf("%s:%d", hit.File, *hit.Line)
		}
		fmt.Fprintf(w, "    %s\n", location)

		if hit.Line != nil {
			fmt.Fprintf(w, "    \u2502 %s\n", hit.Evidence)
		}

		fmt.Fprintf(w, "    \u2192 Action: %s\n", strings.Join(hit.Actions, ", "))
		fmt.Fprintln(w)
	}

	if len(result.Actions) > 0 {
		fmt.Fprintln(w, "Suggested Actions:")
		for _, a := range result.Actions {
			fmt.Fprintf(w, "  [ ] %s\n", actionDescription(a))
		}
	}
}

func severityOrder(s engine.Severity) int {
	switch s {
	case engine.SeverityCritical:
		return 0
	case engine.SeverityHigh:
		return 1
	case engine.SeverityMedium:
		return 2
	case engine.SeverityLow:
		return 3
	default:
		return 4
	}
}

func actionDescription(action string) string {
	switch action {
	case "security_review":
		return "Run security review on flagged files"
	case "check_secrets":
		return "Check for exposed secrets/credentials"
	case "backup_db":
		return "Back up database before applying migration"
	case "run_tests":
		return "Run test suite"
	case "review_pipeline":
		return "Review CI/CD pipeline changes"
	case "review_config":
		return "Review deployment configuration"
	case "check_deps":
		return "Review dependency changes"
	case "add_error_handling":
		return "Add proper error handling"
	case "review_before_merge":
		return "Review TODOs/FIXMEs before merge"
	case "split_changes":
		return "Consider splitting large changes"
	default:
		return action
	}
}
