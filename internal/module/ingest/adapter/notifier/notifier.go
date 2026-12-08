package notifier

import (
	"cdr_parser_go/internal/module/ingest/core/domain"
	"cdr_parser_go/internal/module/ingest/core/ports"
	"cdr_parser_go/internal/shared/emailer"
)

type mailNotifier struct {
	mailer emailer.Emailer
}

func NewMailNotifier(mailer emailer.Emailer) ports.Notifier {
	return &mailNotifier{mailer: mailer}
}

func (n *mailNotifier) Notify(subject string, body string) error {
	if err := n.mailer.Send(subject, body); err != nil {
		return &domain.NotifierError{Err: err}
	}

	return nil
}
