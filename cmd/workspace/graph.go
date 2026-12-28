package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/urfave/cli/v3"

	"github.com/phcurado/workspace/internal/ecosystem"
	"github.com/phcurado/workspace/internal/graph"
	"github.com/phcurado/workspace/internal/project"
	"github.com/phcurado/workspace/internal/render"
)

func graphCommand(root string) *cli.Command {
	return &cli.Command{
		Name:  string(CommandGraph),
		Usage: "Print the project dependency graph",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "base", Usage: "git base ref; when set, projects are annotated with change status"},
			&cli.StringFlag{Name: "head", Usage: "git head ref (defaults to working tree)"},
			&cli.StringFlag{Name: "format", Value: string(FormatTree), Usage: "output format: tree or json"},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			if cmd.Args().Len() > 0 {
				return usageErr(fmt.Errorf("graph: unexpected arguments: %v", cmd.Args().Slice()))
			}
			format, err := parseFormat(cmd.String("format"), FormatTree, FormatJSON)
			if err != nil {
				return usageErr(fmt.Errorf("graph: %w", err))
			}

			projects, err := project.Discover(ctx, root)
			if err != nil {
				return &exitError{code: 1, err: fmt.Errorf("graph: %w", err)}
			}
			g, err := project.BuildGraph(projects)
			if err != nil {
				return &exitError{code: 1, err: fmt.Errorf("graph: %w", err)}
			}

			base := cmd.String("base")
			showStatus := base != ""
			var status graph.StatusSet
			if showStatus {
				status, err = project.EvaluateChanges(ctx, root, base, cmd.String("head"), projects, g)
				if err != nil {
					return &exitError{code: 1, err: fmt.Errorf("graph: %w", err)}
				}
			}

			stdout := cmd.Root().Writer
			switch format {
			case FormatJSON:
				type jsonNode struct {
					Name      string               `json:"name"`
					Path      string               `json:"path"`
					Languages []ecosystem.Language `json:"languages"`
					Deps      []string             `json:"deps"`
					Tags      []string             `json:"tags,omitempty"`
					Status    graph.ChangeStatus   `json:"status,omitempty"`
				}
				out := make([]jsonNode, len(projects))
				for i, p := range projects {
					var st graph.ChangeStatus
					if showStatus {
						st = status.StatusOf(p.Name)
					}
					out[i] = jsonNode{
						Name:      p.Name,
						Path:      p.Path,
						Languages: p.Languages,
						Deps:      p.Deps,
						Tags:      p.Tags,
						Status:    st,
					}
				}
				b, err := json.Marshal(out)
				if err != nil {
					return &exitError{code: 1, err: fmt.Errorf("graph: %w", err)}
				}
				_, _ = fmt.Fprintln(stdout, string(b))
			case FormatTree:
				nodes := make([]render.Node, len(projects))
				for i, p := range projects {
					nodes[i] = render.Node{
						Name:      p.Name,
						Languages: p.Languages,
						Deps:      p.Deps,
						Status:    status.StatusOf(p.Name),
					}
				}
				render.Tree(stdout, nodes, render.Options{ShowStatus: showStatus})
			}
			return nil
		},
	}
}
