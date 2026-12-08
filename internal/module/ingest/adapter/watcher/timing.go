package watcher

import (
	"time"

	"cdr_parser_go/internal/shared/mount"
)

type Timing struct {
	Quiet     time.Duration
	PollEvery time.Duration
	// How long a file may stay open with no change before it is taken
	// without waiting for its writer to close it.
	CloseLimit time.Duration
}

func TimingFor(kind mount.Kind, quiet time.Duration) Timing {
	if kind.Place == mount.Local {
		return Timing{Quiet: quiet, PollEvery: quiet, CloseLimit: quiet * 30}
	}

	return Timing{Quiet: quiet * 6, PollEvery: quiet, CloseLimit: quiet * 6}
}
