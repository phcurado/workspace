package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"sort"

	"github.com/phcurado/workspace/internal/project"
)

func runList(ctx context.Context, args []string, root string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet(string(CommandList), flag.ContinueOnError)
	fs.SetOutput(stderr)
	var modified, affected bool
	var base, head, rawFormat string
	var langs languageListFlag
	var tags stringListFlag
	fs.BoolVar(&modified, "modified", false, "only directly modified projects (requires --base)")
	fs.BoolVar(&affected, "affected", false, "modified and transitively dependent projects (requires --base)")
	fs.StringVar(&base, "base", "", "git base ref")
	fs.StringVar(&head, "head", "", "git head ref (defaults to working tree)")
	fs.Var(&langs, "lang", "filter by language (repeatable)")
	fs.Var(&tags, "tag", "filter by tag from workspace.toml (repeatable)")
	fs.StringVar(&rawFormat, "format", string(FormatName), "output format: name, path, or json")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if len(fs.Args()) > 0 {
		_, _ = fmt.Fprintf(stderr, "list: unexpected arguments: %v\n", fs.Args())
		return 2
	}
	scope, err := resolveChangeScope(modified, affected, base)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "list: %v\n", err)
		return 2
	}
	format, err := parseFormat(rawFormat, FormatName, FormatPath, FormatJSON)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "list: %v\n", err)
		return 2
	}

	projects, err := project.Discover(ctx, root)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "list: %v\n", err)
		return 1
	}
	g, err := project.BuildGraph(projects)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "list: %v\n", err)
		return 1
	}
	selected, err := project.Filter(ctx, root, projects, g, project.FilterOptions{
		Scope:     scope,
		Base:      base,
		Head:      head,
		Languages: langs,
		Tags:      tags,
	})
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "list: %v\n", err)
		return 1
	}

	entries := make([]project.Project, 0, len(selected))
	for _, p := range projects {
		if selected[p.Name] {
			entries = append(entries, p)
		}
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name < entries[j].Name })

	switch format {
	case FormatJSON:
		b, err := json.Marshal(entries)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "list: %v\n", err)
			return 1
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
	return 0
}
