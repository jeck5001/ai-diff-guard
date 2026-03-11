package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

var (
	flagHookType  string
	flagUninstall bool
)

const hookMarkerStart = "# >>> ai-diff-guard hook >>>"
const hookMarkerEnd = "# <<< ai-diff-guard hook <<<"

var hookCmd = &cobra.Command{
	Use:   "install-hook",
	Short: "Install git hook for automatic scanning",
	RunE:  runInstallHook,
}

func init() {
	hookCmd.Flags().StringVar(&flagHookType, "type", "pre-commit", "Hook type: pre-commit or pre-push")
	hookCmd.Flags().BoolVar(&flagUninstall, "uninstall", false, "Remove the hook")

	rootCmd.AddCommand(hookCmd)
}

func runInstallHook(cmd *cobra.Command, args []string) error {
	if flagHookType != "pre-commit" && flagHookType != "pre-push" {
		fmt.Fprintln(os.Stderr, "Error: --type must be 'pre-commit' or 'pre-push'")
		os.Exit(2)
	}

	// find .git/hooks directory
	gitDir, err := findGitDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %s\n", err)
		os.Exit(2)
		return nil
	}

	hooksDir := filepath.Join(gitDir, "hooks")
	if err := os.MkdirAll(hooksDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Error: cannot create hooks directory: %s\n", err)
		os.Exit(2)
		return nil
	}

	hookPath := filepath.Join(hooksDir, flagHookType)

	if flagUninstall {
		return uninstallHook(hookPath)
	}
	return installHook(hookPath)
}

func findGitDir() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("cannot get working directory: %w", err)
	}

	for {
		gitPath := filepath.Join(dir, ".git")
		if info, err := os.Stat(gitPath); err == nil && info.IsDir() {
			return gitPath, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", fmt.Errorf("not a git repository (no .git directory found)")
}

func installHook(hookPath string) error {
	hookContent := fmt.Sprintf(`%s
ai-diff-guard scan --threshold 70
%s`, hookMarkerStart, hookMarkerEnd)

	existing, err := os.ReadFile(hookPath)
	if err == nil {
		// hook file exists
		content := string(existing)
		if strings.Contains(content, hookMarkerStart) {
			fmt.Printf("Hook already installed at %s\n", hookPath)
			return nil
		}
		// append to existing hook
		content = content + "\n\n" + hookContent + "\n"
		if err := os.WriteFile(hookPath, []byte(content), 0755); err != nil {
			fmt.Fprintf(os.Stderr, "Error: cannot write hook file: %s\n", err)
			os.Exit(2)
		}
		fmt.Printf("Hook appended to existing %s\n", hookPath)
	} else {
		// create new hook file
		content := "#!/bin/sh\n\n" + hookContent + "\n"
		if err := os.WriteFile(hookPath, []byte(content), 0755); err != nil {
			fmt.Fprintf(os.Stderr, "Error: cannot write hook file: %s\n", err)
			os.Exit(2)
		}
		fmt.Printf("Hook installed at %s\n", hookPath)
	}
	return nil
}

func uninstallHook(hookPath string) error {
	existing, err := os.ReadFile(hookPath)
	if err != nil {
		fmt.Println("No hook found to uninstall.")
		return nil
	}

	content := string(existing)
	if !strings.Contains(content, hookMarkerStart) {
		fmt.Println("No ai-diff-guard hook found to uninstall.")
		return nil
	}

	// remove the hook content between markers
	startIdx := strings.Index(content, hookMarkerStart)
	endIdx := strings.Index(content, hookMarkerEnd)
	if startIdx == -1 || endIdx == -1 {
		fmt.Println("No ai-diff-guard hook found to uninstall.")
		return nil
	}

	newContent := content[:startIdx] + content[endIdx+len(hookMarkerEnd):]
	newContent = strings.TrimRight(newContent, "\n") + "\n"

	// if only shebang remains, remove the file
	trimmed := strings.TrimSpace(newContent)
	if trimmed == "#!/bin/sh" || trimmed == "" {
		if err := os.Remove(hookPath); err != nil {
			fmt.Fprintf(os.Stderr, "Error: cannot remove hook file: %s\n", err)
			os.Exit(2)
		}
		fmt.Printf("Hook removed: %s\n", hookPath)
		return nil
	}

	if err := os.WriteFile(hookPath, []byte(newContent), 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Error: cannot write hook file: %s\n", err)
		os.Exit(2)
	}
	fmt.Printf("ai-diff-guard hook removed from %s\n", hookPath)
	return nil
}
