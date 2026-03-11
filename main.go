package main

import (
	"os"

	"github.com/jfwang/ai-diff-guard/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(2)
	}
}
