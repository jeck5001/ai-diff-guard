package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/jeck5001/ai-diff-guard/internal/config"
	"github.com/jeck5001/ai-diff-guard/internal/diff"
	"github.com/jeck5001/ai-diff-guard/internal/engine"
	"github.com/jeck5001/ai-diff-guard/internal/output"
	"github.com/jeck5001/ai-diff-guard/internal/rules"
	"github.com/spf13/cobra"
)

var (
	flagRange    string
	flagDiffFile string
	flagThreshold int
	flagFormat   string
	flagConfig   string
	flagFailOn   string
)

var scanCmd = &cobra.Command{
	Use:   "scan",
	Short: "Scan git diff for risks",
	RunE:  runScan,
}

func init() {
	scanCmd.Flags().StringVar(&flagRange, "range", "", "Commit range to scan (e.g. HEAD~3..HEAD)")
	scanCmd.Flags().StringVar(&flagDiffFile, "diff-file", "", "Path to a diff file to scan")
	scanCmd.Flags().IntVar(&flagThreshold, "threshold", 70, "Risk score threshold (0-100)")
	scanCmd.Flags().StringVar(&flagFormat, "format", "text", "Output format: text / json")
	scanCmd.Flags().StringVar(&flagConfig, "config", ".ai-diff-guard.yaml", "Config file path")
	scanCmd.Flags().StringVar(&flagFailOn, "fail-on", "", "Fail on severity level: critical / high / medium / low")

	rootCmd.AddCommand(scanCmd)
}

func runScan(cmd *cobra.Command, args []string) error {
	// validate threshold
	if flagThreshold < 0 || flagThreshold > 100 {
		fmt.Fprintln(os.Stderr, "Error: --threshold must be between 0 and 100")
		os.Exit(2)
	}

	// validate format
	if flagFormat != "text" && flagFormat != "json" {
		fmt.Fprintln(os.Stderr, "Error: --format must be 'text' or 'json'")
		os.Exit(2)
	}

	// validate fail-on
	if flagFailOn != "" && flagFailOn != "critical" && flagFailOn != "high" && flagFailOn != "medium" && flagFailOn != "low" {
		fmt.Fprintln(os.Stderr, "Error: --fail-on must be one of: critical, high, medium, low")
		os.Exit(2)
	}

	// get diff content
	diffContent, err := getDiffContent()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		os.Exit(2)
		return nil
	}

	if diffContent == "" {
		if flagFormat == "json" {
			fmt.Println(`{"status":"pass","message":"No staged changes found"}`)
		} else {
			fmt.Println("No staged changes found.")
		}
		os.Exit(0)
	}

	// parse diff
	dr, err := diff.Parse(strings.NewReader(diffContent))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: failed to parse diff: %s\n", err)
		os.Exit(2)
		return nil
	}

	// load rules
	allRules := rules.DefaultRules()

	// load config
	cfg, err := config.Load(flagConfig)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		os.Exit(2)
		return nil
	}

	// apply config overrides
	warnings := cfg.ApplyToRules(allRules)
	for _, w := range warnings {
		fmt.Fprintf(os.Stderr, "Warning: %s\n", w)
	}

	// apply threshold from config if not explicitly set via flag
	threshold := flagThreshold
	if cfg.Threshold != nil && !cmd.Flags().Changed("threshold") {
		threshold = *cfg.Threshold
	}

	// run scan
	eng := engine.New(allRules)
	result := eng.Scan(dr, threshold)

	// output
	switch flagFormat {
	case "json":
		if err := output.RenderJSON(os.Stdout, result); err != nil {
			fmt.Fprintf(os.Stderr, "Error: failed to render JSON: %s\n", err)
			os.Exit(2)
		}
	default:
		output.RenderText(os.Stdout, result)
	}

	// determine exit code
	if flagFailOn != "" {
		sev := engine.Severity(flagFailOn)
		if engine.HasSeverity(result.Hits, sev) {
			os.Exit(1)
		}
		// also fail on higher severities
		if shouldFailOnHigher(sev, result.Hits) {
			os.Exit(1)
		}
	}

	if result.Status == "fail" {
		os.Exit(1)
	}

	return nil
}

func getDiffContent() (string, error) {
	if flagDiffFile != "" {
		data, err := os.ReadFile(flagDiffFile)
		if err != nil {
			return "", fmt.Errorf("cannot read diff file %s: %w", flagDiffFile, err)
		}
		return string(data), nil
	}

	// check git is available
	if _, err := exec.LookPath("git"); err != nil {
		return "", fmt.Errorf("git is not installed or not in PATH")
	}

	// check we're in a git repo
	checkCmd := exec.Command("git", "rev-parse", "--is-inside-work-tree")
	if out, err := checkCmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("not a git repository: %s", strings.TrimSpace(string(out)))
	}

	if flagRange != "" {
		gitCmd := exec.Command("git", "diff", flagRange)
		out, err := gitCmd.CombinedOutput()
		if err != nil {
			return "", fmt.Errorf("git diff %s failed: %s", flagRange, strings.TrimSpace(string(out)))
		}
		return string(out), nil
	}

	// default: staged diff
	gitCmd := exec.Command("git", "diff", "--staged")
	out, err := gitCmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git diff --staged failed: %s", strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

func shouldFailOnHigher(target engine.Severity, hits []engine.Hit) bool {
	order := map[engine.Severity]int{
		engine.SeverityCritical: 0,
		engine.SeverityHigh:     1,
		engine.SeverityMedium:   2,
		engine.SeverityLow:      3,
	}
	targetOrder := order[target]
	for _, h := range hits {
		if o, ok := order[h.Severity]; ok && o <= targetOrder {
			return true
		}
	}
	return false
}
