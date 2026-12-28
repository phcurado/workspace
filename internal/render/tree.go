// Package render prints the project dependency graph as a readable tree.
package render

import (
	"fmt"
	"io"
	"path"
	"sort"
	"strings"

	"github.com/phcurado/workspace/internal/ecosystem"
	"github.com/phcurado/workspace/internal/graph"
)

// Node is a project entry to render in the dependency tree.
type Node struct {
	Name      string
	Path      string
	Languages []ecosystem.Language
	Tags      []string
	Deps      []string
	Status    graph.ChangeStatus
}

// Options controls tree formatting.
type Options struct {
	ShowStatus bool
	Color      bool
	Icons      bool
}

// Tree renders the dependency graph starting from roots (projects nothing depends on).
func Tree(w io.Writer, nodes []Node, opts Options) {
	if len(nodes) == 0 {
		return
	}

	byName := make(map[string]Node, len(nodes))
	depended := make(map[string]bool, len(nodes))
	for _, n := range nodes {
		byName[n.Name] = n
		for _, d := range n.Deps {
			depended[d] = true
		}
	}

	var roots []string
	for _, n := range nodes {
		if !depended[n.Name] {
			roots = append(roots, n.Name)
		}
	}
	sortNodeNames(roots, byName)

	visiting := make(map[string]bool, len(nodes))
	for i, r := range roots {
		writeNode(w, byName, r, nil, i == len(roots)-1, true, visiting, opts)
	}
}

func writeNode(
	w io.Writer,
	byName map[string]Node,
	name string,
	ancestorContinues []bool,
	isLastSibling bool,
	topLevel bool,
	visiting map[string]bool,
	opts Options,
) {
	n, ok := byName[name]
	if !ok {
		return
	}

	var prefix strings.Builder
	for _, cont := range ancestorContinues {
		if cont {
			prefix.WriteString("│   ")
		} else {
			prefix.WriteString("    ")
		}
	}
	if !topLevel {
		if isLastSibling {
			prefix.WriteString("└── ")
		} else {
			prefix.WriteString("├── ")
		}
	}

	var b strings.Builder
	b.WriteString(paint(opts.Color, ansiDim, prefix.String()))

	var nameColor string
	if opts.ShowStatus {
		switch n.Status {
		case graph.StatusModified:
			b.WriteString(paint(opts.Color, ansiBold+ansiYellow, "✚"))
			b.WriteByte(' ')
			nameColor = ansiBold
		case graph.StatusAffected:
			b.WriteString(paint(opts.Color, ansiBold+ansiCyan, "●"))
			b.WriteByte(' ')
			nameColor = ansiBold
		default:
			b.WriteString(paint(opts.Color, ansiGreen, "✔"))
			b.WriteByte(' ')
		}
	} else if topLevel {
		nameColor = ansiBold
	}

	if len(n.Languages) > 0 {
		if opts.Icons {
			wroteIcon := false
			seenIcon := make(map[string]bool, len(n.Languages))
			for _, lang := range n.Languages {
				eco, ok := ecosystem.Lookup(lang)
				if !ok || eco.Icon == "" || seenIcon[eco.Icon] {
					continue
				}
				seenIcon[eco.Icon] = true
				if icon := formatIcon(opts.Color, lang); icon != "" {
					if wroteIcon {
						b.WriteByte(' ')
					}
					b.WriteString(icon)
					wroteIcon = true
				}
			}
			if wroteIcon {
				b.WriteByte(' ')
			}
		} else {
			b.WriteString(paint(opts.Color, ansiDim, "("))
			for i, lang := range n.Languages {
				if i > 0 {
					b.WriteString(paint(opts.Color, ansiDim, ","))
				}
				b.WriteString(formatLanguage(opts.Color, lang))
			}
			b.WriteString(paint(opts.Color, ansiDim, ")"))
			b.WriteByte(' ')
		}
	}

	b.WriteString(paint(opts.Color, nameColor, n.Name))
	if len(n.Tags) > 0 {
		b.WriteString("  ")
		b.WriteString(paint(opts.Color, ansiDim, "["+strings.Join(n.Tags, ", ")+"]"))
	}
	_, _ = fmt.Fprintln(w, b.String())

	if visiting[name] {
		return
	}
	visiting[name] = true
	defer delete(visiting, name)

	deps := append([]string(nil), n.Deps...)
	sortNodeNames(deps, byName)
	for i, depName := range deps {
		childIsLast := i == len(deps)-1
		var next []bool
		if topLevel {
			next = append([]bool(nil), ancestorContinues...)
		} else {
			next = append(append([]bool(nil), ancestorContinues...), !isLastSibling)
		}
		writeNode(w, byName, depName, next, childIsLast, false, visiting, opts)
	}
}

func sortNodeNames(names []string, byName map[string]Node) {
	sort.Slice(names, func(i, j int) bool {
		di, li, ni := nodeSortKey(byName[names[i]])
		dj, lj, nj := nodeSortKey(byName[names[j]])
		if di != dj {
			return di < dj
		}
		if li != lj {
			return li < lj
		}
		return ni < nj
	})
}

func nodeSortKey(n Node) (dir, lang, name string) {
	if n.Path != "" && n.Path != "." {
		dir = path.Dir(n.Path)
	}
	if len(n.Languages) > 0 {
		lang = string(n.Languages[0])
	} else {
		lang = "~"
	}
	return dir, lang, n.Name
}
