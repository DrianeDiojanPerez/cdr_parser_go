package storage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"cdr_parser_go/internal/config"
	"cdr_parser_go/internal/module/ingest/core/domain"
	"cdr_parser_go/internal/module/ingest/core/ports"
)

const (
	folderMode = 0o755
	fileMode   = 0o644
)

type DiskFileStore struct {
	incoming string
	done     string
	failed   string
}

var _ ports.FileStore = (*DiskFileStore)(nil)

func NewDiskFileStore(folders config.Folders) (*DiskFileStore, error) {
	for _, folder := range []string{folders.Incoming, folders.Done, folders.Failed} {
		if err := os.MkdirAll(folder, folderMode); err != nil {
			return nil, domain.NewStorageError("create the folder", folder, err)
		}
	}

	return &DiskFileStore{
		incoming: folders.Incoming,
		done:     folders.Done,
		failed:   folders.Failed,
	}, nil
}

func exists(path string) bool {
	_, err := os.Lstat(path)

	return err == nil
}

func freeName(folder, name string) string {
	candidate := name

	for round := 2; exists(filepath.Join(folder, candidate)); round++ {
		candidate = fmt.Sprintf("%s.%d", name, round)
	}

	return candidate
}

func copyFile(from, to string) error {
	source, err := os.Open(from)
	if err != nil {
		return err
	}

	defer source.Close()

	target, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, fileMode)
	if err != nil {
		return err
	}

	if _, err := io.Copy(target, source); err != nil {
		target.Close()

		return err
	}

	return target.Close()
}

// The folders can be separate mounts, as they are in the container, and a
// rename does not work from one mount to another.
func moveFile(from, to string) error {
	if os.Rename(from, to) == nil {
		return nil
	}

	if err := copyFile(from, to); err != nil {
		return domain.NewStorageError("copy to", to, err)
	}

	if err := os.Remove(from); err != nil {
		return domain.NewStorageError("remove", from, err)
	}

	return nil
}

// The name starts with a dot, so the folder watcher leaves it alone.
func (s *DiskFileStore) MarkerPath(name string) string {
	return filepath.Join(s.incoming, "."+name+".loading")
}

func (s *DiskFileStore) putAway(path, name, target string, outputs *domain.Outputs, reason string) error {
	keptName := freeName(target, name)

	write := func(ending string, content []byte) error {
		path := filepath.Join(target, keptName+ending)

		if err := os.WriteFile(path, content, fileMode); err != nil {
			return domain.NewStorageError("write", path, err)
		}

		return nil
	}

	if outputs != nil {
		if err := write(".sql", outputs.SQL); err != nil {
			return err
		}

		if err := write(".sql.skipped.txt", []byte(outputs.Report)); err != nil {
			return err
		}
	}

	if reason != "" {
		if err := write(".reason.txt", []byte(reason+"\n")); err != nil {
			return err
		}
	}

	return moveFile(path, filepath.Join(target, keptName))
}

func (s *DiskFileStore) Read(path string) ([]byte, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, domain.NewStorageError("read", path, err)
	}

	return content, nil
}

func (s *DiskFileStore) HasMarker(name string) bool {
	return exists(s.MarkerPath(name))
}

func (s *DiskFileStore) SetMarker(name string) error {
	marker := s.MarkerPath(name)

	if err := os.WriteFile(marker, nil, fileMode); err != nil {
		return domain.NewStorageError("write", marker, err)
	}

	return nil
}

func (s *DiskFileStore) ClearMarker(name string) {
	_ = os.Remove(s.MarkerPath(name))
}

func (s *DiskFileStore) PutInDone(path string, name string, outputs domain.Outputs) error {
	return s.putAway(path, name, s.done, &outputs, "")
}

func (s *DiskFileStore) PutInFailed(path string, name string, outputs *domain.Outputs, reason string) error {
	return s.putAway(path, name, s.failed, outputs, reason)
}

func (s *DiskFileStore) IncomingFolder() string { return s.incoming }
func (s *DiskFileStore) DoneFolder() string     { return s.done }
func (s *DiskFileStore) FailedFolder() string   { return s.failed }
