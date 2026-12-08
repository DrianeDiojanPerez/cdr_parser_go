package provider

import (
	"fmt"
	"log/slog"

	"cdr_parser_go/internal/config"
	"cdr_parser_go/internal/shared/emailer"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

type Provider struct {
	C *config.AppConfig
	D driver.Conn
	// Nil when no mail is set up.
	Mail emailer.Emailer
}

func InjectDefaultProvider(cfg *config.AppConfig) (*Provider, error) {
	db, err := NewDatabase(cfg.Clickhouse)
	if err != nil {
		return nil, fmt.Errorf("cannot set up the ClickHouse connection: %w", err)
	}

	mail, err := NewMailer(cfg.Mail)
	if err != nil {
		return nil, err
	}

	slog.Info("rows are loaded into ClickHouse",
		"clickhouse", cfg.Clickhouse.URL(),
		"table", cfg.Clickhouse.Table,
		"files_at_once", cfg.Folders.ParallelFiles,
	)

	if mail == nil {
		slog.Warn("no mail is sent, MAIL_HOST or MAIL_TO is not set")
	} else {
		slog.Info("problems are mailed", "to", mail.Receivers())
	}

	return &Provider{C: cfg, D: db, Mail: mail}, nil
}

func (p *Provider) Close() {
	_ = p.D.Close()
}
