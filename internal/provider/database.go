package provider

import (
	"cdr_parser_go/internal/config"
	"cdr_parser_go/internal/database"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

func NewDatabase(cfg config.Clickhouse) (driver.Conn, error) {
	return database.InitializeConnection(cfg)
}
