package platform

import (
	"cfgm/internal/platform/darwin"
	"cfgm/internal/platform/unix"
)

var resolveRoots = darwin.Resolve

var fallbackEditor = unix.Editor

var catalogMode = unix.CatalogMode
var publish = unix.Publish
