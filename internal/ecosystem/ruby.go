package ecosystem

import "regexp"

// Ruby detects Bundler projects via Gemfile and infers local path dependencies.
var Ruby = pathManifest(
	LangRuby,
	ColorRed,
	"Gemfile",
	"#",
	nil,
	regexp.MustCompile(`(?:path:|(?::path\s*=>))\s*["']([^"']+)["']`),
)
