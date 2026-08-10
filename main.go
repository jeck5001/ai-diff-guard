package main

import (
	"os"

	"github.com/jeck5001/ai-diff-guard/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(2)
	}
}
