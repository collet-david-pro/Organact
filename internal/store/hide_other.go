//go:build !windows

package store

// hideOnWindows n'a d'effet que sous Windows.
func hideOnWindows(string) {}
