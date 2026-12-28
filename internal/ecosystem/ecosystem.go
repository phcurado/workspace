// Package ecosystem defines the shared abstraction for detecting language
// projects and inferring their in-repo dependencies.
package ecosystem

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Language identifies a built-in language ecosystem.
type Language string

// Supported built-in language ecosystems.
const (
	LangGo     Language = "go"
	LangJS     Language = "js"
	LangRust   Language = "rust"
	LangPython Language = "python"
	LangElixir Language = "elixir"
	LangRuby   Language = "ruby"
	LangPHP    Language = "php"
	LangDart   Language = "dart"
	LangDotNet Language = "dotnet"
	LangZig    Language = "zig"
)

// ErrUnknownLanguage is returned when parsing an unsupported language identifier.
var ErrUnknownLanguage = errors.New("unknown language")

// ParseLanguage validates and converts a raw string into a typed Language.
func ParseLanguage(raw string) (Language, error) {
	lang := Language(strings.ToLower(strings.TrimSpace(raw)))
	if _, ok := Lookup(lang); !ok {
		return "", fmt.Errorf("%w: %q", ErrUnknownLanguage, raw)
	}
	return lang, nil
}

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

// Ecosystem detects projects of a language and infers their in-repo dependencies.
type Ecosystem interface {
	Language() Language
	Detect(dir string) (Meta, bool, error)
	Dependencies(p Target, repo Repo) ([]string, error)
}

type adapter struct {
	lang   Language
	detect func(dir string) (Meta, bool, error)
	deps   func(p Target, repo Repo) ([]string, error)
}

func (a adapter) Language() Language                                 { return a.lang }
func (a adapter) Detect(dir string) (Meta, bool, error)              { return a.detect(dir) }
func (a adapter) Dependencies(p Target, repo Repo) ([]string, error) { return a.deps(p, repo) }

var builtins = []Ecosystem{
	adapter{lang: LangGo, detect: detectGo, deps: goDeps},
	adapter{lang: LangJS, detect: detectJS, deps: jsDeps},
	adapter{lang: LangRust, detect: detectRust, deps: rustDeps},
	adapter{lang: LangPython, detect: detectPython, deps: pythonDeps},
	adapter{lang: LangElixir, detect: detectElixir, deps: elixirDeps},
	adapter{lang: LangRuby, detect: detectRuby, deps: rubyDeps},
	adapter{lang: LangPHP, detect: detectPHP, deps: phpDeps},
	adapter{lang: LangDart, detect: detectDart, deps: dartDeps},
	adapter{lang: LangDotNet, detect: detectDotNet, deps: dotNetDeps},
	adapter{lang: LangZig, detect: detectZig, deps: zigDeps},
}

// Default returns the 10 built-in language ecosystems in deterministic order.
func Default() []Ecosystem {
	out := make([]Ecosystem, len(builtins))
	copy(out, builtins)
	return out
}

// Lookup returns the built-in Ecosystem for lang, if supported.
func Lookup(lang Language) (Ecosystem, bool) {
	for _, eco := range builtins {
		if eco.Language() == lang {
			return eco, true
		}
	}
	return nil, false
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

func pathDepsFromRegex(manifestPath string, re *regexp.Regexp, p Target, repo Repo) ([]string, error) {
	data, err := os.ReadFile(manifestPath) //nolint:gosec // workspace manifest path
	if err != nil {
		return nil, err
	}
	deps := newDepSet(p.Name)
	for _, m := range re.FindAllSubmatch(data, -1) {
		if len(m) >= 2 {
			deps.addPath(p.Dir, string(m[1]), repo)
		}
	}
	return deps.list, nil
}
