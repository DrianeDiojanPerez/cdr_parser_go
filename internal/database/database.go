package database

import (
	"time"

	"cdr_parser_go/internal/config"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

const dialTimeout = 10 * time.Second

// InitializeConnection does not talk to ClickHouse yet. The first query
// does, so the program can start while ClickHouse is still down.
func InitializeConnection(cfg config.Clickhouse) (driver.Conn, error) {
	return clickhouse.Open(&clickhouse.Options{
		Protocol: clickhouse.HTTP,
		Addr:     []string{cfg.Address()},
		Auth: clickhouse.Auth{
			Database: cfg.Database,
			Username: cfg.Username,
			Password: cfg.Password,
		},
		DialTimeout: dialTimeout,
	})
}
