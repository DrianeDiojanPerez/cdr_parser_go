package ports

import (
	"context"

	"cdr_parser_go/internal/module/ingest/core/domain"
)

type CdrRepository interface {
	Table() string
	CreateTableIfMissing(ctx context.Context) error
	RowsOfFile(ctx context.Context, filename string) (uint64, error)
	Insert(ctx context.Context, rowBinary []byte) error
}

type Notifier interface {
	Notify(subject string, body string) error
}

type FileStore interface {
	Read(path string) ([]byte, error)

	// The marker says that the rows of a file are on their way in. It is
	// what tells an interrupted load from a file that was loaded before.
	HasMarker(name string) bool
	SetMarker(name string) error
	ClearMarker(name string)

	PutInDone(path string, name string, outputs domain.Outputs) error
	PutInFailed(path string, name string, outputs *domain.Outputs, reason string) error

	IncomingFolder() string
	DoneFolder() string
	FailedFolder() string
}

type IngestService interface {
	// Handle gives an unavailable error when the file was left in place and
	// can be handed in again later.
	Handle(ctx context.Context, path string) (domain.FileOutcome, error)
}
