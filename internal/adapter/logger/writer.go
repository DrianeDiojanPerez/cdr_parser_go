package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const dayLayout = "2006-01-02"

type Writer struct {
	mu        sync.Mutex
	directory string
	day       string
	file      *os.File
}

func NewWriter(directory string) (*Writer, error) {
	writer := &Writer{directory: directory}

	if err := writer.openFileOfToday(); err != nil {
		return nil, fmt.Errorf("cannot write logs into %s: %w", directory, err)
	}

	return writer, nil
}

func (w *Writer) Write(line []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if time.Now().Format(dayLayout) != w.day {
		if err := w.openFileOfToday(); err != nil {
			return 0, err
		}
	}

	return w.file.Write(line)
}

func (w *Writer) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.file.Close()
}

func (w *Writer) openFileOfToday() error {
	if err := os.MkdirAll(w.directory, 0o755); err != nil {
		return err
	}

	day := time.Now().Format(dayLayout)
	path := filepath.Join(w.directory, "log."+day+".log")

	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}

	if w.file != nil {
		_ = w.file.Close()
	}

	w.file = file
	w.day = day

	return nil
}
