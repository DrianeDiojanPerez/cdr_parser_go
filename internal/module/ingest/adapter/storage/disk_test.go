package storage

import (
	"os"
	"path/filepath"
	"testing"

	"cdr_parser_go/internal/config"
	"cdr_parser_go/internal/module/ingest/adapter/watcher"
	"cdr_parser_go/internal/module/ingest/core/domain"
	"cdr_parser_go/internal/shared/files"
)

func newStore(t *testing.T) (*DiskFileStore, string) {
	t.Helper()

	root := t.TempDir()

	store, err := NewDiskFileStore(config.Folders{
		Incoming: filepath.Join(root, "in"),
		Done:     filepath.Join(root, "done"),
		Failed:   filepath.Join(root, "failed"),
	})
	if err != nil {
		t.Fatal(err)
	}

	return store, root
}

func wantExists(t *testing.T, path string, want bool) {
	t.Helper()

	if files.Exists(path) != want {
		t.Errorf("%s exists = %v, want %v", path, !want, want)
	}
}

func TestASecondFileWithTheSameNameGetsANumber(t *testing.T) {
	store, root := newStore(t)
	path := filepath.Join(root, "in/a.dat")
	outputs := domain.Outputs{SQL: []byte("sql"), Report: "report"}

	for range 2 {
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}

		if err := store.PutInDone(path, "a.dat", outputs); err != nil {
			t.Fatal(err)
		}
	}

	for _, name := range []string{"a.dat", "a.dat.sql", "a.dat.2", "a.dat.2.sql", "a.dat.2.sql.skipped.txt"} {
		wantExists(t, filepath.Join(root, "done", name), true)
	}

	wantExists(t, path, false)
}

func TestAFailedFileGetsItsReasonNextToIt(t *testing.T) {
	store, root := newStore(t)
	path := filepath.Join(root, "in/a.dat")

	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := store.PutInFailed(path, "a.dat", nil, "it is empty"); err != nil {
		t.Fatal(err)
	}

	reason, err := os.ReadFile(filepath.Join(root, "failed/a.dat.reason.txt"))
	if err != nil || string(reason) != "it is empty\n" {
		t.Errorf("reason = %q (%v)", reason, err)
	}

	wantExists(t, filepath.Join(root, "failed/a.dat.sql"), false)
}

// The folder watcher must never take the marker for a new CDR file.
func TestTheMarkerHasANameTheFolderWatcherSkips(t *testing.T) {
	store, _ := newStore(t)

	if err := store.SetMarker("a.dat"); err != nil {
		t.Fatal(err)
	}

	if !store.HasMarker("a.dat") || !watcher.IsTemporaryName(store.MarkerPath("a.dat")) {
		t.Error("the marker must be there and have a temporary name")
	}

	store.ClearMarker("a.dat")

	if store.HasMarker("a.dat") {
		t.Error("the marker must be gone")
	}
}

func TestAFileThatCannotBeReadGivesAStorageError(t *testing.T) {
	store, root := newStore(t)

	_, err := store.Read(filepath.Join(root, "in/none.dat"))

	if _, isStorage := err.(*domain.StorageError); !isStorage {
		t.Errorf("got %v", err)
	}
}
