package platform

import (
	"cfgm/internal/platform/linux"
	"cfgm/internal/platform/unix"
)

var resolveRoots = linux.Resolve

var fallbackEditor = unix.Editor

var nativePathKey = unix.PathKey
