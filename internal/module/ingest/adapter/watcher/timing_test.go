package watcher

import (
	"testing"
	"time"

	"cdr_parser_go/internal/shared/mount"
)

func TestAFolderWithNoEventsWaitsSixTimesAsLong(t *testing.T) {
	quiet := 10 * time.Second

	if got := TimingFor(mount.Kind{Place: mount.Local}, quiet).Quiet; got != quiet {
		t.Errorf("local waits %v", got)
	}

	for _, place := range []mount.Place{mount.Network, mount.Unknown} {
		if got := TimingFor(mount.Kind{Place: place}, quiet).Quiet; got != 6*quiet {
			t.Errorf("place %d waits %v", place, got)
		}
	}
}

func TestAnOpenFileOnALocalFolderIsWaitedForThirtyTimesAsLong(t *testing.T) {
	quiet := 10 * time.Second

	if got := TimingFor(mount.Kind{Place: mount.Local}, quiet).CloseLimit; got != 30*quiet {
		t.Errorf("local gives up after %v", got)
	}
}
