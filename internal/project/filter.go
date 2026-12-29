package project

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/phcurado/workspace/internal/ecosystem"
	"github.com/phcurado/workspace/internal/graph"
)

// ErrInvalidScope is returned when Filter receives an unrecognized ChangeScope.
var ErrInvalidScope = errors.New("invalid change scope")

// ChangeScope selects how git change status narrows the matched project set.
type ChangeScope string

// Change scopes for filtering projects.
const (
	ScopeAll      ChangeScope = "all"
	ScopeModified ChangeScope = "modified"
	ScopeAffected ChangeScope = "affected"
)

// FilterOptions specifies criteria for selecting projects.
type FilterOptions struct {
	Scope     ChangeScope
	Base      string
	Head      string
	Only      []string
	Languages []ecosystem.Language
	Tags      []string
}

// Filter returns the set of project names matching all criteria in opts.
func Filter(ctx context.Context, root string, projects []Project, g *graph.Graph, opts FilterOptions) (map[string]bool, error) {
	byName := make(map[string]Project, len(projects))
	for _, p := range projects {
		byName[p.Name] = p
	}

	selected := make(map[string]bool, len(projects))
	if len(opts.Only) > 0 {
		for _, name := range opts.Only {
			if _, ok := byName[name]; !ok {
				return nil, &UnknownProjectError{Name: name}
			}
			selected[name] = true
		}
	} else {
		for _, p := range projects {
			selected[p.Name] = true
		}
	}

	switch opts.Scope {
	case ScopeModified, ScopeAffected:
		st, err := EvaluateChanges(ctx, root, opts.Base, opts.Head, projects, g)
		if err != nil {
			return nil, err
		}
		allowed := st.Modified
		if opts.Scope == ScopeAffected {
			allowed = st.Affected
		}
		for name := range selected {
			if !allowed[name] {
				delete(selected, name)
			}
		}
	case ScopeAll, "":
	default:
		return nil, fmt.Errorf("%w: %q", ErrInvalidScope, opts.Scope)
	}

	if len(opts.Languages) > 0 {
		for name := range selected {
			if !hasAny(byName[name].Languages, opts.Languages) {
				delete(selected, name)
			}
		}
	}

	if len(opts.Tags) > 0 {
		for name := range selected {
			if !hasAny(byName[name].Tags, opts.Tags) {
				delete(selected, name)
			}
		}
	}

	return selected, nil
}

func hasAny[T comparable](have, want []T) bool {
	for _, w := range want {
		if slices.Contains(have, w) {
			return true
		}
	}
	return false
}
