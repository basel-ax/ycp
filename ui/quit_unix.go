//go:build linux || darwin || freebsd || netbsd || openbsd

package ui

import (
	"log"
	"os"

	"golang.org/x/sys/unix"
)

const keyESC = 27

// WatchQuit calls quit when ESC is pressed. It turns off line buffering and echo
// until the returned function is called, so call it before exiting. Ctrl+C keeps
// raising SIGINT. It does nothing when stdin is not a terminal.
func WatchQuit(quit func()) (restore func()) {
	fd := int(os.Stdin.Fd())
	old, err := unix.IoctlGetTermios(fd, ioctlGetTermios)
	if err != nil {
		log.Printf("Warning: ESC listener not available: %v", err)
		return func() {}
	}
	keys := *old
	keys.Lflag &^= unix.ICANON | unix.ECHO
	keys.Cc[unix.VMIN], keys.Cc[unix.VTIME] = 1, 0
	if err := unix.IoctlSetTermios(fd, ioctlSetTermios, &keys); err != nil {
		log.Printf("Warning: ESC listener not available: %v", err)
		return func() {}
	}

	done, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		watchESC(fd, done, quit)
	}()

	return func() {
		close(done)
		<-stopped
		if err := unix.IoctlSetTermios(fd, ioctlSetTermios, old); err != nil {
			log.Printf("Error restoring terminal: %v", err)
		}
	}
}

// watchESC polls fd so it can also notice done. A lone ESC byte is the ESC key;
// arrow and function keys arrive as longer sequences.
func watchESC(fd int, done <-chan struct{}, quit func()) {
	fds := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
	buf := make([]byte, 16)
	for {
		select {
		case <-done:
			return
		default:
		}
		if n, err := unix.Poll(fds, 100); n <= 0 || err != nil {
			continue
		}
		n, err := unix.Read(fd, buf)
		if err != nil || n == 0 {
			return
		}
		if n == 1 && buf[0] == keyESC {
			quit()
			return
		}
	}
}
