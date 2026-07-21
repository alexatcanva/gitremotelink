// gitremotelink prints a GitHub permalink for the code currently
// selected in the IDE, by piggybacking on the Claude Code extension's
// MCP WebSocket (discovered via ~/.claude/ide/<port>.lock).
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/alexatcanva/gitremotelink/internal/gitlink"

	"github.com/alexbathome/clawdybackride/client"
	"github.com/alexbathome/clawdybackride/ide"
)

func main() {
	useMain := flag.Bool("main", false,
		"link to the repo's default branch (main/master) instead of the current commit SHA")
	flag.Parse()

	if err := run(*useMain); err != nil {
		fmt.Fprintln(os.Stderr, "gitremotelink:", err)
		os.Exit(1)
	}
}

func run(useMain bool) error {
	ctx := context.Background()

	
}
