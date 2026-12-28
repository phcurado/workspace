// Package graph builds the project dependency DAG and computes topological
// ordering, parallel execution waves, and change status.
package graph

import (
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/phcurado/workspace/internal/glob"
)

// ChangeStatus describes how a project relates to a set of file changes.
type ChangeStatus string

// Project change statuses.
const (
	StatusClean    ChangeStatus = "clean"
	StatusModified ChangeStatus = "modified"
	StatusAffected ChangeStatus = "affected"
)

var (
	// ErrCycle is returned when the dependency graph contains a cycle.
	ErrCycle = errors.New("dependency cycle detected")
	// ErrUnknownNode is returned when a dependency references a project not in the graph.
	ErrUnknownNode = errors.New("unknown project in graph")
)

// CycleError reports the project cycle detected during graph construction.
type CycleError struct {
	Cycle []string
}

func (e *CycleError) Error() string {
	return fmt.Sprintf("%s: %s", ErrCycle, strings.Join(e.Cycle, " -> "))
}

func (e *CycleError) Unwrap() error { return ErrCycle }

// UnknownNodeError reports a missing node referenced in the graph.
type UnknownNodeError struct {
	Project string
	Dep     string
}

func (e *UnknownNodeError) Error() string {
	if e.Dep == "" {
		return fmt.Sprintf("dependency declared on unknown project %q", e.Project)
	}
	return fmt.Sprintf("project %q depends on unknown project %q", e.Project, e.Dep)
}

func (e *UnknownNodeError) Unwrap() error { return ErrUnknownNode }

// Graph is a project dependency DAG. Edges run "depender -> dependee".
type Graph struct {
	nodes   []string
	index   map[string]int
	deps    map[string][]string
	revDeps map[string][]string
}

// StatusSet holds directly modified projects and transitively affected projects.
type StatusSet struct {
	Modified map[string]bool
	Affected map[string]bool
}

// StatusOf returns the typed ChangeStatus of name within s.
func (s StatusSet) StatusOf(name string) ChangeStatus {
	if s.Modified[name] {
		return StatusModified
	}
	if s.Affected[name] {
		return StatusAffected
	}
	return StatusClean
}

// Build constructs a Graph and rejects unknown dependencies or cycles.
func Build(nodes []string, deps map[string][]string) (*Graph, error) {
	idx := make(map[string]int, len(nodes))
	for i, n := range nodes {
		idx[n] = i
	}
	g := &Graph{
		nodes:   append([]string(nil), nodes...),
		index:   idx,
		deps:    make(map[string][]string, len(nodes)),
		revDeps: make(map[string][]string, len(nodes)),
	}
	for _, n := range nodes {
		g.deps[n] = nil
		g.revDeps[n] = nil
	}
	for from, ds := range deps {
		if _, ok := idx[from]; !ok {
			return nil, &UnknownNodeError{Project: from}
		}
		for _, to := range ds {
			if _, ok := idx[to]; !ok {
				return nil, &UnknownNodeError{Project: from, Dep: to}
			}
			g.deps[from] = append(g.deps[from], to)
			g.revDeps[to] = append(g.revDeps[to], from)
		}
	}
	if cycle := g.detectCycle(); cycle != nil {
		return nil, &CycleError{Cycle: cycle}
	}
	return g, nil
}

// Nodes returns a copy of the graph's project names.
func (g *Graph) Nodes() []string {
	out := make([]string, len(g.nodes))
	copy(out, g.nodes)
	return out
}

// Deps returns the direct dependencies of name.
func (g *Graph) Deps(name string) []string {
	return append([]string(nil), g.deps[name]...)
}

// Topo returns all nodes in dependency-first order (deps before dependents).
func (g *Graph) Topo() []string {
	indeg := make(map[string]int, len(g.nodes))
	ready := make([]string, 0, len(g.nodes))
	for _, n := range g.nodes {
		indeg[n] = len(g.deps[n])
		if indeg[n] == 0 {
			ready = append(ready, n)
		}
	}
	sort.SliceStable(ready, func(i, j int) bool { return g.index[ready[i]] < g.index[ready[j]] })

	out := make([]string, 0, len(g.nodes))
	for len(ready) > 0 {
		n := ready[0]
		ready = ready[1:]
		out = append(out, n)
		for _, dependent := range g.revDeps[n] {
			indeg[dependent]--
			if indeg[dependent] == 0 {
				ready = append(ready, dependent)
			}
		}
		sort.SliceStable(ready, func(i, j int) bool { return g.index[ready[i]] < g.index[ready[j]] })
	}
	return out
}

