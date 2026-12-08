package service

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"sync"

	"cdr_parser_go/internal/module/ingest/core/domain"
)

type inMemoryRepository struct {
	mu                 sync.Mutex
	rows               map[string]uint64
	inserts            int
	isDown             bool
	refuses            bool
	rowsKeptByInsert   *uint64
	insertAnswerIsLost bool
	nextFile           string
	nextRecords        uint64
}

func (r *inMemoryRepository) checkUp() error {
	if r.refuses {
		return &domain.DatabaseRefusedError{Text: "Authentication failed"}
	}

	if r.isDown {
		return &domain.DatabaseUnreachableError{Text: "connection refused"}
	}

	return nil
}

func (r *inMemoryRepository) expect(name string, records uint64) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.nextFile, r.nextRecords = name, records
}

func (r *inMemoryRepository) rowsFor(name string) uint64 {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.rows[name]
}

func (r *inMemoryRepository) setRows(name string, rows uint64) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.rows == nil {
		r.rows = make(map[string]uint64)
	}

	r.rows[name] = rows
}

func (r *inMemoryRepository) Table() string {
	return "cdr_test"
}

func (r *inMemoryRepository) CreateTableIfMissing(context.Context) error {
	return r.checkUp()
}

func (r *inMemoryRepository) RowsOfFile(_ context.Context, filename string) (uint64, error) {
	if err := r.checkUp(); err != nil {
		return 0, err
	}

	return r.rowsFor(filename), nil
}

func (r *inMemoryRepository) Insert(context.Context, []byte) error {
	if err := r.checkUp(); err != nil {
		return err
	}

	kept := r.nextRecords
	if r.rowsKeptByInsert != nil {
		kept = *r.rowsKeptByInsert
	}

	r.inserts++
	r.setRows(r.nextFile, kept)

	if r.insertAnswerIsLost {
		return &domain.DatabaseUnreachableError{Text: "connection reset"}
	}

	return nil
}

type failedFile struct {
	name   string
	reason string
}

type inMemoryFiles struct {
	contents   map[string][]byte
	markers    []string
	done       []string
	failed     []failedFile
	cannotMove bool
	cannotMark bool
}

func (f *inMemoryFiles) add(name string, content []byte) {
	if f.contents == nil {
		f.contents = make(map[string][]byte)
	}

	f.contents[name] = content
}

func (f *inMemoryFiles) takeOut(name string) error {
	if f.cannotMove {
		return domain.NewStorageError("write", "/in-memory", errors.New("disk is full"))
	}

	delete(f.contents, name)

	return nil
}

func (f *inMemoryFiles) Read(path string) ([]byte, error) {
	content, found := f.contents[filepath.Base(path)]
	if !found {
		return nil, domain.NewStorageError("read", "/in-memory", errors.New("permission denied"))
	}

	return content, nil
}

func (f *inMemoryFiles) HasMarker(name string) bool {
	return slices.Contains(f.markers, name)
}

func (f *inMemoryFiles) SetMarker(name string) error {
	if f.cannotMark {
		return domain.NewStorageError("write", "/in-memory", errors.New("read only folder"))
	}

	f.markers = append(f.markers, name)

	return nil
}

func (f *inMemoryFiles) ClearMarker(name string) {
	f.markers = slices.DeleteFunc(f.markers, func(held string) bool { return held == name })
}

func (f *inMemoryFiles) PutInDone(_ string, name string, _ domain.Outputs) error {
	if err := f.takeOut(name); err != nil {
		return err
	}

	f.done = append(f.done, name)

	return nil
}

func (f *inMemoryFiles) PutInFailed(_ string, name string, _ *domain.Outputs, reason string) error {
	if err := f.takeOut(name); err != nil {
		return err
	}

	f.failed = append(f.failed, failedFile{name: name, reason: reason})

	return nil
}

func (f *inMemoryFiles) IncomingFolder() string { return "/incoming" }
func (f *inMemoryFiles) DoneFolder() string     { return "/done" }
func (f *inMemoryFiles) FailedFolder() string   { return "/failed" }

type inMemoryNotifier struct {
	subjects []string
	bodies   []string
}

func (n *inMemoryNotifier) Notify(subject string, body string) error {
	n.subjects = append(n.subjects, subject)
	n.bodies = append(n.bodies, body)

	return nil
}
