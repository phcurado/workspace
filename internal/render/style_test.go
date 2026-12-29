package render_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/phcurado/workspace/internal/ecosystem"
	"github.com/phcurado/workspace/internal/render"
)

func TestRunOutput(t *testing.T) {
	var buf bytes.Buffer
	render.RunHeader(&buf, false, false, "desktop", ecosystem.LangRust, "mise run setup", true)
	render.RunDone(&buf, false, 166*time.Millisecond)
	render.RunHeader(&buf, false, false, "docs", ecosystem.LangJS, "mise run setup", false)
	render.RunSummary(&buf, false, 2, []string{"docs"}, 1420*time.Millisecond)

	out := buf.String()
	if !strings.Contains(out, "desktop  $ mise run setup\n└─ Done in 166ms\n\ndocs  $ mise run setup\n") {
		t.Errorf("unexpected pnpm-style run output:\n%s", out)
	}
	if !strings.Contains(out, "✗ 1/2 failed: docs  1.42s") {
		t.Errorf("missing failure summary:\n%s", out)
	}
}

func TestNonStdioWriterIgnoresCIAndForceColorEnv(t *testing.T) {
	t.Setenv("GITHUB_ACTIONS", "true")
	t.Setenv("FORCE_COLOR", "1")
	t.Setenv("CLICOLOR_FORCE", "1")
	var buf bytes.Buffer
	if render.ShouldColor(&buf) {
		t.Error("ShouldColor(&buf) = true, want false")
	}
	if render.IsInteractive(&buf) {
		t.Error("IsInteractive(&buf) = true, want false")
	}
}
