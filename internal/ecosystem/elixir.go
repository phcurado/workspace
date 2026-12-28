package ecosystem

import "regexp"

// Elixir detects Mix projects via mix.exs and infers local path dependencies.
var Elixir = pathManifest(
	LangElixir,
	ColorMagenta,
	"\ue62d",
	"mix.exs",
	"#",
	regexp.MustCompile(`\bapp:\s*:([a-zA-Z0-9_]+)`),
	regexp.MustCompile(`\bpath:\s*"([^"]+)"`),
)
