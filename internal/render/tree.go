// Package render prints the project dependency graph as a readable tree.
package render

import (
	"fmt"
	"io"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/phcurado/workspace/internal/ecosystem"
	"github.com/phcurado/workspace/internal/graph"
)

// Node is a project entry to render in the dependency tree.
type Node struct {
	Name      string
	Languages []ecosystem.Language
	Tags      []string
	Deps      []string
	Status    graph.ChangeStatus
}

// Options controls tree formatting.
type Options struct {
	ShowStatus bool
	Color      bool
}

type renderedRow struct {
	prefix     string
	glyph      string
	glyphColor string
	name       string
	nameColor  string
	langs      []ecosystem.Language
	tags       []string
	plainWidth int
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
	sort.Strings(roots)

	var rows []renderedRow
	seen := make(map[string]bool, len(nodes))
	for i, r := range roots {
		collectRows(byName, r, nil, i == len(roots)-1, true, seen, opts, &rows)
	}

	maxLeft := 0
	for _, row := range rows {
		if row.plainWidth > maxLeft {
			maxLeft = row.plainWidth
		}
	}

	for _, row := range rows {
		var b strings.Builder
		b.WriteString(paint(opts.Color, ansiDim, row.prefix))
		if row.glyph != "" {
			b.WriteString(paint(opts.Color, row.glyphColor, row.glyph))
			b.WriteByte(' ')
		}
		b.WriteString(paint(opts.Color, row.nameColor, row.name))

		hasMeta := len(row.langs) > 0 || len(row.tags) > 0
		if hasMeta {
			pad := maxLeft - row.plainWidth + 2
			b.WriteString(strings.Repeat(" ", pad))
			if len(row.langs) > 0 {
				for i, lang := range row.langs {
					if i > 0 {
						b.WriteString(paint(opts.Color, ansiDim, ", "))
					}
					b.WriteString(formatLanguage(opts.Color, lang))
				}
			}
			if len(row.tags) > 0 {
				if len(row.langs) > 0 {
					b.WriteString("  ")
				}
				tagStr := "[" + strings.Join(row.tags, ", ") + "]"
				b.WriteString(paint(opts.Color, ansiDim, tagStr))
			}
		}
		_, _ = fmt.Fprintln(w, b.String())
	}
}

func collectRows(
	byName map[string]Node,
	name string,
	ancestorContinues []bool,
	isLastSibling bool,
	topLevel bool,
	seen map[string]bool,
	opts Options,
	rows *[]renderedRow,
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

	var glyph, glyphColor, nameColor string
	if opts.ShowStatus {
		switch n.Status {
		case graph.StatusModified:
			glyph = "✚"
			glyphColor = ansiBold + ansiYellow
			nameColor = ansiBold
		case graph.StatusAffected:
			glyph = "●"
			glyphColor = ansiBold + ansiCyan
			nameColor = ansiBold
		default:
			glyph = "✔"
			glyphColor = ansiGreen
		}
	} else if topLevel {
		nameColor = ansiBold
	}

	prefixStr := prefix.String()
	plainWidth := utf8.RuneCountInString(prefixStr) + utf8.RuneCountInString(n.Name)
	if glyph != "" {
		plainWidth += utf8.RuneCountInString(glyph) + 1
	}

	*rows = append(*rows, renderedRow{
		prefix:     prefixStr,
		glyph:      glyph,
		glyphColor: glyphColor,
		name:       n.Name,
		nameColor:  nameColor,
		langs:      n.Languages,
		tags:       n.Tags,
		plainWidth: plainWidth,
	})

	if seen[name] {
		return
	}
	seen[name] = true

	deps := append([]string(nil), n.Deps...)
	sort.Strings(deps)
	for i, depName := range deps {
		childIsLast := i == len(deps)-1
		var next []bool
		if topLevel {
			next = append([]bool(nil), ancestorContinues...)
		} else {
			next = append(append([]bool(nil), ancestorContinues...), !isLastSibling)
		}
		collectRows(byName, depName, next, childIsLast, false, seen, opts, rows)
	}
}
