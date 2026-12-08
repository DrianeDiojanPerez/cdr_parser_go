package files

import (
	"os"
	"path/filepath"
	"testing"
)

func TestATakenNameGetsTheNextFreeNumber(t *testing.T) {
	folder := t.TempDir()

	if got := FreeName(folder, "a.dat"); got != "a.dat" {
		t.Fatalf("got %q", got)
	}

	for _, name := range []string{"a.dat", "a.dat.2"} {
		if err := os.WriteFile(filepath.Join(folder, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	if got := FreeName(folder, "a.dat"); got != "a.dat.3" {
		t.Fatalf("got %q", got)
	}
}

func TestAMovedFileIsGoneFromItsOldPlace(t *testing.T) {
	from := filepath.Join(t.TempDir(), "a.dat")
	to := filepath.Join(t.TempDir(), "a.dat")

	if err := os.WriteFile(from, []byte("rows"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := Move(from, to); err != nil {
		t.Fatal(err)
	}

	content, err := os.ReadFile(to)
	if err != nil || string(content) != "rows" || Exists(from) {
		t.Fatalf("content %q, error %v, old file still there: %v", content, err, Exists(from))
	}
}
