package watcher

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"cdr_parser_go/internal/shared/folderevents"
	"cdr_parser_go/internal/shared/mount"
)

type waitingFile struct {
	lastChange   time.Time
	size         int64
	beingWritten bool
}

type fileState struct {
	size     int64
	modified time.Time
}

type Incoming struct {
	folder  string
	timing  Timing
	waiting map[string]*waitingFile
	// What was handed out, so a look at the whole folder does not bring a
	// file back while it is still being loaded.
	taken map[string]fileState
	// Nil on a folder that gives no events.
	watching *folderevents.Watcher
}

func Watch(folder string, quiet time.Duration) (*Incoming, error) {
	folder, err := filepath.Abs(folder)
	if err == nil {
		folder, err = filepath.EvalSymlinks(folder)
	}

	if err != nil {
		return nil, fmt.Errorf("cannot open the incoming folder %s: %w", folder, err)
	}

	kind := mount.KindOfFolder(folder)

	return WatchAs(folder, kind, TimingFor(kind, quiet))
}

func WatchAs(folder string, kind mount.Kind, timing Timing) (*Incoming, error) {
	incoming := &Incoming{
		folder:  folder,
		timing:  timing,
		waiting: make(map[string]*waitingFile),
		taken:   make(map[string]fileState),
	}

	if kind.Place == mount.Local {
		watching, err := folderevents.Watch(folder)
		if err != nil {
			return nil, err
		}

		incoming.watching = watching
	}

	slog.Info("watching the incoming folder",
		"folder", folder,
		"kind", kind.String(),
		"uses_system_events", incoming.watching != nil,
		"quiet_seconds", timing.Quiet.Seconds(),
	)

	// The watcher is already running, so a file that lands during this
	// first look is seen by one of the two.
	if err := incoming.LookAtFolder(); err != nil {
		incoming.Close()

		return nil, err
	}

	return incoming, nil
}

func (i *Incoming) Close() {
	if i.watching != nil {
		i.watching.Close()
	}
}

// Events and Errors give nil on a folder with no events. A nil channel
// never delivers, which is what a select needs there.
func (i *Incoming) Events() <-chan folderevents.Event {
	if i.watching == nil {
		return nil
	}

	return i.watching.Events()
}

func (i *Incoming) Errors() <-chan error {
	if i.watching == nil {
		return nil
	}

	return i.watching.Errors()
}

func (i *Incoming) UsesEvents() bool {
	return i.watching != nil
}

func (i *Incoming) Tick() time.Duration {
	return min(max(i.timing.Quiet/4, 10*time.Millisecond), time.Second)
}

func (i *Incoming) PollEvery() time.Duration {
	return i.timing.PollEvery
}

func stateOfFile(path string) (fileState, bool) {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return fileState{}, false
	}

	return fileState{size: info.Size(), modified: info.ModTime()}, true
}

func sizeOfFile(path string) (int64, bool) {
	state, isFile := stateOfFile(path)

	return state.size, isFile
}

func (i *Incoming) noteChange(path string, beingWritten bool) {
	if IsTemporaryName(path) {
		return
	}

	size, isFile := sizeOfFile(path)
	if !isFile {
		delete(i.waiting, path)

		return
	}

	i.waiting[path] = &waitingFile{lastChange: time.Now(), size: size, beingWritten: beingWritten}
}

// LookAtFolder notes every file that is not known yet. A known file keeps
// its quiet time, a new size is found when the file is about to be taken.
func (i *Incoming) LookAtFolder() error {
	entries, err := os.ReadDir(i.folder)
	if err != nil {
		return fmt.Errorf("cannot list %s: %w", i.folder, err)
	}

	stillTaken := make(map[string]fileState)

	for _, entry := range entries {
		path := filepath.Join(i.folder, entry.Name())

		if _, known := i.waiting[path]; known {
			continue
		}

		before, wasTaken := i.taken[path]
		now, isFile := stateOfFile(path)

		if wasTaken && isFile && before == now {
			stillTaken[path] = before

			continue
		}

		i.noteChange(path, false)
	}

	i.taken = stillTaken

	return nil
}

func (i *Incoming) Apply(event folderevents.Event) {
	slog.Debug("folder event", "mask", event.Mask, "path", event.Path)

	switch {
	case event.Gone():
		delete(i.waiting, event.Path)
	case event.Closed():
		i.noteChange(event.Path, false)
	case event.Changed():
		i.noteChange(event.Path, true)
	}
}

func (i *Incoming) ApplyError(err error) error {
	if errors.Is(err, folderevents.ErrEventsLost) {
		slog.Warn("some folder events were lost, looking at the whole folder again")
	} else {
		slog.Warn("folder watcher reported a problem", "error", err)
	}

	return i.LookAtFolder()
}

func (i *Incoming) TakeReady() (string, bool) {
	now := time.Now()

	for path, waiting := range i.waiting {
		// A file its writer still holds open is only taken when the writer
		// seems to have died without closing it.
		needed := i.timing.Quiet
		if waiting.beingWritten {
			needed = i.timing.CloseLimit
		}

		if now.Sub(waiting.lastChange) < needed {
			continue
		}

		// A change that came with no event, as on a network folder, only
		// shows as a new size, so the quiet time starts again.
		state, isFile := stateOfFile(path)

		switch {
		case !isFile:
			delete(i.waiting, path)
		case state.size != waiting.size:
			waiting.size = state.size
			waiting.lastChange = now
		default:
			if waiting.beingWritten {
				slog.Warn("file was never closed by its writer, taking it anyway", "file", path)
			}

			delete(i.waiting, path)
			i.taken[path] = state

			return path, true
		}
	}

	return "", false
}

func (i *Incoming) TryAgainLater(path string) {
	i.noteChange(path, false)
}

// Finished is for a file that was handled. One that could not be moved
// away stays known, so it is not handed out again and again.
func (i *Incoming) Finished(path string) {
	if _, isFile := stateOfFile(path); !isFile {
		delete(i.taken, path)
	}
}
