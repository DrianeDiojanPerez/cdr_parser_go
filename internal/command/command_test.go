package command

import (
	"errors"
	"strings"
	"testing"

	"cdr_parser_go/internal/module/cdr/core/domain"
)

func TestNoArgumentsMeansWatch(t *testing.T) {
	command, err := FromArgs(nil)

	if err != nil || command.Convert != nil {
		t.Fatalf("got %+v, %v", command, err)
	}
}

func TestTwoPathsMeanConvertWithTheDefaultTable(t *testing.T) {
	command, err := FromArgs([]string{"in.dat", "out.sql"})
	if err != nil {
		t.Fatal(err)
	}

	want := Conversion{Input: "in.dat", Output: "out.sql", Table: domain.DefaultTable}

	if *command.Convert != want {
		t.Fatalf("got %+v", *command.Convert)
	}
}

func TestTheTableCanBeGivenAnywhere(t *testing.T) {
	for _, args := range [][]string{
		{"--table", "other", "in.dat", "out.sql"},
		{"in.dat", "--table", "other", "out.sql"},
		{"in.dat", "out.sql", "--table=other"},
	} {
		command, err := FromArgs(args)

		if err != nil || command.Convert.Table != "other" {
			t.Errorf("%v gave %+v, %v", args, command.Convert, err)
		}
	}
}

func TestWrongArgumentsShowTheUsage(t *testing.T) {
	for _, args := range [][]string{
		{"in.dat"},
		{"a", "b", "c"},
		{"a", "b", "--table"},
		{"--table", "other"},
		{"a", "b", "--bogus"},
	} {
		_, err := FromArgs(args)

		if err == nil || !strings.Contains(err.Error(), "Usage:") {
			t.Errorf("%v gave %v", args, err)
		}
	}
}

func TestHelpIsNotAnError(t *testing.T) {
	if _, err := FromArgs([]string{"--help"}); !errors.Is(err, ErrHelp) {
		t.Fatalf("got %v", err)
	}
}
