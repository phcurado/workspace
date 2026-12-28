package main

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"

	"github.com/phcurado/workspace/internal/config"
)

func initCommand(root string) *cli.Command {
	return &cli.Command{
		Name:  string(CommandInit),
		Usage: "Create a starter workspace.toml at the repository root",
		Action: func(_ context.Context, cmd *cli.Command) error {
			if cmd.Args().Len() > 0 {
				return usageErr(fmt.Errorf("init: unexpected arguments: %v", cmd.Args().Slice()))
			}
			if _, err := config.WriteStarter(root); err != nil {
				return &exitError{code: 1, err: fmt.Errorf("init: %w", err)}
			}
			_, _ = fmt.Fprintf(cmd.Root().Writer, "created %s\n", config.Filename)
			return nil
		},
	}
}
