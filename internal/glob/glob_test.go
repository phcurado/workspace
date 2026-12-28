package glob_test

import (
	"errors"
	"path"
	"testing"

	"github.com/phcurado/workspace/internal/glob"
)

func TestMatch(t *testing.T) {
	cases := []struct {
		name    string
		pattern string
		input   string
		want    bool
	}{
		{"exact match", "platform.yaml", "platform.yaml", true},
		{"exact mismatch nested", "platform.yaml", "apps/platform.yaml", false},
		{"single star match", "apps/*", "apps/api", true},
		{"single star does not cross slash", "apps/*", "apps/api/sub", false},
		{"trailing doublestar direct child", "apps/**", "apps/api", true},
		{"trailing doublestar nested", "apps/**", "apps/api/main.go", true},
		{"trailing doublestar prefix boundary", "apps/**", "apps2/api", false},
		{"leading doublestar zero segments", "**/values.yaml", "values.yaml", true},
		{"leading doublestar nested", "**/values.yaml", "apps/api/values.yaml", true},
		{"leading doublestar mismatch", "**/values.yaml", "apps/api/other.yaml", false},
		{"middle doublestar zero segments", "infra/**/live/*.tf", "infra/live/main.tf", true},
		{"middle doublestar nested", "infra/**/live/*.tf", "infra/terraform/live/pages.tf", true},
		{"middle doublestar too deep", "infra/**/live/*.tf", "infra/terraform/live/sub/pages.tf", false},
		{"dot-slash and trailing slash normalized", "./apps/*", "apps/web/", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := glob.Match(tc.pattern, tc.input)
			if err != nil {
				t.Fatalf("Match(%q, %q) error: %v", tc.pattern, tc.input, err)
			}
			if got != tc.want {
				t.Errorf("Match(%q, %q) = %v, want %v", tc.pattern, tc.input, got, tc.want)
			}
		})
	}
}

func TestMatchInvalidPattern(t *testing.T) {
	_, err := glob.Match("apps/[invalid", "apps/a")
	if !errors.Is(err, path.ErrBadPattern) {
		t.Fatalf("expected path.ErrBadPattern, got %v", err)
	}
}
