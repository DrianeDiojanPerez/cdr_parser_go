package env

import (
	"errors"
	"reflect"
	"testing"
)

func TestAStringIsTrimmedAndABlankOneCountsAsUnset(t *testing.T) {
	t.Setenv("CDR_TEST_TEXT", "  hello ")
	t.Setenv("CDR_TEST_BLANK", "   ")

	if value, ok := String("CDR_TEST_TEXT"); !ok || value != "hello" {
		t.Fatalf("got %q, %v", value, ok)
	}

	if StringOr("CDR_TEST_BLANK", "fallback") != "fallback" {
		t.Fatal("a blank value must give the fallback")
	}
}

func TestARequiredVariableReportsTheKeyItIsMissing(t *testing.T) {
	_, err := Required("CDR_TEST_NOT_SET")

	var missing *MissingError

	if !errors.As(err, &missing) || missing.Key != "CDR_TEST_NOT_SET" {
		t.Fatalf("got %v", err)
	}
}

func TestANumberThatIsNotANumberOrOutOfRangeIsRefusedWithItsValue(t *testing.T) {
	t.Setenv("CDR_TEST_PORT", "eighty")

	_, err := IntOr("CDR_TEST_PORT", 8123, 1, 65535)

	var invalid *InvalidError

	if !errors.As(err, &invalid) || invalid.Value != "eighty" {
		t.Fatalf("got %v", err)
	}

	t.Setenv("CDR_TEST_PORT", "0")

	if _, err := IntOr("CDR_TEST_PORT", 8123, 1, 65535); err == nil {
		t.Fatal("0 is below the lowest allowed value")
	}

	if number, _ := IntOr("CDR_TEST_NOT_SET", 8123, 1, 65535); number != 8123 {
		t.Fatalf("got %d, want the fallback", number)
	}
}

func TestAListIsSplitOnCommasAndEmptyEntriesAreDropped(t *testing.T) {
	t.Setenv("CDR_TEST_LIST", " a@x.com, ,b@x.com,")

	if got := List("CDR_TEST_LIST"); !reflect.DeepEqual(got, []string{"a@x.com", "b@x.com"}) {
		t.Fatalf("got %v", got)
	}
}
