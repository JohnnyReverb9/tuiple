package watch

import (
	"sync"
	"unsafe"

	"golang.org/x/sys/unix"
)

// inotify watches directories through Linux's inotify.
type inotify struct {
	fd     int
	mu     sync.Mutex
	dirs   map[int]string // watch descriptor → directory
	events chan string
	done   chan struct{}
}

const mask = unix.IN_CREATE | unix.IN_DELETE | unix.IN_MOVED_FROM | unix.IN_MOVED_TO |
	unix.IN_MODIFY | unix.IN_ATTRIB | unix.IN_DELETE_SELF | unix.IN_MOVE_SELF

// New starts an inotify watcher.
func New() (Watcher, error) {
	fd, err := unix.InotifyInit1(unix.IN_CLOEXEC | unix.IN_NONBLOCK)
	if err != nil {
		return nil, err
	}
	w := &inotify{fd: fd, dirs: map[int]string{}, events: make(chan string, 64), done: make(chan struct{})}
	go w.loop()
	return w, nil
}

func (w *inotify) Events() <-chan string { return w.events }

func (w *inotify) Watch(dirs []string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	want := map[string]bool{}
	for _, d := range dirs {
		want[d] = true
	}
	for wd, d := range w.dirs {
		if !want[d] {
			unix.InotifyRmWatch(w.fd, uint32(wd))
			delete(w.dirs, wd)
		} else {
			delete(want, d)
		}
	}
	for d := range want {
		if wd, err := unix.InotifyAddWatch(w.fd, d, mask); err == nil {
			w.dirs[wd] = d
		}
	}
}

func (w *inotify) loop() {
	buf := make([]byte, 64*1024)
	fds := []unix.PollFd{{Fd: int32(w.fd), Events: unix.POLLIN}}
	for {
		select {
		case <-w.done:
			return
		default:
		}
		if n, err := unix.Poll(fds, 500); err != nil || n == 0 {
			continue
		}
		n, err := unix.Read(w.fd, buf)
		if err != nil || n <= 0 {
			continue
		}
		for off := 0; off+unix.SizeofInotifyEvent <= n; {
			ev := (*unix.InotifyEvent)(unsafe.Pointer(&buf[off]))
			w.mu.Lock()
			d, ok := w.dirs[int(ev.Wd)]
			w.mu.Unlock()
			if ok {
				select {
				case w.events <- d:
				default:
				}
			}
			off += unix.SizeofInotifyEvent + int(ev.Len)
		}
	}
}

func (w *inotify) Close() {
	close(w.done)
	unix.Close(w.fd)
}