// TopoWaves partitions the selected nodes into dependency-ordered waves.
// Transitive dependencies are preserved even when intermediate nodes are unselected.
func (g *Graph) TopoWaves(selected map[string]bool) [][]string {
	effDeps := make(map[string]map[string]bool)
	effRev := make(map[string][]string)
	for n := range selected {
		if _, ok := g.index[n]; !ok {
			continue
		}
		effDeps[n] = make(map[string]bool)
		visited := make(map[string]bool)
		queue := append([]string(nil), g.deps[n]...)
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			if visited[cur] {
				continue
			}
			visited[cur] = true
			if selected[cur] && cur != n {
				effDeps[n][cur] = true
			}
			queue = append(queue, g.deps[cur]...)
		}
		for dep := range effDeps[n] {
			effRev[dep] = append(effRev[dep], n)
		}
	}

	indeg := make(map[string]int, len(effDeps))
	var current []string
	for n, ds := range effDeps {
		indeg[n] = len(ds)
		if indeg[n] == 0 {
			current = append(current, n)
		}
	}
	sort.Slice(current, func(i, j int) bool { return g.index[current[i]] < g.index[current[j]] })

	var waves [][]string
	for len(current) > 0 {
		waves = append(waves, current)
		var next []string
		for _, n := range current {
			for _, dependent := range effRev[n] {
				indeg[dependent]--
				if indeg[dependent] == 0 {
					next = append(next, dependent)
				}
			}
		}
		sort.Slice(next, func(i, j int) bool { return g.index[next[i]] < g.index[next[j]] })
		current = next
	}
	return waves
}

// Status computes the directly modified set and the affected set (modified plus
// all transitively dependent projects).
func (g *Graph) Status(modified map[string]bool) StatusSet {
	modCopy := make(map[string]bool, len(modified))
	affected := make(map[string]bool, len(modified))
	queue := make([]string, 0, len(modified))
	for m, ok := range modified {
		if !ok {
			continue
		}
		if _, exists := g.index[m]; !exists {
			continue
		}
		modCopy[m] = true
		affected[m] = true
		queue = append(queue, m)
	}
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		for _, dependent := range g.revDeps[n] {
			if !affected[dependent] {
				affected[dependent] = true
				queue = append(queue, dependent)
			}
		}
	}
	return StatusSet{Modified: modCopy, Affected: affected}
}

// WatchTarget holds the repo-relative path and watch globs for a project.
type WatchTarget struct {
	Name  string
	Path  string
	Watch []string
}

// ChangeOptions configures repository-wide change filtering and watches.
type ChangeOptions struct {
	GlobalWatch   []string
	IgnoreChanges []string
}

// ModifiedFromChanges maps repo-relative changed file paths to modified project names.
// Files matching IgnoreChanges are skipped. Remaining files matching GlobalWatch
// mark every target modified; otherwise each file matches the target with the
// longest path prefix (with "." as fallback) plus any target whose own Watch matches.
func ModifiedFromChanges(changed []string, targets []WatchTarget, opts ChangeOptions) map[string]bool {
	mod := make(map[string]bool)
	for _, f := range changed {
		if len(opts.IgnoreChanges) > 0 && glob.MatchAny(opts.IgnoreChanges, f) {
			continue
		}
		if len(opts.GlobalWatch) > 0 && glob.MatchAny(opts.GlobalWatch, f) {
			for _, p := range targets {
				mod[p.Name] = true
			}
			continue
		}
		bestLen := -1
		bestName := ""
		for _, p := range targets {
			if p.Path == "" {
				continue
			}
			if p.Path == "." {
				if bestLen < 0 {
					bestLen = 0
					bestName = p.Name
				}
				continue
			}
			if f == p.Path || strings.HasPrefix(f, p.Path+"/") {
				if len(p.Path) > bestLen {
					bestLen = len(p.Path)
					bestName = p.Name
				}
			}
		}
		if bestName != "" {
			mod[bestName] = true
		}
		for _, p := range targets {
			if len(p.Watch) > 0 && glob.MatchAny(p.Watch, f) {
				mod[p.Name] = true
			}
		}
	}
	return mod
}

func (g *Graph) detectCycle() []string {
	const (
		white = 0
		gray  = 1
		black = 2
	)
	color := make(map[string]int, len(g.nodes))
	var stack []string
	var cycle []string
	var visit func(n string) bool
	visit = func(n string) bool {
		if color[n] == gray {
			for i, s := range stack {
				if s == n {
					cycle = append([]string(nil), stack[i:]...)
					cycle = append(cycle, n)
					return true
				}
			}
			return true
		}
		if color[n] == black {
			return false
		}
		color[n] = gray
		stack = append(stack, n)
		if slices.ContainsFunc(g.deps[n], visit) {
			return true
		}
		stack = stack[:len(stack)-1]
		color[n] = black
		return false
	}
	for _, n := range g.nodes {
		if color[n] == white {
			if visit(n) {
				return cycle
			}
		}
	}
	return nil
}
