package ecosystem

import "regexp"

// Zig detects Zig packages via build.zig.zon and infers local .path dependencies.
var Zig = pathManifest(
	LangZig,
	ColorYellow,
	"\ue6a9",
	"build.zig.zon",
	"//",
	regexp.MustCompile(`\.name\s*=\s*(?:\.|")([a-zA-Z0-9_-]+)`),
	regexp.MustCompile(`\.path\s*=\s*"([^"]+)"`),
)
