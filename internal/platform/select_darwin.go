package platform

import (
	"cfgm/internal/platform/macos"
	"cfgm/internal/platform/unix"
)

var resolveRoots = macos.Resolve

var fallbackEditor = unix.Editor

var catalogMode = unix.CatalogMode
var publish = unix.Publish

var nativePathKey = unix.PathKey
