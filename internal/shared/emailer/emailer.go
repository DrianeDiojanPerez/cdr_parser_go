package emailer

import (
	"fmt"
	netmail "net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"cdr_parser_go/internal/config"

	"gopkg.in/mail.v2"
)

const (
	sendTimeout = 10 * time.Second
	longestBody = 100_000
)

type Emailer interface {
	Send(subject string, body string) error
	Receivers() string
}

type emailer struct {
	dialer *mail.Dialer
	from   string
	to     []string
}

// New returns nothing when no mail server or no receiver is set.
func New(cfg config.Mail) (Emailer, error) {
	if !cfg.IsSet() {
		return nil, nil
	}

	if _, err := netmail.ParseAddress(cfg.From); err != nil {
		return nil, fmt.Errorf("MAIL_FROM is a bad address: %s", cfg.From)
	}

	for _, address := range cfg.To {
		if _, err := netmail.ParseAddress(address); err != nil {
			return nil, fmt.Errorf("MAIL_TO has a bad address: %s", address)
		}
	}

	dialer := mail.NewDialer(cfg.Host, cfg.Port, cfg.Username, cfg.Password)
	dialer.Timeout = sendTimeout
	dialer.SSL = cfg.Encryption == config.MailTLS

	switch cfg.Encryption {
	case config.MailStartTLS:
		dialer.StartTLSPolicy = mail.MandatoryStartTLS
	default:
		dialer.StartTLSPolicy = mail.NoStartTLS
	}

	return &emailer{dialer: dialer, from: cfg.From, to: cfg.To}, nil
}

func (m *emailer) Receivers() string {
	return strings.Join(m.to, ", ")
}

func (m *emailer) Send(subject string, body string) error {
	message := mail.NewMessage()
	message.SetHeader("From", m.from)
	message.SetHeader("To", m.to...)
	message.SetHeader("Subject", subject)
	message.SetBody("text/plain", shortened(body))

	if err := m.dialer.DialAndSend(message); err != nil {
		return fmt.Errorf("cannot send the mail: %w", err)
	}

	return nil
}

// One file can carry thousands of notes after a switch update, and mail
// servers refuse a message that is too big.
func shortened(body string) string {
	if len(body) <= longestBody {
		return body
	}

	end := longestBody

	for !utf8.RuneStart(body[end]) {
		end--
	}

	return body[:end] + "\n\n(cut here, the full text is in the report file next to the CDR file)\n"
}
