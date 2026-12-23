package terminal

import (
	"io"
	"strconv"
	"sync"
)

// queue holds what is on its way to the program. A program that does not
// read its input must not stop tuiple, so writing never blocks.
type queue struct {
	mu     sync.Mutex
	ready  *sync.Cond
	buf    []byte
	closed bool
}

func newQueue() *queue {
	q := &queue{}
	q.ready = sync.NewCond(&q.mu)
	return q
}

func (q *queue) write(b []byte) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if !q.closed {
		q.buf = append(q.buf, b...)
		q.ready.Signal()
	}
}

func (q *queue) close() {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.closed = true
	q.ready.Signal()
}

// copyTo writes everything queued to w until the queue is closed.
func (q *queue) copyTo(w io.Writer) {
	for {
		q.mu.Lock()
		for len(q.buf) == 0 && !q.closed {
			q.ready.Wait()
		}
		b := q.buf
		q.buf = nil
		closed := q.closed
		q.mu.Unlock()
		if len(b) > 0 {
			if _, err := w.Write(b); err != nil {
				return
			}
		}
		if closed {
			return
		}
	}
}

func itoa(n int) string { return strconv.Itoa(n) }
