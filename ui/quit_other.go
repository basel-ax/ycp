//go:build !(linux || darwin || freebsd || netbsd || openbsd)

package ui

// WatchQuit has no ESC key support on this system; Ctrl+C still works.
func WatchQuit(func()) (restore func()) {
	return func() {}
}
