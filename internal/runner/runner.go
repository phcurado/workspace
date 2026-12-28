// Package runner executes a delegated command across waves of projects.
package runner

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/phcurado/workspace/internal/render"
)

// Job represents one project invocation.
type Job struct {
	Project string
	RelPath string
	Dir     string
}

// Options configures command execution.
type Options struct {
	RepoRoot  string
	Command   []string
	Stdout    io.Writer
	Stderr    io.Writer
	Parallel  int
	KeepGoing bool
}

// Result summarizes command execution across all waves.
type Result struct {
	Failures int
}

// Run executes command in each wave sequentially; within a wave, up to Parallel
// projects run concurrently.
func Run(ctx context.Context, waves [][]Job, opts Options) Result {
	if len(opts.Command) == 0 {
		return Result{}
	}
	stdout := opts.Stdout
	if stdout == nil {
		stdout = os.Stdout
	}
	stderr := opts.Stderr
	if stderr == nil {
		stderr = os.Stderr
	}
	parallel := max(opts.Parallel, 1)

	if parallel == 1 {
		return runSerial(ctx, waves, opts, stdout, stderr)
	}
	return runParallel(ctx, waves, opts, stdout, stderr, parallel)
}

func runSerial(ctx context.Context, waves [][]Job, opts Options, stdout, stderr io.Writer) Result {
	cmdStr := strings.Join(opts.Command, " ")
	color := render.ShouldColor(stderr)
	var res Result
	for _, wave := range waves {
		for _, job := range wave {
			if ctx.Err() != nil {
				return res
			}
			render.RunStart(stderr, color, job.Project, cmdStr)
			start := time.Now()
			cmd := buildCmd(ctx, job, opts)
			cmd.Stdout = stdout
			cmd.Stderr = stderr
			if err := cmd.Run(); err != nil {
				res.Failures++
				render.RunFail(stderr, color, job.Project, err)
				if !opts.KeepGoing {
					return res
				}
				continue
			}
			render.RunOK(stderr, color, job.Project, time.Since(start))
		}
	}
	return res
}

func runParallel(ctx context.Context, waves [][]Job, opts Options, stdout, stderr io.Writer, parallel int) Result {
	cmdStr := strings.Join(opts.Command, " ")
	color := render.ShouldColor(stderr)
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var outMu sync.Mutex
	var failures atomic.Int64
	var stop atomic.Bool

	for _, wave := range waves {
		if stop.Load() || runCtx.Err() != nil {
			break
		}
		sem := make(chan struct{}, parallel)
		var wg sync.WaitGroup
		for _, job := range wave {
			if stop.Load() || runCtx.Err() != nil {
				break
			}
			wg.Add(1)
			sem <- struct{}{}
			go func(j Job) {
				defer wg.Done()
				defer func() { <-sem }()
				if stop.Load() || runCtx.Err() != nil {
					return
				}
				outMu.Lock()
				render.RunStart(stderr, color, j.Project, cmdStr)
				outMu.Unlock()

				start := time.Now()
				pwOut := newPrefixWriter(&outMu, stdout, render.RunPrefix(color, j.Project))
				pwErr := newPrefixWriter(&outMu, stderr, render.RunPrefix(color, j.Project))
				cmd := buildCmd(runCtx, j, opts)
				cmd.Stdout = pwOut
				cmd.Stderr = pwErr
				err := cmd.Run()
				pwOut.Flush()
				pwErr.Flush()

				if err != nil {
					failures.Add(1)
					outMu.Lock()
					render.RunFail(stderr, color, j.Project, err)
					outMu.Unlock()
					if !opts.KeepGoing {
						stop.Store(true)
						cancel()
					}
					return
				}
				outMu.Lock()
				render.RunOK(stderr, color, j.Project, time.Since(start))
				outMu.Unlock()
			}(job)
		}
		wg.Wait()
	}

	return Result{Failures: int(failures.Load())}
}

func buildCmd(ctx context.Context, job Job, opts Options) *exec.Cmd {
	cmd := exec.CommandContext(ctx, opts.Command[0], opts.Command[1:]...) //nolint:gosec // user-delegated command
	cmd.Dir = job.Dir
	cmd.Env = append(os.Environ(),
		"WORKSPACE_ROOT="+opts.RepoRoot,
		"WORKSPACE_PROJECT="+job.Project,
		"WORKSPACE_PROJECT_PATH="+job.RelPath,
	)
	return cmd
}

type prefixWriter struct {
	mu     *sync.Mutex
	dst    io.Writer
	prefix []byte
	buf    bytes.Buffer
}

func newPrefixWriter(mu *sync.Mutex, dst io.Writer, prefix string) *prefixWriter {
	return &prefixWriter{mu: mu, dst: dst, prefix: []byte(prefix)}
}

func (p *prefixWriter) Write(b []byte) (int, error) {
	total := len(b)
	for len(b) > 0 {
		idx := bytes.IndexByte(b, '\n')
		if idx == -1 {
			p.buf.Write(b)
			break
		}
		p.buf.Write(b[:idx+1])
		p.writeLine(p.buf.Bytes())
		p.buf.Reset()
		b = b[idx+1:]
	}
	return total, nil
}

func (p *prefixWriter) Flush() {
	if p.buf.Len() == 0 {
		return
	}
	p.buf.WriteByte('\n')
	p.writeLine(p.buf.Bytes())
	p.buf.Reset()
}

func (p *prefixWriter) writeLine(line []byte) {
	p.mu.Lock()
	defer p.mu.Unlock()
	_, _ = p.dst.Write(p.prefix)
	_, _ = p.dst.Write(line)
}
