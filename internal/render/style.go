package render

import (
	"fmt"
	"io"
	"os"
	"time"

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
	ecosystem.ColorDefault: ansiDim,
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
	if os.Getenv("TERM") == "dumb" {
		return false
	}
	if os.Getenv("FORCE_COLOR") != "" || os.Getenv("CLICOLOR_FORCE") != "" {
		return true
	}
	if f, ok := w.(*os.File); ok {
		if info, err := f.Stat(); err == nil && (info.Mode()&os.ModeCharDevice) != 0 {
			return true
		}
		if os.Getenv("GITHUB_ACTIONS") == "true" {
			return true
		}
	}
	return false
}

// RunStart writes the start banner for a delegated project command.
func RunStart(w io.Writer, color bool, project, cmdStr string) {
	_, _ = fmt.Fprintf(w, "%s %s %s\n",
		paint(color, ansiBold+ansiCyan, "▸"),
		paint(color, ansiBold, project),
		paint(color, ansiDim, cmdStr),
	)
}

// RunOK writes the success line for a completed project command.
func RunOK(w io.Writer, color bool, project string, d time.Duration) {
	_, _ = fmt.Fprintf(w, "%s %s %s\n",
		paint(color, ansiGreen, "✓"),
		project,
		paint(color, ansiDim, "("+d.Round(time.Millisecond).String()+")"),
	)
}

// RunFail writes the failure line for a failed project command.
func RunFail(w io.Writer, color bool, project string, err error) {
	_, _ = fmt.Fprintf(w, "%s %s %s\n",
		paint(color, ansiBold+ansiRed, "✗"),
		paint(color, ansiBold, project),
		paint(color, ansiRed, "("+err.Error()+")"),
	)
}

// RunPrefix formats the line prefix used during parallel execution.
func RunPrefix(color bool, project string) string {
	return paint(color, ansiDim, "["+project+"]") + " "
}

func paint(enabled bool, code, text string) string {
	if !enabled || code == "" || text == "" {
		return text
	}
	return code + text + ansiReset
}

func formatLanguage(enabled bool, lang ecosystem.Language) string {
	label := string(lang)
	code := ansiDim
	if eco, ok := ecosystem.Lookup(lang); ok {
		if eco.Icon != "" {
			label = eco.Icon + " " + label
		}
		if c, ok := colorCodes[eco.Color]; ok {
			code = c
		}
	}
	return paint(enabled, code, label)
}
