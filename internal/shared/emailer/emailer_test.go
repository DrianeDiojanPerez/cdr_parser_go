package emailer

import (
	"strings"
	"testing"
	"unicode/utf8"

	"cdr_parser_go/internal/config"
)

func TestNoMailerWhenNoServerOrNoReceiverIsSet(t *testing.T) {
	mailer, err := New(config.Mail{Host: "mailpit"})

	if mailer != nil || err != nil {
		t.Fatalf("got %v, %v", mailer, err)
	}
}

func TestABadAddressIsRefusedAtTheStart(t *testing.T) {
	_, err := New(config.Mail{Host: "mailpit", From: "a@x.com", To: []string{"not an address"}})

	if err == nil || !strings.Contains(err.Error(), "MAIL_TO") {
		t.Fatalf("got %v", err)
	}
}

func TestALongBodyIsCutOnAWholeCharacter(t *testing.T) {
	body := strings.Repeat("é", longestBody)
	cut := shortened(body)

	if !utf8.ValidString(cut) || !strings.Contains(cut, "(cut here") || len(cut) > longestBody+100 {
		t.Fatalf("bad cut, length %d", len(cut))
	}

	if shortened("short") != "short" {
		t.Fatal("a short body must stay as it is")
	}
}
