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

func newApp(root string, stdout, stderr io.Writer) *cli.Command {
	return &cli.Command{
		Name:                  "workspace",
		Usage:                 "Manage polyglot monorepos with minimal setup",
		Version:               version,
		Writer:                stdout,
		ErrWriter:             stderr,
		EnableShellCompletion: true,
		ExitErrHandler:        func(context.Context, *cli.Command, error) {},
		CommandNotFound: func(_ context.Context, _ *cli.Command, name string) {
			_, _ = fmt.Fprintf(stderr, "unknown command: %s\n", name)
		},
		Commands: []*cli.Command{
			initCommand(root),
			graphCommand(root),
			listCommand(root),
			runCommand(root),
		},
	}
}

func execute(ctx context.Context, args []string, root string, stdout, stderr io.Writer) int {
	app := newApp(root, stdout, stderr)
	if len(args) == 0 {
		_ = cli.ShowAppHelp(&cli.Command{
			Name:      app.Name,
			Usage:     app.Usage,
			Version:   app.Version,
			Writer:    stderr,
			ErrWriter: stderr,
			Commands:  app.Commands,
		})
		return 2
	}

	err := app.Run(ctx, append([]string{"workspace"}, args...))
	if err == nil {
		// CommandNotFound returns nil error from urfave/cli unless handled; check unknown subcommand.
		if !isKnownTopLevel(args[0]) {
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

func isKnownTopLevel(arg string) bool {
	switch arg {
	case string(CommandInit), string(CommandGraph), string(CommandList), string(CommandRun),
		"help", "-h", "--help", "version", "-v", "--version", "completion":
		return true
	default:
		return false
	}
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
		return "", errors.New("--modified and --affected require --base")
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

func filterFlags() []cli.Flag {
	return []cli.Flag{
		&cli.BoolFlag{Name: "modified", Usage: "only directly modified projects (requires --base)"},
		&cli.BoolFlag{Name: "affected", Usage: "modified and transitively dependent projects (requires --base)"},
		&cli.StringFlag{Name: "base", Usage: "git base ref"},
		&cli.StringFlag{Name: "head", Usage: "git head ref (defaults to working tree)"},
		&cli.StringSliceFlag{Name: "lang", Usage: "filter by language (repeatable)"},
		&cli.StringSliceFlag{Name: "tag", Usage: "filter by tag from workspace.toml (repeatable)"},
	}
}
