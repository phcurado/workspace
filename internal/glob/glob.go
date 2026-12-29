// Package glob provides slash-separated path globbing with support for `**`.
package glob

import (
	"path"
	"path/filepath"
	"strings"
)

// Validate reports whether pattern has valid glob syntax.
func Validate(pattern string) error {
	p := normalize(pattern)
	if p == "" {
		return nil
	}
	return validateSegments(strings.Split(p, "/"))
}

// Match reports whether name matches pattern.
// Both pattern and name are normalized to forward slashes and stripped of any
// leading "./". `**` matches zero or more path segments; within a single
// segment, path.Match semantics (*, ?, [...]) apply.
func Match(pattern, name string) (bool, error) {
	p := normalize(pattern)
	n := normalize(name)
	if p == "" {
		return n == "", nil
	}
	return matchSegments(strings.Split(p, "/"), strings.Split(n, "/"))
}

// MatchAny reports whether name matches at least one pattern in patterns.
func MatchAny(patterns []string, name string) bool {
	for _, p := range patterns {
		if ok, err := Match(p, name); err == nil && ok {
			return true
		}
	}
	return false
}

func normalize(s string) string {
	s = filepath.ToSlash(s)
	s = strings.TrimPrefix(s, "./")
	s = strings.TrimSuffix(s, "/")
	return s
}

func validateSegments(segs []string) error {
	for _, seg := range segs {
		if seg == "**" {
			continue
		}
		if _, err := path.Match(seg, ""); err != nil {
			return err
		}
	}
	return nil
}

func matchSegments(pSegs, nSegs []string) (bool, error) {
	if err := validateSegments(pSegs); err != nil {
		return false, err
	}

	type state struct{ pi, ni int }
	memo := make(map[state]bool)
	var dfs func(pi, ni int) bool
	dfs = func(pi, ni int) bool {
		if pi == len(pSegs) {
			return ni == len(nSegs)
		}
		st := state{pi, ni}
		if v, ok := memo[st]; ok {
			return v
		}
		var res bool
		if pSegs[pi] == "**" {
			res = dfs(pi+1, ni) || (ni < len(nSegs) && dfs(pi, ni+1))
		} else if ni < len(nSegs) {
			if ok, _ := path.Match(pSegs[pi], nSegs[ni]); ok {
				res = dfs(pi+1, ni+1)
			}
		}
		memo[st] = res
		return res
	}
	return dfs(0, 0), nil
}
