// Package project owns the Project domain type, zero-setup repository
// discovery, change evaluation, and project selection/filtering.
package project

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/phcurado/workspace/internal/config"
	"github.com/phcurado/workspace/internal/ecosystem"
	"github.com/phcurado/workspace/internal/git"
	"github.com/phcurado/workspace/internal/glob"
	"github.com/phcurado/workspace/internal/graph"
)

var (
	// ErrDuplicateName is returned when two discovered projects share the same name.
	ErrDuplicateName = errors.New("duplicate project name")
	// ErrUnknownProject is returned when a filter references a project that does not exist.
	ErrUnknownProject = errors.New("unknown project")
)

// DuplicateNameError reports a project name collision across two directories.
type DuplicateNameError struct {
	Name   string
	First  string
	Second string
}

func (e *DuplicateNameError) Error() string {
	return fmt.Sprintf("%s %q configured in both %s and %s", ErrDuplicateName, e.Name, e.First, e.Second)
}

func (e *DuplicateNameError) Unwrap() error { return ErrDuplicateName }

// UnknownProjectError reports a requested project name not found in the workspace.
type UnknownProjectError struct {
	Name string
}

func (e *UnknownProjectError) Error() string {
	return fmt.Sprintf("%s %q", ErrUnknownProject, e.Name)
}

func (e *UnknownProjectError) Unwrap() error { return ErrUnknownProject }

// Project represents a discovered unit in a monorepo.
type Project struct {
	Name      string               `json:"name"`
	Path      string               `json:"path"`
	AbsPath   string               `json:"-"`
	Languages []ecosystem.Language `json:"languages"`
	Deps      []string             `json:"deps"`
	Tags      []string             `json:"tags,omitempty"`
	Watch     []string             `json:"watch,omitempty"`
}

var defaultSkipDirs = map[string]bool{
	".git":              true,
	".jj":               true,
	".hg":               true,
	".svn":              true,
	"node_modules":      true,
	"vendor":            true,
	"target":            true,
	".venv":             true,
	"venv":              true,
	"__pycache__":       true,
	"_build":            true,
	"deps":              true,
	"dist":              true,
	"build":             true,
	".next":             true,
	".nuxt":             true,
	".astro":            true,
	".svelte-kit":       true,
	".turbo":            true,
	".cache":            true,
	".terraform":        true,
	".terragrunt-cache": true,
}

// Discover scans root using the built-in language ecosystems and optional workspace.toml files.
func Discover(ctx context.Context, root string) ([]Project, error) {
	return DiscoverWith(ctx, root, ecosystem.Default())
}

type discoveryCandidate struct {
	rel    string
	absDir string
	langs  []ecosystem.Language
	meta   map[ecosystem.Language]ecosystem.Meta
	cfg    config.Project
}

