package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/phcurado/workspace/internal/project"
	"github.com/phcurado/workspace/internal/runner"
)

func runRun(ctx context.Context, args []string, root string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet(string(CommandRun), flag.ContinueOnError)
	fs.SetOutput(stderr)
	var modified, affected, keepGoing bool
	var base, head string
	var parallel int
	var only, tags stringListFlag
	var langs languageListFlag
	fs.BoolVar(&modified, "modified", false, "only directly modified projects (requires --base)")
	fs.BoolVar(&affected, "affected", false, "modified and transitively dependent projects (requires --base)")
	fs.StringVar(&base, "base", "", "git base ref")
	fs.StringVar(&head, "head", "", "git head ref (defaults to working tree)")
	fs.Var(&only, "p", "explicit project name (repeatable)")
	fs.Var(&langs, "lang", "filter by language (repeatable)")
	fs.Var(&tags, "tag", "filter by tag from workspace.toml (repeatable)")
	fs.IntVar(&parallel, "j", 1, "max projects to run concurrently per dependency wave")
	fs.IntVar(&parallel, "parallel", 1, "max projects to run concurrently per dependency wave")
	fs.BoolVar(&keepGoing, "keep-going", false, "continue after failures")
	fs.Usage = func() {
		_, _ = fmt.Fprintln(stderr, "Usage: workspace run [flags] -- <command> [args...]")
		fs.PrintDefaults()
	}

	if err := fs.Parse(args); err != nil {
		return 2
	}
	cmdArgs := fs.Args()
	if len(cmdArgs) == 0 {
		_, _ = fmt.Fprintln(stderr, "run: command is required (e.g. workspace run --affected --base main -- mise run test)")
		return 2
	}
	scope, err := resolveChangeScope(modified, affected, base)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "run: %v\n", err)
		return 2
	}
	if parallel < 1 {
		_, _ = fmt.Fprintln(stderr, "run: -j/--parallel must be >= 1")
		return 2
	}

	projects, err := project.Discover(ctx, root)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "run: %v\n", err)
		return 1
	}
	g, err := project.BuildGraph(projects)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "run: %v\n", err)
		return 1
	}
	selected, err := project.Filter(ctx, root, projects, g, project.FilterOptions{
		Scope:     scope,
		Base:      base,
		Head:      head,
		Only:      only,
		Languages: langs,
		Tags:      tags,
	})
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "run: %v\n", err)
		if errors.Is(err, project.ErrUnknownProject) {
			return 2
		}
		return 1
	}
	if len(selected) == 0 {
		_, _ = fmt.Fprintln(stderr, "no projects matched")
		return 0
	}

	byName := make(map[string]project.Project, len(projects))
	for _, p := range projects {
		byName[p.Name] = p
	}
	nameWaves := g.TopoWaves(selected)
	jobWaves := make([][]runner.Job, len(nameWaves))
	for i, wave := range nameWaves {
		jobs := make([]runner.Job, len(wave))
		for j, name := range wave {
			p := byName[name]
			jobs[j] = runner.Job{
				Project: p.Name,
				RelPath: p.Path,
				Dir:     p.AbsPath,
			}
		}
		jobWaves[i] = jobs
	}

	res := runner.Run(ctx, jobWaves, runner.Options{
		RepoRoot:  root,
		Command:   cmdArgs,
		Stdout:    stdout,
		Stderr:    stderr,
		Parallel:  parallel,
		KeepGoing: keepGoing,
	})
	return min(res.Failures, 125)
}
