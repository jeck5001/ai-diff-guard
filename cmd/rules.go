package cmd

import (
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/jeck5001/ai-diff-guard/internal/rules"
	"github.com/spf13/cobra"
)

var rulesCmd = &cobra.Command{
	Use:   "rules",
	Short: "Manage rules",
}

var rulesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all built-in rules",
	Run:   runRulesList,
}

func init() {
	rulesCmd.AddCommand(rulesListCmd)
	rootCmd.AddCommand(rulesCmd)
}

func runRulesList(cmd *cobra.Command, args []string) {
	allRules := rules.DefaultRules()

	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "RULE_ID\tSEVERITY\tSCORE\tDESCRIPTION")
	fmt.Fprintln(w, strings.Repeat("-", 15)+"\t"+strings.Repeat("-", 8)+"\t"+strings.Repeat("-", 5)+"\t"+strings.Repeat("-", 40))

	for _, r := range allRules {
		fmt.Fprintf(w, "%s\t%s\t%d\t%s\n",
			r.ID(),
			strings.ToUpper(string(r.GetSeverity())),
			r.GetScore(),
			r.Description(),
		)
	}
	w.Flush()
}
