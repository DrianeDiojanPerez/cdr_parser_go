package watcher

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"cdr_parser_go/internal/shared/mount"
)

const (
	quiet      = 300 * time.Millisecond
	shortWait  = 900 * time.Millisecond
	closeLimit = 2 * time.Second
	longWait   = 5 * time.Second
)

var testTiming = Timing{Quiet: quiet, PollEvery: 100 * time.Millisecond, CloseLimit: closeLimit}

func watchWithEvents(t *testing.T, folder string) *Incoming {
	t.Helper()

	kind := mount.KindOfFolder(folder)
	if kind.Place != mount.Local {
		t.Skipf("the temp folder must be on a local disk for this test, it is %v", kind)
	}

	return watchAs(t, folder, kind)
}

func watchAs(t *testing.T, folder string, kind mount.Kind) *Incoming {
	t.Helper()

	incoming, err := WatchAs(folder, kind, testTiming)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(incoming.Close)

	return incoming
}

// The loop of the real watcher, cut down to what one test needs.
func nextReadyWithin(t *testing.T, incoming *Incoming, limit time.Duration) string {
	t.Helper()

	deadline := time.After(limit)
	tick := time.NewTicker(incoming.Tick())

	defer tick.Stop()

	for {
		if path, isReady := incoming.TakeReady(); isReady {
			return filepath.Base(path)
		}

		select {
		case <-deadline:
			return ""
		case event := <-incoming.Events():
			incoming.Apply(event)
		case err := <-incoming.Errors():
			t.Fatal(err)
		case <-tick.C:
			if incoming.UsesEvents() {
				continue
			}

			if err := incoming.LookAtFolder(); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func wantNothing(t *testing.T, incoming *Incoming, limit time.Duration) {
	t.Helper()

	if name := nextReadyWithin(t, incoming, limit); name != "" {
		t.Fatalf("%s was taken too early", name)
	}
}

func wantFile(t *testing.T, incoming *Incoming, folder, name string, size int64) {
	t.Helper()

	if got := nextReadyWithin(t, incoming, longWait); got != name {
		t.Fatalf("got %q, want %q", got, name)
	}

	info, err := os.Stat(filepath.Join(folder, name))
	if err != nil || info.Size() != size {
		t.Fatalf("%s has size %v, want %d (%v)", name, info, size, err)
	}
}

func write(t *testing.T, path string, size int) {
	t.Helper()

	if err := os.WriteFile(path, make([]byte, size), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestAFileBeingWrittenIsNotTakenUntilItIsQuiet(t *testing.T) {
	folder := t.TempDir()
	incoming := watchWithEvents(t, folder)

	file, err := os.Create(filepath.Join(folder, "slow.dat"))
	if err != nil {
		t.Fatal(err)
	}

	for range 4 {
		file.Write(make([]byte, 1000))
		wantNothing(t, incoming, quiet/2)
	}

	file.Close()

	wantNothing(t, incoming, quiet/2)
	wantFile(t, incoming, folder, "slow.dat", 4000)
}

func TestAFileItsWriterHoldsOpenIsNotTakenUntilItIsClosed(t *testing.T) {
	folder := t.TempDir()
	incoming := watchWithEvents(t, folder)

	file, err := os.Create(filepath.Join(folder, "stalled.dat"))
	if err != nil {
		t.Fatal(err)
	}

	file.Write(make([]byte, 1000))

	// Well past the quiet time, as when a transfer stalls for a while.
	wantNothing(t, incoming, 3*quiet)

	file.Write(make([]byte, 1000))
	file.Close()

	wantFile(t, incoming, folder, "stalled.dat", 2000)
	wantNothing(t, incoming, shortWait)
}

func TestAFileThatIsNeverClosedIsTakenAfterTheCloseLimit(t *testing.T) {
	folder := t.TempDir()
	incoming := watchWithEvents(t, folder)

	file, err := os.Create(filepath.Join(folder, "left_open.dat"))
	if err != nil {
		t.Fatal(err)
	}

	defer file.Close()

	file.Write(make([]byte, 1000))
	started := time.Now()

	wantFile(t, incoming, folder, "left_open.dat", 1000)

	if waited := time.Since(started); waited < closeLimit {
		t.Fatalf("taken after %v, before the close limit of %v", waited, closeLimit)
	}
}

func TestAFileOpenedAgainDuringACopyIsGivenOnce(t *testing.T) {
	folder := t.TempDir()
	incoming := watchWithEvents(t, folder)
	path := filepath.Join(folder, "resumed.dat")

	write(t, path, 500)
	time.Sleep(quiet / 3)

	again, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}

	again.Write(make([]byte, 500))
	again.Close()

	wantNothing(t, incoming, quiet/2)
	wantFile(t, incoming, folder, "resumed.dat", 1000)
	wantNothing(t, incoming, shortWait)
}

func TestATemporaryFileIsTakenOnlyAfterItGetsItsRealName(t *testing.T) {
	folder := t.TempDir()
	incoming := watchWithEvents(t, folder)
	temporary := filepath.Join(folder, ".copy.dat.Xy7z")

	write(t, temporary, 100)
	write(t, filepath.Join(folder, "other.dat.part"), 100)

	wantNothing(t, incoming, shortWait)

	if err := os.Rename(temporary, filepath.Join(folder, "copy.dat")); err != nil {
		t.Fatal(err)
	}

	wantFile(t, incoming, folder, "copy.dat", 100)
	wantNothing(t, incoming, shortWait)
}

func TestAFileMovedInFromAnotherFolderIsTaken(t *testing.T) {
	outside := t.TempDir()
	folder := t.TempDir()
	incoming := watchWithEvents(t, folder)

	write(t, filepath.Join(outside, "moved.dat"), 100)

	if err := os.Rename(filepath.Join(outside, "moved.dat"), filepath.Join(folder, "moved.dat")); err != nil {
		t.Fatal(err)
	}

	wantFile(t, incoming, folder, "moved.dat", 100)
}

func TestFilesAlreadyInTheFolderAtTheStartAreTaken(t *testing.T) {
	folder := t.TempDir()

	write(t, filepath.Join(folder, "early.dat"), 100)

	if err := os.Mkdir(filepath.Join(folder, "a_folder"), 0o755); err != nil {
		t.Fatal(err)
	}

	incoming := watchWithEvents(t, folder)

	wantFile(t, incoming, folder, "early.dat", 100)
	wantNothing(t, incoming, shortWait)
}

func TestAFileThatIsRemovedWhileItWaitsIsNotTaken(t *testing.T) {
	folder := t.TempDir()
	incoming := watchWithEvents(t, folder)
	path := filepath.Join(folder, "gone.dat")

	write(t, path, 100)
	wantNothing(t, incoming, quiet/2)

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}

	wantNothing(t, incoming, shortWait)
}

func TestANetworkFolderIsLookedAtAgainAndAgainUntilAFileIsQuiet(t *testing.T) {
	folder := t.TempDir()
	incoming := watchAs(t, folder, mount.Kind{Place: mount.Network, FileSystem: "nfs4"})

	if incoming.UsesEvents() {
		t.Fatal("a network folder must not use events")
	}

	file, err := os.Create(filepath.Join(folder, "remote.dat"))
	if err != nil {
		t.Fatal(err)
	}

	defer file.Close()

	for range 4 {
		file.Write(make([]byte, 1000))
		wantNothing(t, incoming, quiet/2)
	}

	wantFile(t, incoming, folder, "remote.dat", 4000)
	wantNothing(t, incoming, shortWait)
}
