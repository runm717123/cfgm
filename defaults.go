// Package cfgm contains the discovery defaults shipped with the executable.
package cfgm

import _ "embed"

// DefaultConfig is the repository's config.yml, embedded so installed binaries
// use the same definitions without requiring the source checkout.
//
//go:embed config.yml
var DefaultConfig string