// DiscoverWith scans root using the supplied ecosystems.
func DiscoverWith(ctx context.Context, root string, ecosystems []ecosystem.Ecosystem) ([]Project, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	absRoot = filepath.Clean(absRoot)

	rootCfg, _, err := config.LoadRoot(absRoot)
	if err != nil {
		return nil, err
	}

	var candidates []discoveryCandidate
	var candidateRels []string

	includeRoot, err := shouldIncludeRoot(absRoot, rootCfg, ecosystems)
	if err != nil {
		return nil, err
	}

	err = filepath.WalkDir(absRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !d.IsDir() {
			return nil
		}
		if path == absRoot {
			if !includeRoot {
				return nil
			}
			meta := make(map[ecosystem.Language]ecosystem.Meta)
			var langs []ecosystem.Language
			for _, eco := range ecosystems {
				m, ok, err := eco.Detect(absRoot)
				if err != nil {
					return fmt.Errorf(". (%s): %w", eco.Language, err)
				}
				if ok {
					langs = append(langs, eco.Language)
					meta[eco.Language] = m
				}
			}
			var rcfg config.Project
			if rootCfg.Root != nil {
				rcfg = *rootCfg.Root
			}
			candidates = append(candidates, discoveryCandidate{
				rel:    ".",
				absDir: absRoot,
				langs:  langs,
				meta:   meta,
				cfg:    rcfg,
			})
			return nil
		}
		base := d.Name()
		if defaultSkipDirs[base] || strings.HasPrefix(base, ".") {
			return filepath.SkipDir
		}
		rel, err := filepath.Rel(absRoot, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if glob.MatchAny(rootCfg.Ignore, rel) {
			return filepath.SkipDir
		}
		if len(rootCfg.Projects) > 0 && !glob.MatchAny(rootCfg.Projects, rel) {
			return nil
		}

		pcfg, hasCfg, err := config.LoadProject(path)
		if err != nil {
			return err
		}

		meta := make(map[ecosystem.Language]ecosystem.Meta)
		var langs []ecosystem.Language
		for _, eco := range ecosystems {
			m, ok, err := eco.Detect(path)
			if err != nil {
				return fmt.Errorf("%s (%s): %w", rel, eco.Language, err)
			}
			if ok {
				langs = append(langs, eco.Language)
				meta[eco.Language] = m
			}
		}

		if !hasCfg && len(langs) == 0 {
			return nil
		}

		candidates = append(candidates, discoveryCandidate{
			rel:    rel,
			absDir: path,
			langs:  langs,
			meta:   meta,
			cfg:    pcfg,
		})
		candidateRels = append(candidateRels, rel)

		// In zero-setup mode, do not descend inside an already-discovered project
		// so embedded assets, docs examples, or test fixtures are not treated as projects.
		if len(rootCfg.Projects) == 0 {
			return filepath.SkipDir
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	ignored, err := git.CheckIgnored(ctx, absRoot, candidateRels)
	if err != nil {
		return nil, err
	}

	var kept []discoveryCandidate
	for _, c := range candidates {
		if !ignored[c.rel] {
			kept = append(kept, c)
		}
	}

	names, err := resolveProjectNames(kept)
	if err != nil {
		return nil, err
	}

	type rawProject struct {
		project Project
		meta    map[ecosystem.Language]ecosystem.Meta
		cfg     config.Project
	}
	raw := make([]rawProject, len(kept))
	for i, c := range kept {
		slices.Sort(c.langs)
		raw[i] = rawProject{
			project: Project{
				Name:      names[i],
				Path:      c.rel,
				AbsPath:   c.absDir,
				Languages: c.langs,
				Tags:      dedupSorted(c.cfg.Tags),
				Watch:     append([]string(nil), c.cfg.Watch...),
			},
			meta: c.meta,
			cfg:  c.cfg,
		}
	}

	sort.Slice(raw, func(i, j int) bool { return raw[i].project.Name < raw[j].project.Name })

	targets := make([]ecosystem.Target, len(raw))
	for i, r := range raw {
		targets[i] = ecosystem.Target{
			Name:   r.project.Name,
			Dir:    r.project.AbsPath,
			RelDir: r.project.Path,
			Meta:   r.meta,
		}
	}
	repo := ecosystem.NewRepo(absRoot, targets)

	ecoByLang := make(map[ecosystem.Language]ecosystem.Ecosystem, len(ecosystems))
	for _, eco := range ecosystems {
		ecoByLang[eco.Language] = eco
	}

	projects := make([]Project, len(raw))
	for i, r := range raw {
		depSet := make(map[string]bool)
		for _, lang := range r.project.Languages {
			inferred, err := ecoByLang[lang].Dependencies(targets[i], repo)
			if err != nil {
				return nil, fmt.Errorf("%s (%s): %w", r.project.Name, lang, err)
			}
			for _, d := range inferred {
				if d != r.project.Name {
					depSet[d] = true
				}
			}
		}
		for _, d := range r.cfg.Deps {
			if d != "" && d != r.project.Name {
				depSet[d] = true
			}
		}
		deps := make([]string, 0, len(depSet))
		for d := range depSet {
			deps = append(deps, d)
		}
		sort.Strings(deps)

		p := r.project
		p.Deps = deps
		if p.Languages == nil {
			p.Languages = []ecosystem.Language{}
		}
		projects[i] = p
	}

	return projects, nil
}

// Load discovers all projects under root and builds their dependency graph.
func Load(ctx context.Context, root string) ([]Project, *graph.Graph, error) {
	projects, err := Discover(ctx, root)
	if err != nil {
		return nil, nil, err
	}
	g, err := BuildGraph(projects)
	if err != nil {
		return nil, nil, err
	}
	return projects, g, nil
}

// BuildGraph constructs the dependency DAG for projects.
func BuildGraph(projects []Project) (*graph.Graph, error) {
	names := make([]string, len(projects))
	deps := make(map[string][]string, len(projects))
	for i, p := range projects {
		names[i] = p.Name
		deps[p.Name] = p.Deps
	}
	return graph.Build(names, deps)
}

// EvaluateChanges computes modified and affected projects against Git refs,
// applying any root-level watch and ignore_changes globs from workspace.toml.
func EvaluateChanges(ctx context.Context, root, base, head string, projects []Project, g *graph.Graph) (graph.StatusSet, error) {
	rootCfg, _, err := config.LoadRoot(root)
	if err != nil {
		return graph.StatusSet{}, err
	}
	changed, err := git.ChangedFiles(ctx, root, base, head)
	if err != nil {
		return graph.StatusSet{}, err
	}
	targets := make([]graph.WatchTarget, len(projects))
	for i, p := range projects {
		targets[i] = graph.WatchTarget{
			Name:  p.Name,
			Path:  p.Path,
			Watch: p.Watch,
		}
	}
	mod := graph.ModifiedFromChanges(changed, targets, graph.ChangeOptions{
		GlobalWatch:   rootCfg.Watch,
		IgnoreChanges: rootCfg.IgnoreChanges,
	})
	return g.Status(mod), nil
}

func resolveProjectNames(candidates []discoveryCandidate) ([]string, error) {
	n := len(candidates)
	names := make([]string, n)
	explicit := make([]bool, n)
	segments := make([][]string, n)
	depth := make([]int, n)

	for i, c := range candidates {
		if c.cfg.Name != "" {
			names[i] = c.cfg.Name
			explicit[i] = true
			continue
		}
		if c.rel == "." {
			names[i] = filepath.Base(c.absDir)
			segments[i] = []string{names[i]}
			depth[i] = 1
			continue
		}
		segs := strings.Split(c.rel, "/")
		segments[i] = segs
		depth[i] = 1
		names[i] = segs[len(segs)-1]
	}

	for {
		groups := make(map[string][]int, n)
		for i, name := range names {
			groups[name] = append(groups[name], i)
		}

		var colliding []string
		for name, idxs := range groups {
			if len(idxs) > 1 {
				colliding = append(colliding, name)
			}
		}
		if len(colliding) == 0 {
			return names, nil
		}
		sort.Strings(colliding)

		expanded := false
		for _, name := range colliding {
			for _, idx := range groups[name] {
				if !explicit[idx] && depth[idx] < len(segments[idx]) {
					depth[idx]++
					segs := segments[idx]
					names[idx] = strings.Join(segs[len(segs)-depth[idx]:], "/")
					expanded = true
				}
			}
		}
		if !expanded {
			first := colliding[0]
			idxs := groups[first]
			return nil, &DuplicateNameError{
				Name:   first,
				First:  candidates[idxs[0]].rel,
				Second: candidates[idxs[1]].rel,
			}
		}
	}
}

func shouldIncludeRoot(absRoot string, rootCfg config.Root, ecosystems []ecosystem.Ecosystem) (bool, error) {
	if rootCfg.Root != nil {
		return true, nil
	}
	if len(rootCfg.Projects) > 0 {
		return glob.MatchAny(rootCfg.Projects, "."), nil
	}
	for _, eco := range ecosystems {
		if eco.UsesRoot == nil {
			continue
		}
		ok, err := eco.UsesRoot(absRoot)
		if err != nil {
			return false, err
		}
		if ok {
			return true, nil
		}
	}
	return false, nil
}

func dedupSorted(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}
