package storage

import (
	"os"
	"path/filepath"

	"cdr_parser_go/internal/config"
	"cdr_parser_go/internal/module/ingest/core/domain"
	"cdr_parser_go/internal/module/ingest/core/ports"
	"cdr_parser_go/internal/shared/files"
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

// The name starts with a dot, so the folder watcher leaves it alone.
func (s *DiskFileStore) MarkerPath(name string) string {
	return filepath.Join(s.incoming, "."+name+".loading")
}

func (s *DiskFileStore) putAway(path, name, target string, outputs *domain.Outputs, reason string) error {
	keptName := files.FreeName(target, name)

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

	if err := files.Move(path, filepath.Join(target, keptName)); err != nil {
		return domain.NewStorageError("move", path, err)
	}

	return nil
}

func (s *DiskFileStore) Read(path string) ([]byte, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, domain.NewStorageError("read", path, err)
	}

	return content, nil
}

func (s *DiskFileStore) HasMarker(name string) bool {
	return files.Exists(s.MarkerPath(name))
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
