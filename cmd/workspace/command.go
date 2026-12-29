package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/phcurado/workspace/internal/ecosystem"
	"github.com/phcurado/workspace/internal/graph"
	"github.com/phcurado/workspace/internal/project"
)

// Command identifies a supported CLI subcommand.
type Command string

const (
	CommandInit  Command = "init"
	CommandGraph Command = "graph"
	CommandList  Command = "list"
	CommandRun   Command = "run"
)

// Format identifies a supported CLI output format.
type Format string

const (
	FormatTree Format = "tree"
	FormatName Format = "name"
	FormatPath Format = "path"
	FormatJSON Format = "json"
)

type exitError struct {
	code int
	err  error
}

func (e *exitError) Error() string {
	if e.err == nil {
		return ""
	}
	return e.err.Error()
}

func (e *exitError) Unwrap() error { return e.err }

func usageErr(err error) error { return &exitError{code: 2, err: err} }

func execute(ctx context.Context, args []string, root string, stdout, stderr io.Writer) int {
	notFound := false
	app := &cli.Command{
		Name:                  "workspace",
		Usage:                 "Manage polyglot monorepos with minimal setup",
		Version:               version,
		Writer:                stdout,
		ErrWriter:             stderr,
		EnableShellCompletion: true,
		ExitErrHandler:        func(context.Context, *cli.Command, error) {},
		CommandNotFound: func(_ context.Context, _ *cli.Command, name string) {
			notFound = true
			_, _ = fmt.Fprintf(stderr, "unknown command: %s\n", name)
		},
		Commands: []*cli.Command{
			initCommand(root),
			graphCommand(root),
			listCommand(root),
			runCommand(root),
		},
	}

	if len(args) == 0 {
		app.Writer = stderr
		_ = cli.ShowAppHelp(app)
		return 2
	}

	err := app.Run(ctx, append([]string{"workspace"}, args...))
	if err == nil {
		if notFound {
			return 2
		}
		return 0
	}

	var exitErr *exitError
	if errors.As(err, &exitErr) {
		if exitErr.err != nil {
			_, _ = fmt.Fprintln(stderr, exitErr.err)
		}
		return exitErr.code
	}

	_, _ = fmt.Fprintln(stderr, err)
	return 2
}

func parseFormat(raw string, allowed ...Format) (Format, error) {
	f := Format(raw)
	if slices.Contains(allowed, f) {
		return f, nil
	}
	names := make([]string, len(allowed))
	for i, a := range allowed {
		names[i] = string(a)
	}
	return "", fmt.Errorf("--format must be one of %s (got %q)", strings.Join(names, ", "), raw)
}

func parseLanguages(raw []string) ([]ecosystem.Language, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	out := make([]ecosystem.Language, len(raw))
	for i, s := range raw {
		lang, err := ecosystem.ParseLanguage(s)
		if err != nil {
			return nil, err
		}
		out[i] = lang
	}
	return out, nil
}

func resolveChangeScope(modified, affected bool, base string) (project.ChangeScope, error) {
	if modified && affected {
		return "", errors.New("--modified and --affected cannot be combined")
	}
	if (modified || affected) && base == "" {
		return "", errors.New("--modified and --affected require --base (or WORKSPACE_BASE)")
	}
	switch {
	case affected:
		return project.ScopeAffected, nil
	case modified:
		return project.ScopeModified, nil
	default:
		return project.ScopeAll, nil
	}
}

func loadFilteredProjects(ctx context.Context, cmd *cli.Command, root string, name Command) ([]project.Project, *graph.Graph, map[string]bool, error) {
	base := cmd.String("base")
	scope, err := resolveChangeScope(cmd.Bool("modified"), cmd.Bool("affected"), base)
	if err != nil {
		return nil, nil, nil, usageErr(fmt.Errorf("%s: %w", name, err))
	}
	langs, err := parseLanguages(cmd.StringSlice("lang"))
	if err != nil {
		return nil, nil, nil, usageErr(fmt.Errorf("%s: %w", name, err))
	}

	projects, g, err := project.Load(ctx, root)
	if err != nil {
		return nil, nil, nil, &exitError{code: 1, err: fmt.Errorf("%s: %w", name, err)}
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
			return nil, nil, nil, usageErr(fmt.Errorf("%s: %w", name, err))
		}
		return nil, nil, nil, &exitError{code: 1, err: fmt.Errorf("%s: %w", name, err)}
	}
	return projects, g, selected, nil
}

func refFlags() []cli.Flag {
	return []cli.Flag{
		&cli.StringFlag{
			Name:    "base",
			Usage:   "git base ref",
			Sources: cli.EnvVars("WORKSPACE_BASE"),
		},
		&cli.StringFlag{
			Name:    "head",
			Usage:   "git head ref (defaults to working tree)",
			Sources: cli.EnvVars("WORKSPACE_HEAD"),
		},
	}
}

func iconsFlag() cli.Flag {
	return &cli.BoolFlag{
		Name:  "icons",
		Usage: "show Nerd Font language icons",
	}
}

func filterFlags() []cli.Flag {
	return append([]cli.Flag{
		&cli.BoolFlag{Name: "modified", Usage: "only directly modified projects (requires --base)"},
		&cli.BoolFlag{Name: "affected", Usage: "modified and transitively dependent projects (requires --base)"},
		&cli.StringSliceFlag{Name: "project", Aliases: []string{"p"}, Usage: "explicit project name (repeatable)"},
		&cli.StringSliceFlag{Name: "lang", Usage: "filter by language (repeatable)"},
		&cli.StringSliceFlag{Name: "tag", Usage: "filter by tag from workspace.toml (repeatable)"},
	}, refFlags()...)
}
