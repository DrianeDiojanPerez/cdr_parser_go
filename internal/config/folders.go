package config

import "time"

type Folders struct {
	Incoming string
	Done     string
	Failed   string
	// How long a new file must stay unchanged before it is taken.
	Quiet         time.Duration
	ParallelFiles int
}
