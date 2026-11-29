//go:build linux || darwin

package unix

func Editor() string { return "vi" }
