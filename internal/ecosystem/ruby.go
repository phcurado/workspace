package ecosystem

import "regexp"

// Ruby detects Bundler projects via Gemfile and infers local path dependencies.
var Ruby = pathManifest(
	LangRuby,
	ColorRed,
	"\U000f0d2d",
	"Gemfile",
	"#",
	nil,
	regexp.MustCompile(`(?:path:|(?::path\s*=>))\s*["']([^"']+)["']`),
)
