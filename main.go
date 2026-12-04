package main

import (
	"context"
	"fmt"
	"os"

	"github.com/alexatcanva/gitremotelink/internal/gitremotelink"
)

func main() {
	if err := gitremotelink.Main(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v", err)
		os.Exit(1)
	}
}
