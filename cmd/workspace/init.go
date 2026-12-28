package main

import (
	"context"
	"flag"
	"fmt"
	"io"

	"github.com/phcurado/workspace/internal/config"
)

func runInit(_ context.Context, args []string, root string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet(string(CommandInit), flag.ContinueOnError)
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if len(fs.Args()) > 0 {
		_, _ = fmt.Fprintf(stderr, "init: unexpected arguments: %v\n", fs.Args())
		return 2
	}

	if _, err := config.WriteStarter(root); err != nil {
		_, _ = fmt.Fprintf(stderr, "init: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintf(stdout, "created %s\n", config.Filename)
	return 0
}
