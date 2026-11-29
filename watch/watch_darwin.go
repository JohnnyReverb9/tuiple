package watch

import (
	"sync"
	"time"

	"golang.org/x/sys/unix"
)

// kqueue watches directories through kevent's vnode filter. Each one is
// opened with O_EVTONLY, which does not keep a disk from being ejected.
type kqueue struct {
	fd     int
	mu     sync.Mutex
	dirs   map[int]string // open descriptor → directory
	events chan string
	done   chan struct{}
}

// New starts a kqueue watcher.
func New() (Watcher, error) {
	fd, err := unix.Kqueue()
	if err != nil {
		return nil, err
	}
	k := &kqueue{fd: fd, dirs: map[int]string{}, events: make(chan string, 64), done: make(chan struct{})}
	go k.loop()
	return k, nil
}

func (k *kqueue) Events() <-chan string { return k.events }

func (k *kqueue) Watch(dirs []string) {
	k.mu.Lock()
	defer k.mu.Unlock()
	want := map[string]bool{}
	for _, d := range dirs {
		want[d] = true
	}
	for fd, d := range k.dirs {
		if !want[d] {
			unix.Close(fd) // closing drops its kevent too
			delete(k.dirs, fd)
		} else {
			delete(want, d)
		}
	}
	for d := range want {
		fd, err := unix.Open(d, unix.O_EVTONLY, 0)
		if err != nil {
			continue
		}
		ev := unix.Kevent_t{}
		unix.SetKevent(&ev, fd, unix.EVFILT_VNODE, unix.EV_ADD|unix.EV_CLEAR)
		ev.Fflags = unix.NOTE_WRITE | unix.NOTE_DELETE | unix.NOTE_RENAME | unix.NOTE_EXTEND | unix.NOTE_ATTRIB
		if _, err := unix.Kevent(k.fd, []unix.Kevent_t{ev}, nil, nil); err != nil {
			unix.Close(fd)
			continue
		}
		k.dirs[fd] = d
	}
}

func (k *kqueue) loop() {
	buf := make([]unix.Kevent_t, 16)
	timeout := unix.NsecToTimespec(int64(500 * time.Millisecond))
	for {
		select {
		case <-k.done:
			return
		default:
		}
		n, err := unix.Kevent(k.fd, nil, buf, &timeout)
		if err != nil && err != unix.EINTR {
			return
		}
		for _, ev := range buf[:max(0, n)] {
			k.mu.Lock()
			d, ok := k.dirs[int(ev.Ident)]
			k.mu.Unlock()
			if ok {
				select {
				case k.events <- d:
				default: // a change is already pending; one is enough
				}
			}
		}
	}
}

func (k *kqueue) Close() {
	close(k.done)
	k.mu.Lock()
	for fd := range k.dirs {
		unix.Close(fd)
	}
	k.dirs = map[int]string{}
	k.mu.Unlock()
	unix.Close(k.fd)
}
