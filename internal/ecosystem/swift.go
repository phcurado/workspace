package ecosystem

import "regexp"

// Swift detects Swift packages via Package.swift and infers local .package(path:) dependencies.
var Swift = pathManifest(
	LangSwift,
	ColorRed,
	"\ue755",
	"Package.swift",
	"//",
	regexp.MustCompile(`\bname:\s*"([^"]+)"`),
	regexp.MustCompile(`\.package\s*\([^)]*\bpath:\s*"([^"]+)"`),
)
