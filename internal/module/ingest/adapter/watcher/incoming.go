package watcher

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/fsnotify/fsnotify"
)

type waitingFile struct {
	lastChange time.Time
	size       int64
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
	watcher *fsnotify.Watcher
}

func Watch(folder string, quiet time.Duration) (*Incoming, error) {
	folder, err := filepath.Abs(folder)
	if err == nil {
		folder, err = filepath.EvalSymlinks(folder)
	}

	if err != nil {
		return nil, fmt.Errorf("cannot open the incoming folder %s: %w", folder, err)
	}

	kind := KindOfFolder(folder)

	return WatchAs(folder, kind, TimingFor(kind, quiet))
}

func WatchAs(folder string, kind FolderKind, timing Timing) (*Incoming, error) {
	incoming := &Incoming{
		folder:  folder,
		timing:  timing,
		waiting: make(map[string]*waitingFile),
		taken:   make(map[string]fileState),
	}

	if kind.Place == Local {
		watcher, err := fsnotify.NewWatcher()
		if err != nil {
			return nil, fmt.Errorf("cannot start the folder watcher: %w", err)
		}

		if err := watcher.Add(folder); err != nil {
			watcher.Close()

			return nil, fmt.Errorf("cannot watch %s: %w", folder, err)
		}

		incoming.watcher = watcher
	}

	slog.Info("watching the incoming folder",
		"folder", folder,
		"kind", kind.String(),
		"uses_system_events", incoming.watcher != nil,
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
	if i.watcher != nil {
		i.watcher.Close()
	}
}

// Events and Errors give nil on a folder with no events. A nil channel
// never delivers, which is what a select needs there.
func (i *Incoming) Events() <-chan fsnotify.Event {
	if i.watcher == nil {
		return nil
	}

	return i.watcher.Events
}

func (i *Incoming) Errors() <-chan error {
	if i.watcher == nil {
		return nil
	}

	return i.watcher.Errors
}

func (i *Incoming) UsesEvents() bool {
	return i.watcher != nil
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

func (i *Incoming) noteChange(path string) {
	if IsTemporaryName(path) {
		return
	}

	size, isFile := sizeOfFile(path)
	if !isFile {
		delete(i.waiting, path)

		return
	}

	i.waiting[path] = &waitingFile{lastChange: time.Now(), size: size}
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

		i.noteChange(path)
	}

	i.taken = stillTaken

	return nil
}

func (i *Incoming) Apply(event fsnotify.Event) {
	slog.Debug("folder event", "kind", event.Op.String(), "path", event.Name)

	// A rename names the old path. The new one comes as a create.
	if event.Has(fsnotify.Remove) || event.Has(fsnotify.Rename) {
		delete(i.waiting, event.Name)

		return
	}

	i.noteChange(event.Name)
}

func (i *Incoming) ApplyError(err error) error {
	if errors.Is(err, fsnotify.ErrEventOverflow) {
		slog.Warn("some folder events were lost, looking at the whole folder again")
	} else {
		slog.Warn("folder watcher reported a problem", "error", err)
	}

	return i.LookAtFolder()
}

func (i *Incoming) TakeReady() (string, bool) {
	now := time.Now()

	for path, waiting := range i.waiting {
		if now.Sub(waiting.lastChange) < i.timing.Quiet {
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
			delete(i.waiting, path)
			i.taken[path] = state

			return path, true
		}
	}

	return "", false
}

func (i *Incoming) TryAgainLater(path string) {
	i.noteChange(path)
}

// Finished is for a file that was handled. One that could not be moved
// away stays known, so it is not handed out again and again.
func (i *Incoming) Finished(path string) {
	if _, isFile := stateOfFile(path); !isFile {
		delete(i.taken, path)
	}
}
