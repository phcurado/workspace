package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"

	"github.com/phcurado/workspace/internal/ecosystem"
	"github.com/phcurado/workspace/internal/graph"
	"github.com/phcurado/workspace/internal/project"
	"github.com/phcurado/workspace/internal/render"
)

func runGraph(ctx context.Context, args []string, root string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet(string(CommandGraph), flag.ContinueOnError)
	fs.SetOutput(stderr)
	var base, head, rawFormat string
	fs.StringVar(&base, "base", "", "git base ref; when set, projects are annotated with change status")
	fs.StringVar(&head, "head", "", "git head ref (defaults to working tree)")
	fs.StringVar(&rawFormat, "format", string(FormatTree), "output format: tree or json")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if len(fs.Args()) > 0 {
		_, _ = fmt.Fprintf(stderr, "graph: unexpected arguments: %v\n", fs.Args())
		return 2
	}
	format, err := parseFormat(rawFormat, FormatTree, FormatJSON)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "graph: %v\n", err)
		return 2
	}

	projects, err := project.Discover(ctx, root)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "graph: %v\n", err)
		return 1
	}
	g, err := project.BuildGraph(projects)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "graph: %v\n", err)
		return 1
	}

	showStatus := base != ""
	var status graph.StatusSet
	if showStatus {
		status, err = project.EvaluateChanges(ctx, root, base, head, projects, g)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "graph: %v\n", err)
			return 1
		}
	}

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
			_, _ = fmt.Fprintf(stderr, "graph: %v\n", err)
			return 1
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
	return 0
}
