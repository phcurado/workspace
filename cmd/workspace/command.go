package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/phcurado/workspace/internal/ecosystem"
	"github.com/phcurado/workspace/internal/project"
)

// Command identifies a supported CLI subcommand.
type Command string

const (
	CommandInit    Command = "init"
	CommandGraph   Command = "graph"
	CommandList    Command = "list"
	CommandRun     Command = "run"
	CommandVersion Command = "version"
	CommandHelp    Command = "help"
)

// Format identifies a supported CLI output format.
type Format string

const (
	FormatTree Format = "tree"
	FormatName Format = "name"
	FormatPath Format = "path"
	FormatJSON Format = "json"
)

type commandMeta struct {
	name    Command
	aliases []string
	summary string
}

var commandSpecs = []commandMeta{
	{name: CommandInit, summary: "Create a starter workspace.toml at the repository root"},
	{name: CommandGraph, summary: "Print the project dependency graph"},
	{name: CommandList, summary: "List projects (names, paths, or JSON)"},
	{name: CommandRun, summary: "Run a command across projects in dependency order"},
	{name: CommandVersion, aliases: []string{"--version", "-v"}, summary: "Print the workspace version"},
	{name: CommandHelp, aliases: []string{"--help", "-h"}, summary: "Show usage information"},
}

func parseCommand(raw string) (Command, bool) {
	for _, spec := range commandSpecs {
		if string(spec.name) == raw || slices.Contains(spec.aliases, raw) {
			return spec.name, true
		}
	}
	return "", false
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

type stringListFlag []string

func (s *stringListFlag) String() string { return fmt.Sprint([]string(*s)) }
func (s *stringListFlag) Set(v string) error {
	*s = append(*s, v)
	return nil
}

type languageListFlag []ecosystem.Language

func (l *languageListFlag) String() string { return fmt.Sprint([]ecosystem.Language(*l)) }
func (l *languageListFlag) Set(v string) error {
	lang, err := ecosystem.ParseLanguage(v)
	if err != nil {
		return err
	}
	*l = append(*l, lang)
	return nil
}

func execute(ctx context.Context, args []string, root string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		writeUsage(stderr)
		return 2
	}
	cmd, ok := parseCommand(args[0])
	if !ok {
		_, _ = fmt.Fprintf(stderr, "unknown command: %s\n\n", args[0])
		writeUsage(stderr)
		return 2
	}
	switch cmd {
	case CommandInit:
		return runInit(ctx, args[1:], root, stdout, stderr)
	case CommandGraph:
		return runGraph(ctx, args[1:], root, stdout, stderr)
	case CommandList:
		return runList(ctx, args[1:], root, stdout, stderr)
	case CommandRun:
		return runRun(ctx, args[1:], root, stdout, stderr)
	case CommandVersion:
		_, _ = fmt.Fprintln(stdout, version)
		return 0
	case CommandHelp:
		writeUsage(stdout)
		return 0
	default:
		writeUsage(stderr)
		return 2
	}
}

func writeUsage(w io.Writer) {
	_, _ = fmt.Fprintln(w, "Usage: workspace <command> [flags]\n\nCommands:")
	for _, spec := range commandSpecs {
		if spec.name == CommandHelp {
			continue
		}
		_, _ = fmt.Fprintf(w, "  %-9s %s\n", spec.name, spec.summary)
	}
	_, _ = fmt.Fprintln(w, "\nRun \"workspace <command> -h\" for command flags.")
}
