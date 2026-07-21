package gitremotelink

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"

	"github.com/alexatcanva/gitremotelink/internal/gitlink"
	"github.com/alexbathome/clawdybackride"
	"github.com/alexbathome/clawdybackride/client"
)

func Main(ctx context.Context, args []string) error {
	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt, os.Kill)
	defer cancel()
	var (
		fs = flag.NewFlagSet("gitremotelink", flag.ContinueOnError)

		useMain = fs.Bool("main", false, "link to the repo's default branch (main/master) instead of the current commit SHA")
	)
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("parsing flags: %w", err)
	}

	sel, err := clawdybackride.LatestSelection(ctx)
	if err != nil {
		return fmt.Errorf("getting latest selection: %w", err)
	}

	start, end := cleanSelection(sel)
	link, err := gitlink.Build(sel.FilePath, start, end, *useMain)
	if err != nil {
		return fmt.Errorf("building git link: %w", err)
	}

	fmt.Fprintln(os.Stdout, link)
	return nil

}

func cleanSelection(sel client.Selection) (start, end int) {
	// VS Code positions are zero-indexed; GitHub anchors are one-indexed.
	start, end = sel.Start.Line+1, sel.End.Line+1
	if sel.IsEmpty {
		end = start
	} else if end > start && sel.End.Character == 0 {
		end--
	}
	return
}
