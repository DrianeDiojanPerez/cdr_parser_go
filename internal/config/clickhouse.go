package config

import (
	"log/slog"
	"net"
	"strconv"
)

const masked = "************"

type Clickhouse struct {
	Host     string
	Port     int
	Database string
	Username string
	Password string
	Table    string
}

func (c Clickhouse) Address() string {
	return net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
}

func (c Clickhouse) URL() string {
	return "http://" + c.Address()
}

// LogValue keeps the password out of the logs.
func (c Clickhouse) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("host", c.Host),
		slog.Int("port", c.Port),
		slog.String("database", c.Database),
		slog.String("username", c.Username),
		slog.String("password", masked),
		slog.String("table", c.Table),
	)
}
