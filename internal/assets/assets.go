package assets

import (
	_ "embed"
)

// StringsYAML holds the bundled application strings so the CLI works no
// matter which directory it is invoked from.
//
//go:embed strings.yml
var StringsYAML []byte
