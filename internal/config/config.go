package config

import (
	"time"

	"cdr_parser_go/internal/module/cdr/core/domain"
	"cdr_parser_go/internal/shared/env"

	"github.com/joho/godotenv"
)

type AppConfig struct {
	Logger     Logger
	Report     Report
	Folders    Folders
	Clickhouse Clickhouse
	Mail       Mail
}

func NewAppConfig() (*AppConfig, error) {
	cfg := &AppConfig{}

	if err := cfg.Load(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (cfg *AppConfig) Load() error {
	// A missing .env file is normal when one file is parsed by hand.
	_ = godotenv.Load()

	cfg.LoadReportConfig()

	for _, load := range []func() error{
		cfg.LoadLoggerConfig,
		cfg.LoadFoldersConfig,
		cfg.LoadClickhouseConfig,
		cfg.LoadMailConfig,
	} {
		if err := load(); err != nil {
			return err
		}
	}

	return nil
}

func (cfg *AppConfig) LoadLoggerConfig() error {
	level, err := parseLogLevel(env.StringOr("LOGGER_LEVEL", "info"))
	if err != nil {
		return err
	}

	environment, err := parseEnvironment(env.StringOr("APP_ENVIRONMENT", "development"))
	if err != nil {
		return err
	}

	cfg.Logger = Logger{
		Level:       level,
		Directory:   env.StringOr("LOGGER_DIRECTORY", "storage/logs"),
		Environment: environment,
	}

	return nil
}

func (cfg *AppConfig) LoadReportConfig() {
	cfg.Report.File, _ = env.String("REPORT_FILE")
}

func (cfg *AppConfig) LoadFoldersConfig() error {
	quiet, err := env.IntOr("INCOMING_QUIET_SECONDS", 10, 1, 86400)
	if err != nil {
		return err
	}

	parallel, err := env.IntOr("PARALLEL_FILES", 8, 1, 1024)
	if err != nil {
		return err
	}

	cfg.Folders = Folders{
		Incoming:      env.StringOr("INCOMING_DIR", "data/incoming"),
		Done:          env.StringOr("DONE_DIR", "data/done"),
		Failed:        env.StringOr("FAILED_DIR", "data/failed"),
		Quiet:         time.Duration(quiet) * time.Second,
		ParallelFiles: parallel,
	}

	return nil
}

func (cfg *AppConfig) LoadClickhouseConfig() error {
	port, err := env.IntOr("CLICKHOUSE_HTTP_PORT", 8123, 1, 65535)
	if err != nil {
		return err
	}

	cfg.Clickhouse = Clickhouse{
		Host:     env.StringOr("CLICKHOUSE_HOST", "127.0.0.1"),
		Port:     port,
		Database: env.StringOr("CLICKHOUSE_DB", "cdr"),
		Username: env.StringOr("CLICKHOUSE_USER", "cdr"),
		Password: env.StringOr("CLICKHOUSE_PASSWORD", ""),
		Table:    env.StringOr("TABLE_NAME", domain.DefaultTable),
	}

	return nil
}

func (cfg *AppConfig) LoadMailConfig() error {
	port, err := env.IntOr("MAIL_PORT", 1025, 1, 65535)
	if err != nil {
		return err
	}

	encryption, err := parseMailEncryption(env.StringOr("MAIL_TLS", "none"))
	if err != nil {
		return err
	}

	cfg.Mail = Mail{
		Host:       env.StringOr("MAIL_HOST", ""),
		Port:       port,
		Encryption: encryption,
		Username:   env.StringOr("MAIL_USER", ""),
		Password:   env.StringOr("MAIL_PASSWORD", ""),
		From:       env.StringOr("MAIL_FROM", "cdr-parser@localhost"),
		To:         env.List("MAIL_TO"),
	}

	return nil
}
