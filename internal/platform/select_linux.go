package platform

import (
	"cfgm/internal/platform/linux"
	"cfgm/internal/platform/unix"
)

var resolveRoots = linux.Resolve

var fallbackEditor = unix.Editor

var catalogMode = unix.CatalogMode
var publish = unix.Publish

var nativePathKey = unix.PathKey
