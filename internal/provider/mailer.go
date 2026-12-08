package provider

import (
	"cdr_parser_go/internal/config"
	"cdr_parser_go/internal/shared/emailer"
)

// NewMailer gives nil when the mail settings are left empty.
func NewMailer(cfg config.Mail) (emailer.Emailer, error) {
	return emailer.New(cfg)
}
