// Package pathsyntax validates Windows path spelling in portable catalog data.
// It uses no native API and can validate a Windows-only list on another OS.
package pathsyntax

import "regexp"

var absolute = regexp.MustCompile(`(?i)^(?:[a-z]:[\\/]|\\\\[^\\]+\\[^\\]+)`)

func IsAbsolute(path string) bool { return absolute.MatchString(path) }
