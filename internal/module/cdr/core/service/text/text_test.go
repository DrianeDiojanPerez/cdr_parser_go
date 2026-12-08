package text

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"cdr_parser_go/internal/module/cdr/core/domain"
)

const fixtures = "../../../../../../tests/fixtures"

// The .sql file next to each input holds the SQL it must give, with the bare
// file name in the filename column.
func assertMatchesExpected(t *testing.T, name string) {
	t.Helper()

	input, err := os.ReadFile(filepath.Join(fixtures, name+".txt"))
	if err != nil {
		t.Fatal(err)
	}

	expected, err := os.ReadFile(filepath.Join(fixtures, name+".sql"))
	if err != nil {
		t.Fatal(err)
	}

	parsed := ParseCdrText(input, []byte(name+".txt"), domain.DefaultTable)

	if !bytes.Equal(parsed.SQL, expected) {
		t.Fatalf("%s.txt does not give %s.sql\ngot:\n%s", name, name, parsed.SQL)
	}
}

func TestFixturesMatch(t *testing.T) {
	for _, name := range []string{"voice", "sms", "data", "edge"} {
		t.Run(name, func(t *testing.T) {
			assertMatchesExpected(t, name)
		})
	}
}

func TestTableNameCanChange(t *testing.T) {
	parsed := ParseCdrText([]byte("MOCallRecord ::= {\n}\n"), []byte("in.txt"), "cdrtable_112026")

	if parsed.Records != 1 {
		t.Fatalf("records = %d, want 1", parsed.Records)
	}

	if !bytes.HasPrefix(parsed.SQL, []byte("Insert into cdrtable_112026 (filename,")) {
		t.Fatalf("unexpected start: %.60s", parsed.SQL)
	}
}

func TestLinesWithAKeyAndNoValueAreSurvived(t *testing.T) {
	input := []byte("MOCallRecord ::= {\n" +
		"servedIMSI\n" +
		"servedMSISDN: 9\n" +
		"locationArea: 1\n" +
		"servingNodePLMNIdentifier:\n" +
		"p-GWPLMNIdentifier: FF FF\n" +
		"userLocationInformation: 18\n" +
		"callingNumber: 5\n" +
		"sgsnAddressList: sgsnAddressList ::= {\n")

	parsed := ParseCdrText(input, []byte("in.txt"), domain.DefaultTable)

	if parsed.Records != 0 {
		t.Fatalf("records = %d, want 0", parsed.Records)
	}

	alphabet := []byte("servedIMSI:calNumber{}=: \n\x00F9-")
	noise := make([]byte, 0, 20000)
	seed := uint32(7)

	for range 20000 {
		seed = seed*1103515245 + 12345
		noise = append(noise, alphabet[int(seed>>16)%30])
	}

	ParseCdrText(noise, []byte("noise"), domain.DefaultTable)
}

func TestSkippedLinesAreReportedWithTheirLineNumber(t *testing.T) {
	input := []byte("stray text\n" +
		"MOCallRecord ::= {\n" +
		"servedIMSI\n" +
		"msClassmark: 33 19 A2\n" +
		"callDuration: 5\n" +
		"}\n" +
		"FooRecord ::= {\n" +
		"servedIMSI: 11 11\n" +
		"}\n" +
		"MTCallRecord ::= {\n" +
		"callDuration: 9\n")

	parsed := ParseCdrText(input, []byte("in.txt"), domain.DefaultTable)

	type found struct {
		line   int
		reason domain.SkipReason
	}

	want := []found{
		{1, domain.OutsideRecord},
		{3, domain.MissingValue},
		{7, domain.UnsupportedBlock},
		{8, domain.UnsupportedBlock},
		{10, domain.RecordNeverClosed},
	}

	if len(parsed.Report.Skipped) != len(want) {
		t.Fatalf("skipped %d lines, want %d: %+v", len(parsed.Report.Skipped), len(want), parsed.Report.Skipped)
	}

	for i, skipped := range parsed.Report.Skipped {
		if (found{skipped.LineNumber, skipped.Reason}) != want[i] {
			t.Errorf("skip %d = line %d reason %d, want %+v", i, skipped.LineNumber, skipped.Reason, want[i])
		}
	}

	if parsed.Report.FieldsNotLoaded["msClassmark"] != 1 {
		t.Errorf("msClassmark counted %d times, want 1", parsed.Report.FieldsNotLoaded["msClassmark"])
	}

	if parsed.Records != 1 {
		t.Errorf("records = %d, want 1", parsed.Records)
	}
}
