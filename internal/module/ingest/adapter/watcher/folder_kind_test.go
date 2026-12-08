package watcher

import (
	"testing"
	"time"
)

const table = `23 1 0:21 / / rw,relatime shared:1 - btrfs /dev/nvme1n1p2 rw,ssd
40 23 0:21 /@home /home rw,relatime shared:20 - btrfs /dev/nvme1n1p2 rw,ssd
91 23 0:55 / /mnt/cdr rw,relatime shared:60 - nfs4 10.0.0.5:/export/cdr rw,vers=4.2
92 23 0:56 / /mnt/my\040share rw,relatime - cifs //server/share rw
93 23 0:57 / /mnt/remote rw,nosuid - fuse.sshfs user@host:/data rw
`

func kindIn(t *testing.T, folder string) FolderKind {
	t.Helper()

	fileSystem, found := FileSystemInMountTable(table, folder)
	if !found {
		t.Fatalf("%s is in no mount", folder)
	}

	return KindOfFileSystem(fileSystem)
}

func TestLongestMatchingMountDecidesTheKind(t *testing.T) {
	for folder, want := range map[string]FolderKind{
		"/home/me/data/incoming": {Place: Local, FileSystem: "btrfs"},
		"/srv/incoming":          {Place: Local, FileSystem: "btrfs"},
		"/mnt/cdr/incoming":      {Place: Network, FileSystem: "nfs4"},
		"/mnt/my share/in":       {Place: Network, FileSystem: "cifs"},
		"/mnt/remote":            {Place: Network, FileSystem: "fuse.sshfs"},
	} {
		if got := kindIn(t, folder); got != want {
			t.Errorf("%s is %v, want %v", folder, got, want)
		}
	}
}

func TestAMountNameThatOnlyStartsTheSameDoesNotMatch(t *testing.T) {
	want := FolderKind{Place: Local, FileSystem: "btrfs"}

	if got := kindIn(t, "/mnt/cdr2/incoming"); got != want {
		t.Errorf("got %v", got)
	}
}

func TestAFolderWithNoEventsWaitsSixTimesAsLong(t *testing.T) {
	quiet := 10 * time.Second

	if got := TimingFor(FolderKind{Place: Local}, quiet).Quiet; got != quiet {
		t.Errorf("local waits %v", got)
	}

	for _, place := range []Place{Network, Unknown} {
		if got := TimingFor(FolderKind{Place: place}, quiet).Quiet; got != 6*quiet {
			t.Errorf("place %d waits %v", place, got)
		}
	}
}

func TestAnOpenFileOnALocalFolderIsWaitedForThirtyTimesAsLong(t *testing.T) {
	quiet := 10 * time.Second

	if got := TimingFor(FolderKind{Place: Local}, quiet).CloseLimit; got != 30*quiet {
		t.Errorf("local gives up after %v", got)
	}
}
