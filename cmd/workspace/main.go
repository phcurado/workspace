// Command workspace manages polyglot monorepos by discovering projects,
// building their dependency graph, and delegating commands in dependency order.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/phcurado/workspace/internal/git"
)

var version = "dev"

func main() {
	os.Exit(run())
}

func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	root, _, err := git.RepoRoot(ctx, cwd)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return execute(ctx, os.Args[1:], root, os.Stdout, os.Stderr)
}
