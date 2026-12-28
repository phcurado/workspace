package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"

	"github.com/urfave/cli/v3"

	"github.com/phcurado/workspace/internal/project"
)

func listCommand(root string) *cli.Command {
	flags := append(filterFlags(),
		&cli.StringFlag{Name: "format", Value: string(FormatName), Usage: "output format: name, path, or json"},
		&cli.BoolFlag{Name: "quiet", Aliases: []string{"q"}, Usage: "suppress output; exit 0 if at least one project matches, 1 otherwise"},
	)
	return &cli.Command{
		Name:  string(CommandList),
		Usage: "List projects (names, paths, or JSON)",
		Flags: flags,
		Action: func(ctx context.Context, cmd *cli.Command) error {
			if cmd.Args().Len() > 0 {
				return usageErr(fmt.Errorf("list: unexpected arguments: %v", cmd.Args().Slice()))
			}
			base := cmd.String("base")
			scope, err := resolveChangeScope(cmd.Bool("modified"), cmd.Bool("affected"), base)
			if err != nil {
				return usageErr(fmt.Errorf("list: %w", err))
			}
			format, err := parseFormat(cmd.String("format"), FormatName, FormatPath, FormatJSON)
			if err != nil {
				return usageErr(fmt.Errorf("list: %w", err))
			}
			langs, err := parseLanguages(cmd.StringSlice("lang"))
			if err != nil {
				return usageErr(fmt.Errorf("list: %w", err))
			}

			projects, g, err := project.Load(ctx, root)
			if err != nil {
				return &exitError{code: 1, err: fmt.Errorf("list: %w", err)}
			}
			selected, err := project.Filter(ctx, root, projects, g, project.FilterOptions{
				Scope:     scope,
				Base:      base,
				Head:      cmd.String("head"),
				Only:      cmd.StringSlice("project"),
				Languages: langs,
				Tags:      cmd.StringSlice("tag"),
			})
			if err != nil {
				if errors.Is(err, project.ErrUnknownProject) {
					return usageErr(fmt.Errorf("list: %w", err))
				}
				return &exitError{code: 1, err: fmt.Errorf("list: %w", err)}
			}

			if cmd.Bool("quiet") {
				if len(selected) == 0 {
					return &exitError{code: 1}
				}
				return nil
			}

			entries := make([]project.Project, 0, len(selected))
			for _, p := range projects {
				if selected[p.Name] {
					entries = append(entries, p)
				}
			}
			sort.Slice(entries, func(i, j int) bool { return entries[i].Name < entries[j].Name })

			stdout := cmd.Root().Writer
			switch format {
			case FormatJSON:
				b, err := json.Marshal(entries)
				if err != nil {
					return &exitError{code: 1, err: fmt.Errorf("list: %w", err)}
				}
				_, _ = fmt.Fprintln(stdout, string(b))
			case FormatPath:
				for _, e := range entries {
					_, _ = fmt.Fprintln(stdout, e.Path)
				}
			case FormatName:
				for _, e := range entries {
					_, _ = fmt.Fprintln(stdout, e.Name)
				}
			}
			return nil
		},
	}
}
