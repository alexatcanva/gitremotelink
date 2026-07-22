// gitremotelink prints a GitHub permalink for the code currently
// selected in the IDE, by piggybacking on the Claude Code extension's
// MCP WebSocket (discovered via ~/.claude/ide/<port>.lock).
package main

import (
	"context"
	"log"
	"os"

	"github.com/alexatcanva/gitremotelink/internal/gitremotelink"
)

func main() {
	ctx := context.Background()
	if err := gitremotelink.Main(ctx, os.Args[1:]); err != nil {
		log.Fatalf("error: %v", err)
	}
}
