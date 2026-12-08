package watcher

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
	errEventsLost = errors.New("linux dropped some folder events")
	errFolderGone = errors.New("the incoming folder is gone or was moved")
)

type folderEvent struct {
	path string
	mask uint32
}

func (e folderEvent) has(mask uint32) bool {
	return e.mask&mask != 0
}

type folderEvents struct {
	source *os.File
	events chan folderEvent
	errors chan error
	stop   chan struct{}
}

func watchFolder(folder string) (*folderEvents, error) {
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

	watching := &folderEvents{
		source: source,
		events: make(chan folderEvent),
		errors: make(chan error),
		stop:   make(chan struct{}),
	}

	go watching.read(folder)

	return watching, nil
}

func (f *folderEvents) close() {
	close(f.stop)
	f.source.Close()
}

func (f *folderEvents) read(folder string) {
	defer close(f.events)

	buffer := make([]byte, eventBufferSize)

	for {
		size, err := f.source.Read(buffer)
		if err != nil {
			if !errors.Is(err, os.ErrClosed) {
				f.report(err)
			}

			return
		}

		for _, event := range eventsIn(buffer[:size], folder) {
			if !f.pass(event) {
				return
			}
		}
	}
}

func (f *folderEvents) pass(event folderEvent) bool {
	switch {
	case event.has(unix.IN_Q_OVERFLOW):
		return f.report(errEventsLost)
	case event.has(unix.IN_IGNORED):
		return f.report(errFolderGone)
	}

	select {
	case f.events <- event:
		return true
	case <-f.stop:
		return false
	}
}

func (f *folderEvents) report(err error) bool {
	select {
	case f.errors <- err:
		return true
	case <-f.stop:
		return false
	}
}

func eventsIn(data []byte, folder string) []folderEvent {
	var events []folderEvent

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

		events = append(events, folderEvent{path: filepath.Join(folder, string(name)), mask: mask})
	}

	return events
}
