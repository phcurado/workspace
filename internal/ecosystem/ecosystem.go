// Package ecosystem defines the abstraction for detecting language projects
// and inferring their in-repo dependencies.
package ecosystem

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Language identifies a language ecosystem.
type Language string

// Built-in language identifiers.
const (
	LangGo         Language = "go"
	LangJS         Language = "js"
	LangRust       Language = "rust"
	LangPython     Language = "python"
	LangElixir     Language = "elixir"
	LangRuby       Language = "ruby"
	LangPHP        Language = "php"
	LangDart       Language = "dart"
	LangDotNet     Language = "dotnet"
	LangZig        Language = "zig"
	LangSwift      Language = "swift"
	LangMaven      Language = "maven"
	LangGradle     Language = "gradle"
	LangGleam      Language = "gleam"
	LangTerraform  Language = "terraform"
	LangTerragrunt Language = "terragrunt"
)

// Color names a semantic terminal color for rendering a language.
type Color string

// Semantic terminal colors.
const (
	ColorDefault Color = ""
	ColorCyan    Color = "cyan"
	ColorYellow  Color = "yellow"
	ColorRed     Color = "red"
	ColorBlue    Color = "blue"
	ColorMagenta Color = "magenta"
	ColorGreen   Color = "green"
)

// ErrUnknownLanguage is returned when validating an unrecognized language name.
var ErrUnknownLanguage = errors.New("unknown language")

// Meta holds ecosystem-specific metadata extracted from a project's manifest.
type Meta struct {
	ID string
}

// Target describes a discovered project for dependency resolution.
type Target struct {
	Name   string
	Dir    string
	RelDir string
	Meta   map[Language]Meta
}

// Repo provides indexed lookups over all discovered projects in the repository.
type Repo struct {
	Root     string
	Projects []Target
	ByDir    map[string]string
	ByID     map[Language]map[string]string
}

// NewRepo indexes a slice of targets for fast dependency lookup.
func NewRepo(root string, targets []Target) Repo {
	r := Repo{
		Root:     filepath.Clean(root),
		Projects: targets,
		ByDir:    make(map[string]string, len(targets)),
		ByID:     make(map[Language]map[string]string),
	}
	for _, t := range targets {
		r.ByDir[filepath.Clean(t.Dir)] = t.Name
		for lang, meta := range t.Meta {
			if meta.ID == "" {
				continue
			}
			if r.ByID[lang] == nil {
				r.ByID[lang] = make(map[string]string)
			}
			r.ByID[lang][meta.ID] = t.Name
		}
	}
	return r
}

// Ecosystem detects projects of a language, infers their in-repo dependencies,
// and owns its display metadata (Color, optional Icon).
type Ecosystem struct {
	Language     Language
	Color        Color
	Icon         string
	Detect       func(dir string) (Meta, bool, error)
	Dependencies func(p Target, repo Repo) ([]string, error)
	// UsesRoot optionally reports whether a root-level workspace manifest
	// explicitly includes "." as a project.
	UsesRoot func(root string) (bool, error)
}

var byLanguage = map[Language]Ecosystem{
	LangGo:         Go,
	LangJS:         JS,
	LangRust:       Rust,
	LangPython:     Python,
	LangElixir:     Elixir,
	LangRuby:       Ruby,
	LangPHP:        PHP,
	LangDart:       Dart,
	LangDotNet:     DotNet,
	LangZig:        Zig,
	LangSwift:      Swift,
	LangMaven:      Maven,
	LangGradle:     Gradle,
	LangGleam:      Gleam,
	LangTerraform:  Terraform,
	LangTerragrunt: Terragrunt,
}

// Default returns the built-in language ecosystems in deterministic order.
func Default() []Ecosystem {
	return []Ecosystem{
		Go, JS, Rust, Python, Elixir, Ruby, PHP, Dart, DotNet, Zig,
		Swift, Maven, Gradle, Gleam, Terraform, Terragrunt,
	}
}

// Lookup returns the built-in Ecosystem for lang.
func Lookup(lang Language) (Ecosystem, bool) {
	eco, ok := byLanguage[Language(strings.ToLower(strings.TrimSpace(string(lang))))]
	return eco, ok
}

// ParseLanguage validates raw against built-in ecosystems and returns its typed Language.
func ParseLanguage(raw string) (Language, error) {
	eco, ok := Lookup(Language(raw))
	if !ok {
		return "", fmt.Errorf("%w: %q", ErrUnknownLanguage, raw)
	}
	return eco.Language, nil
}

func pathManifest(lang Language, color Color, icon, filename, commentPrefix string, idRe, pathRe *regexp.Regexp) Ecosystem {
	return Ecosystem{
		Language: lang,
		Color:    color,
		Icon:     icon,
		Detect: func(dir string) (Meta, bool, error) {
			data, ok, err := readOptional(filepath.Join(dir, filename))
			if err != nil || !ok {
				return Meta{}, false, err
			}
			var id string
			if idRe != nil {
				clean := stripLineComments(data, commentPrefix)
				if m := idRe.FindSubmatch(clean); len(m) == 2 {
					id = string(m[1])
				}
			}
			return Meta{ID: id}, true, nil
		},
		Dependencies: func(p Target, repo Repo) ([]string, error) {
			data, ok, err := readOptional(filepath.Join(p.Dir, filename))
			if err != nil || !ok {
				return nil, err
			}
			clean := stripLineComments(data, commentPrefix)
			deps := newDepSet(p.Name)
			for _, m := range pathRe.FindAllSubmatch(clean, -1) {
				if len(m) >= 2 {
					deps.addPath(p.Dir, string(m[1]), repo)
				}
			}
			return deps.list, nil
		},
	}
}

func stripLineComments(data []byte, prefix string) []byte {
	if prefix == "" {
		return data
	}
	var out bytes.Buffer
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		out.WriteString(stripCommentFromLine(scanner.Text(), prefix))
		out.WriteByte('\n')
	}
	return out.Bytes()
}

func stripCommentFromLine(line, prefix string) string {
	var quote byte
	escaped := false
	for i := 0; i < len(line); i++ {
		ch := line[i]
		if escaped {
			escaped = false
			continue
		}
		if quote != 0 {
			switch ch {
			case '\\':
				escaped = true
			case quote:
				quote = 0
			}
			continue
		}
		if ch == '"' || ch == '\'' {
			quote = ch
			continue
		}
		if strings.HasPrefix(line[i:], prefix) {
			return line[:i]
		}
	}
	return line
}

type depSet struct {
	self string
	seen map[string]bool
	list []string
}

func newDepSet(self string) *depSet {
	return &depSet{self: self, seen: make(map[string]bool)}
}

func (d *depSet) add(name string) {
	if name == "" || name == d.self || d.seen[name] {
		return
	}
	d.seen[name] = true
	d.list = append(d.list, name)
}

func (d *depSet) addPath(baseDir, rel string, repo Repo) bool {
	if rel == "" {
		return false
	}
	abs := rel
	if !filepath.IsAbs(abs) {
		abs = filepath.Join(baseDir, rel)
	}
	if name, ok := repo.ByDir[filepath.Clean(abs)]; ok {
		d.add(name)
		return true
	}
	return false
}

func readOptional(path string) ([]byte, bool, error) {
	data, err := os.ReadFile(path) //nolint:gosec // workspace manifest path
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return data, true, nil
}
