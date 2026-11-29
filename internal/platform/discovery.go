package platform

// PathKey compares native candidate spellings without replacing symlink paths
// with their targets. Native case handling belongs to the selected adapter.
func PathKey(path string) string { return nativePathKey(path) }
