package command

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"cdr_parser_go/internal/module/cdr/core/domain"
)

const usage = `Turns CDR files into SQL inserts. With no arguments it watches the incoming folder and loads every new file.

Usage: cdr_parser [--table NAME] [CDR_FILE OUTPUT_SQL_FILE]

Arguments:
  CDR_FILE         CDR file to convert
  OUTPUT_SQL_FILE  Where the SQL inserts are written

Options:
  --table NAME     Table name written in the insert statements [default: ` + domain.DefaultTable + `]
  -h, --help       Print help
`

var ErrHelp = flag.ErrHelp

type Conversion struct {
	Input  string
	Output string
	Table  string
}

type Command struct {
	// Nil means watch the incoming folder.
	Convert *Conversion
}

func Usage() string {
	return usage
}

func FromArgs(args []string) (Command, error) {
	if len(args) == 0 {
		return Command{}, nil
	}

	flags := flag.NewFlagSet("cdr_parser", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	table := flags.String("table", domain.DefaultTable, "")

	var paths []string

	// The flag package stops at the first path, so the rest is parsed again
	// to let --table stand anywhere.
	for len(args) > 0 {
		if err := flags.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return Command{}, ErrHelp
			}

			return Command{}, fmt.Errorf("%w\n\n%s", err, usage)
		}

		if flags.NArg() == 0 {
			break
		}

		paths = append(paths, flags.Arg(0))
		args = flags.Args()[1:]
	}

	if len(paths) != 2 {
		return Command{}, fmt.Errorf("expected a CDR file and an output SQL file, got %d paths\n\n%s", len(paths), usage)
	}

	return Command{Convert: &Conversion{Input: paths[0], Output: paths[1], Table: *table}}, nil
}
