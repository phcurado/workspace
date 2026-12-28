package render

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/phcurado/workspace/internal/ecosystem"
)

const (
	ansiReset   = "\033[0m"
	ansiBold    = "\033[1m"
	ansiDim     = "\033[2m"
	ansiRed     = "\033[31m"
	ansiGreen   = "\033[32m"
	ansiYellow  = "\033[33m"
	ansiBlue    = "\033[34m"
	ansiMagenta = "\033[35m"
	ansiCyan    = "\033[36m"
)

var colorCodes = map[ecosystem.Color]string{
	ecosystem.ColorDefault: ansiCyan,
	ecosystem.ColorCyan:    ansiCyan,
	ecosystem.ColorYellow:  ansiYellow,
	ecosystem.ColorRed:     ansiRed,
	ecosystem.ColorBlue:    ansiBlue,
	ecosystem.ColorMagenta: ansiMagenta,
	ecosystem.ColorGreen:   ansiGreen,
}

// ShouldColor reports whether ANSI colors should be emitted to w.
// Respects NO_COLOR, TERM=dumb, FORCE_COLOR / CLICOLOR_FORCE, and TTY detection.
func ShouldColor(w io.Writer) bool {
	if _, noColor := os.LookupEnv("NO_COLOR"); noColor {
		return false
	}
	switch os.Getenv("TERM") {
	case "dumb", "linux":
		return false
	}
	if isStdio(w) && (os.Getenv("FORCE_COLOR") != "" || os.Getenv("CLICOLOR_FORCE") != "") {
		return true
	}
	return IsInteractive(w)
}

// IsTTY reports whether w is an interactive terminal device.
func IsTTY(w io.Writer) bool {
	if f, ok := w.(*os.File); ok {
		if info, err := f.Stat(); err == nil && (info.Mode()&os.ModeCharDevice) != 0 {
			return true
		}
	}
	return false
}

// IsInteractive reports whether w is a terminal or CI log stream where visual
// output decoration (like left-rail prefixes) is appropriate.
func IsInteractive(w io.Writer) bool {
	return IsTTY(w) || (isStdio(w) && os.Getenv("GITHUB_ACTIONS") == "true")
}

func isStdio(w io.Writer) bool {
	return w == os.Stdout || w == os.Stderr
}

// RunHeader writes a pnpm-style project header for serial execution.
func RunHeader(w io.Writer, color, icons bool, project string, lang ecosystem.Language, cmdStr string, first bool) {
	if !first {
		_, _ = fmt.Fprintln(w)
	}
	nameColor := ansiBold + ecosystemANSI(lang)
	prefix := ""
	if icons {
		if icon := formatIcon(color, lang); icon != "" {
			prefix = icon + " "
		}
	}
	_, _ = fmt.Fprintf(w, "%s%s  %s\n",
		prefix,
		paint(color, nameColor, project),
		paint(color, ansiDim, "$ "+cmdStr),
	)
}

// RunRail returns the pnpm-style left rail ("│ ") for serial command output.
func RunRail(color bool) string {
	return paint(color, ansiDim, "│") + " "
}

// RunDone writes the pnpm-style completion footer for serial execution.
func RunDone(w io.Writer, color bool, d time.Duration) {
	_, _ = fmt.Fprintf(w, "%s %s\n",
		paint(color, ansiDim, "└─"),
		paint(color, ansiGreen, "Done in "+formatDuration(d)),
	)
}

// RunFailed writes the pnpm-style failure footer for serial execution.
func RunFailed(w io.Writer, color bool, d time.Duration, err error) {
	_, _ = fmt.Fprintf(w, "%s %s %s\n",
		paint(color, ansiDim, "└─"),
		paint(color, ansiBold+ansiRed, "Failed in "+formatDuration(d)),
		paint(color, ansiRed, "("+err.Error()+")"),
	)
}

// RunGutter formats the aligned, colored left column prefix ("desktop │ ")
// used during parallel execution when output lines interleave.
func RunGutter(color bool, project string, lang ecosystem.Language, width int) string {
	pad := max(width-utf8.RuneCountInString(project), 0)
	nameColor := ansiBold + ecosystemANSI(lang)
	return paint(color, nameColor, project) + strings.Repeat(" ", pad) + " " + paint(color, ansiDim, "│") + " "
}

// RunParallelStart writes the start line for a project in parallel mode.
func RunParallelStart(w io.Writer, color bool, gutter, cmdStr string) {
	_, _ = fmt.Fprintf(w, "%s%s\n", gutter, paint(color, ansiDim, "$ "+cmdStr))
}

// RunParallelDone writes the completion line for a project in parallel mode.
func RunParallelDone(w io.Writer, color bool, gutter string, d time.Duration) {
	_, _ = fmt.Fprintf(w, "%s%s\n", gutter, paint(color, ansiGreen, "Done in "+formatDuration(d)))
}

// RunParallelFailed writes the failure line for a project in parallel mode.
func RunParallelFailed(w io.Writer, color bool, gutter string, d time.Duration, err error) {
	_, _ = fmt.Fprintf(w, "%s%s %s\n",
		gutter,
		paint(color, ansiBold+ansiRed, "Failed in "+formatDuration(d)),
		paint(color, ansiRed, "("+err.Error()+")"),
	)
}

// RunSummary writes a final summary line after running across multiple projects.
func RunSummary(w io.Writer, color bool, total int, failed []string, elapsed time.Duration) {
	if total < 2 {
		return
	}
	_, _ = fmt.Fprintln(w)
	dur := paint(color, ansiDim, formatDuration(elapsed))
	if len(failed) == 0 {
		_, _ = fmt.Fprintf(w, "%s %s  %s\n",
			paint(color, ansiBold+ansiGreen, "✓"),
			paint(color, ansiBold, fmt.Sprintf("%d/%d passed", total, total)),
			dur,
		)
		return
	}
	_, _ = fmt.Fprintf(w, "%s %s %s  %s\n",
		paint(color, ansiBold+ansiRed, "✗"),
		paint(color, ansiBold, fmt.Sprintf("%d/%d failed:", len(failed), total)),
		paint(color, ansiRed, strings.Join(failed, ", ")),
		dur,
	)
}

func formatDuration(d time.Duration) string {
	if d < time.Second {
		return d.Round(time.Millisecond).String()
	}
	return d.Round(10 * time.Millisecond).String()
}

func paint(enabled bool, code, text string) string {
	if !enabled || code == "" || text == "" {
		return text
	}
	return code + text + ansiReset
}

func ecosystemANSI(lang ecosystem.Language) string {
	if eco, ok := ecosystem.Lookup(lang); ok {
		if c, ok := colorCodes[eco.Color]; ok {
			return c
		}
	}
	return ansiCyan
}

func formatLanguage(enabled bool, lang ecosystem.Language) string {
	code := ansiDim
	if eco, ok := ecosystem.Lookup(lang); ok {
		if c, ok := colorCodes[eco.Color]; ok {
			code = c
		}
	}
	return paint(enabled, code, string(lang))
}

func formatIcon(enabled bool, lang ecosystem.Language) string {
	eco, ok := ecosystem.Lookup(lang)
	if !ok || eco.Icon == "" {
		return ""
	}
	code := ansiDim
	if c, ok := colorCodes[eco.Color]; ok {
		code = c
	}
	return paint(enabled, code, eco.Icon)
}
