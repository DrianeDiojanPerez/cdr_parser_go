package errdef

import (
	"errors"
	"fmt"
	"testing"
)

func TestTheCauseIsPrintedAfterTheMessage(t *testing.T) {
	err := NewUnknown("the file could not be handled").WithCause(errors.New("disk is full"))

	if err.Error() != "the file could not be handled: disk is full" {
		t.Fatalf("got %q", err.Error())
	}

	if NewUnknown("only this").Error() != "only this" {
		t.Fatal("an error with no cause must give its message alone")
	}
}

func TestOnlyAnUnavailableErrorCanBeTriedAgain(t *testing.T) {
	unavailable := fmt.Errorf("wrapped: %w", NewUnavailable("ClickHouse cannot be reached"))

	if !IsUnavailable(unavailable) {
		t.Fatal("an unavailable error must be found through a wrap")
	}

	if IsUnavailable(NewUnknown("x")) || IsUnavailable(errors.New("plain")) {
		t.Fatal("only the unavailable code counts")
	}
}
