package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/urfave/cli/v3"

	"github.com/phcurado/workspace/internal/ecosystem"
	"github.com/phcurado/workspace/internal/project"
	"github.com/phcurado/workspace/internal/runner"
)

func runCommand(root string) *cli.Command {
	flags := append(filterFlags(),
		&cli.IntFlag{Name: "parallel", Aliases: []string{"j"}, Value: 1, Usage: "max projects to run concurrently per dependency wave"},
		&cli.BoolFlag{Name: "keep-going", Usage: "continue after failures"},
		iconsFlag(),
	)
	return &cli.Command{
		Name:      string(CommandRun),
		Usage:     "Run a command across projects in dependency order",
		ArgsUsage: "-- <command> [args...]",
		Flags:     flags,
		Action: func(ctx context.Context, cmd *cli.Command) error {
			cmdArgs := cmd.Args().Slice()
			if len(cmdArgs) == 0 {
				return usageErr(errors.New("run: command is required (e.g. workspace run --affected --base main -- mise run test)"))
			}
			parallel := cmd.Int("parallel")
			if parallel < 1 {
				return usageErr(errors.New("run: -j/--parallel must be >= 1"))
			}

			projects, g, selected, err := loadFilteredProjects(ctx, cmd, root, CommandRun)
			if err != nil {
				return err
			}

			stderr := cmd.Root().ErrWriter
			if len(selected) == 0 {
				_, _ = fmt.Fprintln(stderr, "no projects matched")
				return nil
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
					var lang ecosystem.Language
					if len(p.Languages) > 0 {
						lang = p.Languages[0]
					}
					jobs[j] = runner.Job{
						Project:  p.Name,
						RelPath:  p.Path,
						Dir:      p.AbsPath,
						Language: lang,
					}
				}
				jobWaves[i] = jobs
			}

			res := runner.Run(ctx, jobWaves, runner.Options{
				RepoRoot:  root,
				Command:   cmdArgs,
				Stdout:    cmd.Root().Writer,
				Stderr:    stderr,
				Parallel:  parallel,
				KeepGoing: cmd.Bool("keep-going"),
				Icons:     cmd.Bool("icons"),
			})
			if res.Failures > 0 {
				return &exitError{code: min(res.Failures, 125)}
			}
			return nil
		},
	}
}
