package folderevents

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

const (
	changed = unix.IN_CREATE | unix.IN_MODIFY
	closed  = unix.IN_CLOSE_WRITE | unix.IN_MOVED_TO
	gone    = unix.IN_MOVED_FROM | unix.IN_DELETE

	// Room for a few hundred events in one read.
	eventBufferSize = 64 * 1024
)

var (
	ErrEventsLost = errors.New("linux dropped some folder events")
	ErrFolderGone = errors.New("the watched folder is gone or was moved")
)

type Event struct {
	Path string
	Mask uint32
}

func (e Event) has(mask uint32) bool {
	return e.Mask&mask != 0
}

// Changed is a create or a write. The writer may still hold the file open.
func (e Event) Changed() bool { return e.has(changed) }

// Closed is a writer closing the file, or a file renamed or moved in,
// which nobody is writing to any more.
func (e Event) Closed() bool { return e.has(closed) }

func (e Event) Gone() bool { return e.has(gone) }

type Watcher struct {
	source *os.File
	events chan Event
	errors chan error
	stop   chan struct{}
}

func Watch(folder string) (*Watcher, error) {
	descriptor, err := unix.InotifyInit1(unix.IN_CLOEXEC | unix.IN_NONBLOCK)
	if err != nil {
		return nil, fmt.Errorf("cannot start the folder watcher: %w", err)
	}

	// As an os.File the descriptor is read through the Go poller, so
	// closing it wakes the reader up.
	source := os.NewFile(uintptr(descriptor), "inotify")

	if _, err := unix.InotifyAddWatch(descriptor, folder, changed|closed|gone); err != nil {
		source.Close()

		return nil, fmt.Errorf("cannot watch %s: %w", folder, err)
	}

	watching := &Watcher{
		source: source,
		events: make(chan Event),
		errors: make(chan error),
		stop:   make(chan struct{}),
	}

	go watching.read(folder)

	return watching, nil
}

func (w *Watcher) Events() <-chan Event { return w.events }
func (w *Watcher) Errors() <-chan error { return w.errors }

func (w *Watcher) Close() {
	close(w.stop)
	w.source.Close()
}

func (w *Watcher) read(folder string) {
	defer close(w.events)

	buffer := make([]byte, eventBufferSize)

	for {
		size, err := w.source.Read(buffer)
		if err != nil {
			if !errors.Is(err, os.ErrClosed) {
				w.report(err)
			}

			return
		}

		for _, event := range eventsIn(buffer[:size], folder) {
			if !w.pass(event) {
				return
			}
		}
	}
}

func (w *Watcher) pass(event Event) bool {
	switch {
	case event.has(unix.IN_Q_OVERFLOW):
		return w.report(ErrEventsLost)
	case event.has(unix.IN_IGNORED):
		return w.report(ErrFolderGone)
	}

	select {
	case w.events <- event:
		return true
	case <-w.stop:
		return false
	}
}

func (w *Watcher) report(err error) bool {
	select {
	case w.errors <- err:
		return true
	case <-w.stop:
		return false
	}
}

func eventsIn(data []byte, folder string) []Event {
	var events []Event

	// Linux writes each event as 16 fixed bytes, which are the watch, the
	// mask, a cookie and the name length, and then the name, padded with
	// zero bytes.
	for len(data) >= unix.SizeofInotifyEvent {
		mask := binary.NativeEndian.Uint32(data[4:])
		nameLength := int(binary.NativeEndian.Uint32(data[12:]))
		data = data[unix.SizeofInotifyEvent:]

		if nameLength > len(data) {
			break
		}

		name, _, _ := bytes.Cut(data[:nameLength], []byte{0})
		data = data[nameLength:]

		events = append(events, Event{Path: filepath.Join(folder, string(name)), Mask: mask})
	}

	return events
}
