package config

import (
	"log/slog"
	"strings"

	"cdr_parser_go/internal/shared/env"
)

const LevelTrace = slog.LevelDebug - 4

type Environment string

const (
	Local       Environment = "local"
	Development Environment = "development"
	Production  Environment = "production"
)

func (e Environment) IsProduction() bool {
	return e == Production
}

type Logger struct {
	Level       slog.Level
	Directory   string
	Environment Environment
}

func parseLogLevel(value string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "trace":
		return LevelTrace, nil
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, &env.InvalidError{Key: "LOGGER_LEVEL", Value: value}
	}
}

func parseEnvironment(value string) (Environment, error) {
	switch environment := Environment(strings.ToLower(strings.TrimSpace(value))); environment {
	case Local, Development, Production:
		return environment, nil
	default:
		return "", &env.InvalidError{Key: "APP_ENVIRONMENT", Value: value}
	}
}
