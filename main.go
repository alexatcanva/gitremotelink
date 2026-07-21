// gitremotelink prints a GitHub permalink for the code currently
// selected in the IDE, by piggybacking on the Claude Code extension's
// MCP WebSocket (discovered via ~/.claude/ide/<port>.lock).
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/alexatcanva/gitremotelink/pkg/claudeide"
	"github.com/alexatcanva/gitremotelink/pkg/gitlink"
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

	cwd, err := os.Getwd()
	if err != nil {
		return err
	}

	lock, err := claudeide.FindLockFile(cwd)
	if err != nil {
		return err
	}

	client, err := claudeide.Dial(ctx, lock)
	if err != nil {
		return err
	}
	defer client.Close()

	sel, err := client.LatestSelection(ctx)
	if err != nil {
		return err
	}

	// VS Code positions are zero-indexed; GitHub anchors are one-indexed.
	start := sel.Start.Line + 1
	end := sel.End.Line + 1
	if sel.IsEmpty {
		// Cursor only: link to the cursor's line.
		end = start
	} else if end > start && sel.End.Character == 0 {
		// Selections often end at column 0 of the next line; trim that.
		end--
	}

	link, err := gitlink.Build(sel.FilePath, start, end, useMain)
	if err != nil {
		return err
	}

	fmt.Println(link)
	return nil
}
