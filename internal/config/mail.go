package config

import (
	"log/slog"
	"strings"

	"cdr_parser_go/internal/shared/env"
)

type MailEncryption string

const (
	MailNone     MailEncryption = "none"
	MailStartTLS MailEncryption = "starttls"
	MailTLS      MailEncryption = "tls"
)

type Mail struct {
	Host       string
	Port       int
	Encryption MailEncryption
	Username   string
	Password   string
	From       string
	To         []string
}

func (m Mail) IsSet() bool {
	return m.Host != "" && len(m.To) > 0
}

// LogValue keeps the password out of the logs.
func (m Mail) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("host", m.Host),
		slog.Int("port", m.Port),
		slog.String("encryption", string(m.Encryption)),
		slog.String("username", m.Username),
		slog.String("password", masked),
		slog.String("from", m.From),
		slog.Any("to", m.To),
	)
}

func parseMailEncryption(value string) (MailEncryption, error) {
	switch encryption := MailEncryption(strings.ToLower(strings.TrimSpace(value))); encryption {
	case MailNone, MailStartTLS, MailTLS:
		return encryption, nil
	default:
		return "", &env.InvalidError{Key: "MAIL_TLS", Value: value}
	}
}
