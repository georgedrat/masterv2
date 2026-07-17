package assets

import "embed"

// Bundle contains the dependency-free web UI, configuration packages, and the
// default Slice 008 intent and configuration assets.
//
//go:embed web configs config-baseline defaults
var Bundle embed.FS
