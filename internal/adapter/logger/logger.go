package logger

import (
	"io"
	"log/slog"
	"os"

	"cdr_parser_go/internal/config"
)

// The screen copy goes to stderr, so the one line of result that the
// one-file mode prints on stdout stays clean for scripts.
func NewLogger(cfg config.Logger) (*slog.Logger, io.Closer, error) {
	file, err := NewWriter(cfg.Directory)
	if err != nil {
		return nil, nil, err
	}

	var output io.Writer = file

	if !cfg.Environment.IsProduction() {
		output = io.MultiWriter(file, os.Stderr)
	}

	handler := slog.NewJSONHandler(output, &slog.HandlerOptions{Level: cfg.Level})

	return slog.New(handler), file, nil
}
